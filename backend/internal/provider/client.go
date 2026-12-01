// Package provider is the worker's client of the SMS and e-mail provider
// (R14d): only the configured mock provider address, no real provider
// client. Responses are size-limited and parsed strictly (architecture §7.4).
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"scc/internal/httpx"
)

// ComposeBaseURL is the provider's address inside compose; tests pass theirs.
const ComposeBaseURL = "http://mock-provider:8080"

// maxAnswer bounds a provider answer.
const maxAnswer = 16 << 10

// Result is what one send request learned.
type Result struct {
	Status     int           // HTTP status; 0 without a response
	Written    bool          // the request went out: a failure after it is ambiguous (D4)
	Err        error         // transport error
	RetryAfter time.Duration // Retry-After relative to the response's Date
	ID         string        // provider message id of a 2xx
	Code       string        // error code of the response body
	Replayed   bool          // a 2xx that repeats an earlier acceptance
	Latency    time.Duration
	Sent       time.Time // when the request's headers were written; zero when it never went out
}

// StatusResult is the provider's record of an idempotency key.
type StatusResult struct {
	State string // "accepted", "processing" or "not_found"
	ID    string
	Err   error
}

// Client sends to one provider address.
type Client struct {
	base    string
	timeout time.Duration
	http    *http.Client
}

// New returns a client of baseURL with a per-request timeout. The transport
// never uses a proxy, never follows a redirect and does not cap connections
// per host: a cap would queue requests inside net/http after the worker's
// slot check and release them together (D2).
func New(baseURL string, timeout time.Duration) *Client {
	tr := &http.Transport{
		Proxy:               nil,
		DialContext:         (&net.Dialer{Timeout: time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:        256,
		MaxIdleConnsPerHost: 128,
		IdleConnTimeout:     30 * time.Second,
		DisableCompression:  true,
	}
	return &Client{
		base:    strings.TrimRight(baseURL, "/"),
		timeout: timeout,
		http: &http.Client{
			Transport:     tr,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// Send posts one message body to the channel's endpoint with the message id
// as the Idempotency-Key (D3). net/http treats a request with that header as
// replayable and may send it again on its own when a reused connection
// breaks; GetBody is cleared so that never happens: every arrival at the
// provider is an attempt the worker made and recorded.
func (c *Client) Send(ctx context.Context, channel, key string, body []byte) Result {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var (
		written atomic.Bool
		sent    atomic.Int64
	)
	trace := &httptrace.ClientTrace{
		// The moment the request left: what the provider's limit counts
		// (R15a). Taking it before Do would add any wait for a connection.
		WroteHeaders: func() { sent.CompareAndSwap(0, time.Now().UnixNano()) },
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			if info.Err == nil {
				written.Store(true)
			}
		},
	}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodPost,
		c.base+"/v1/"+url.PathEscape(channel)+"/messages", bytes.NewReader(body))
	if err != nil {
		return Result{Err: err}
	}
	req.GetBody = nil
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	start := time.Now()
	res, err := c.http.Do(req)
	r := Result{Latency: time.Since(start)}
	if ns := sent.Load(); ns != 0 {
		r.Sent = time.Unix(0, ns)
	}
	if err != nil {
		r.Err, r.Written = err, written.Load()
		return r
	}
	defer func() { _ = res.Body.Close() }()
	r.Written, r.Status = true, res.StatusCode
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
	r.Latency = time.Since(start)
	if err != nil {
		r.Err = err
		return r
	}
	if len(raw) > maxAnswer {
		r.Err = errors.New("provider answer too large")
		return r
	}
	ref := time.Now()
	if d, err := http.ParseTime(res.Header.Get("Date")); err == nil {
		ref = d
	}
	if d, ok := httpx.RetryAfter(res.Header, ref); ok {
		r.RetryAfter = d
	}
	if r.Status >= 200 && r.Status < 300 {
		var ok struct {
			ID       string `json:"id"`
			Replayed bool   `json:"replayed"`
		}
		if json.Unmarshal(raw, &ok) == nil && ok.ID != "" && len(ok.ID) <= 128 {
			r.ID, r.Replayed = ok.ID, ok.Replayed
		}
		return r
	}
	var e struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &e) == nil && len(e.Error.Code) <= 40 {
		r.Code = e.Error.Code
	}
	return r
}

// Status asks the provider for an idempotency key's record (D4, S28).
func (c *Client) Status(ctx context.Context, key string) StatusResult {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/v1/messages/"+url.PathEscape(key), nil)
	if err != nil {
		return StatusResult{Err: err}
	}
	res, err := c.http.Do(req)
	if err != nil {
		return StatusResult{Err: err}
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
	if err != nil {
		return StatusResult{Err: err}
	}
	if len(raw) > maxAnswer {
		return StatusResult{Err: errors.New("provider answer too large")}
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNotFound {
		return StatusResult{Err: errors.New("provider status answered " + strconv.Itoa(res.StatusCode))}
	}
	var s struct {
		Status string `json:"status"`
		ID     string `json:"id"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return StatusResult{Err: err}
	}
	// Only the provider's own answer means it has no record: a 404 from
	// anything else (a wrong path, a proxy) leaves the outcome unknown (D4).
	if res.StatusCode == http.StatusNotFound {
		if s.Status == "not_found" {
			return StatusResult{State: "not_found"}
		}
		return StatusResult{Err: errors.New("provider status answered 404 without its record")}
	}
	switch {
	case s.Status == "accepted" && s.ID != "" && len(s.ID) <= 128:
		return StatusResult{State: "accepted", ID: s.ID}
	case s.Status == "processing":
		return StatusResult{State: "processing"}
	}
	return StatusResult{Err: errors.New("provider status: unexpected answer")}
}

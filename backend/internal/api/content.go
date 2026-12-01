package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"scc/internal/apperr"
	"scc/internal/campaign"
	"scc/internal/httpx"
	"scc/internal/jsonx"
	"scc/internal/llm"
)

// textsSchema is one text set: the three texts, all required.
func textsSchema() map[string]any {
	return map[string]any{
		"type": "object", "additionalProperties": false,
		"required": []any{"sms_text", "email_subject", "email_body"},
		"properties": map[string]any{
			"sms_text":      map[string]any{"type": "string"},
			"email_subject": map[string]any{"type": "string"},
			"email_body":    map[string]any{"type": "string"},
		},
	}
}

// contentSchema: the Turkish texts and, for a campaign with more sets, the
// others under "variants" (D30); the service refuses a set the campaign
// does not use.
var contentSchema = mustSchema(func() map[string]any {
	s := textsSchema()
	s["properties"].(map[string]any)["variants"] = map[string]any{
		"type": "object", "maxProperties": 3, "additionalProperties": textsSchema(),
	}
	return s
}())

// writeTimeout bounds one write to the browser, below the stream's idle
// limit: a stuck browser must not look like a stalled model.
const writeTimeout = 10 * time.Second

type sseEvent struct {
	name string
	data any
}

// streamObserver turns the step's progress into events (D23). It runs on the
// job's goroutine; the handler alone writes to the response.
type streamObserver struct {
	events  chan<- sseEvent
	parsers map[int]*jsonx.FieldStream
	// fields are the flat answer fields the draft shows as they stream:
	// every text of every set the campaign asks for (D30).
	fields []string
}

func (o *streamObserver) Call(n int, kind string, wait time.Duration) {
	o.parsers[n] = jsonx.NewFieldStream(o.fields...)
	o.events <- sseEvent{"attempt", map[string]any{"n": n, "kind": kind, "wait_ms": wait.Milliseconds()}}
}

func (o *streamObserver) Text(n int, delta string) {
	fs := o.parsers[n]
	if fs == nil {
		return
	}
	for _, f := range fs.Write(delta) {
		o.events <- sseEvent{"field_delta", map[string]any{"n": n, "field": f.Field, "text": f.Text}}
	}
}

func (o *streamObserver) Fallback(n int, servedModel string) {
	o.events <- sseEvent{"fallback", map[string]any{"n": n, "served_model": servedModel}}
}

// Done reports a draft the user saw but that will not be kept: codes,
// pointers and the public parameters of the issues, never the raw output
// (R7c; campaign.Fields).
func (o *streamObserver) Done(n int, a llm.Attempt) {
	if a.Outcome == llm.OutcomeValid {
		return
	}
	fields := campaign.Fields(a.Issues)
	errs := make([]httpx.FieldError, len(fields))
	for i, f := range fields {
		errs[i] = httpx.FieldError{Path: f.Path, Code: f.Code, Params: f.Params}
	}
	o.events <- sseEvent{"draft_discarded", map[string]any{"n": n, "reason": a.Outcome, "errors": errs}}
}

func writeNamed(w io.Writer, event string, data any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
	return err
}

// generateContent streams the content generation as server-sent events (R7,
// D23): started, then per call attempt, field_delta, fallback and
// draft_discarded, and last result or error. Errors found before the stream
// starts are plain JSON errors with their status. There is no retry line: a
// reconnect would start a new, paid call (D7).
func (a *API) generateContent(w http.ResponseWriter, r *http.Request) {
	version, err := ifMatch(r)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	body, err := readBody(r)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	if err := decodeBody(body, generateSchema, &struct{}{}); err != nil {
		a.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	job, err := a.campaigns.StartContent(r.Context(), id, version)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	defer job.Close()

	ctx, cancel := httpx.StreamContext(r)
	defer cancel()
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	alive := true
	send := func(event string, data any) {
		if !alive {
			return
		}
		_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
		if writeNamed(w, event, data) != nil || rc.Flush() != nil {
			alive = false
			cancel() // the client is gone: stop the model (Y13)
		}
	}
	send("started", map[string]any{"campaign_id": id})

	events := make(chan sseEvent, 256)
	type outcome struct {
		d   campaign.Detail
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				a.log.Error("panic in content generation", "request_id", RequestID(r.Context()))
				done <- outcome{err: apperr.New(apperr.Internal, "internal error")}
			}
		}()
		d, err := job.Run(ctx, &streamObserver{events: events, parsers: map[int]*jsonx.FieldStream{}, fields: job.Fields()})
		done <- outcome{d, err}
	}()

	ping := time.NewTicker(heartbeat)
	defer ping.Stop()
	for {
		select {
		case ev := <-events:
			send(ev.name, ev.data)
		case <-ping.C:
			if alive {
				_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
				if _, err := io.WriteString(w, ": ping\n\n"); err != nil || rc.Flush() != nil {
					alive = false
					cancel()
				}
			}
		case out := <-done:
			for drained := false; !drained; {
				select {
				case ev := <-events:
					send(ev.name, ev.data)
				default:
					drained = true
				}
			}
			if out.err != nil {
				err := out.err
				if errors.Is(err, context.Canceled) && ctx.Err() != nil {
					// The shutdown or a failed write cut the stream, not a
					// fault: the client may try again (Y24).
					err = apperr.New(apperr.Unavailable, "the stream was interrupted")
				}
				_, detail := a.errorDetail(r, err)
				send("error", detail)
				return
			}
			send("result", out.d)
			return
		}
	}
}

// putContent stores texts written or edited by a person (R11).
func (a *API) putContent(w http.ResponseWriter, r *http.Request) {
	version, err := ifMatch(r)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	body, err := readBody(r)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	var in campaign.ContentInput
	if err := decodeBody(body, contentSchema, &in); err != nil {
		a.fail(w, r, err)
		return
	}
	d, err := a.campaigns.PutContent(r.Context(), r.PathValue("id"), version, in)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeVersioned(w, http.StatusOK, d.Version, d)
}

// preview renders the content for a recipient and in the worst case (R10f).
func (a *API) preview(w http.ResponseWriter, r *http.Request) {
	var userID int64
	if raw := r.URL.Query().Get("user_id"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			a.fail(w, r, apperr.New(apperr.ValidationFailed, "user_id must be a positive integer"))
			return
		}
		userID = v
	}
	p, err := a.campaigns.Preview(r.Context(), r.PathValue("id"), userID)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

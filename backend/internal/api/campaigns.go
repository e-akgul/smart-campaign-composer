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

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
	"scc/internal/campaign"
	"scc/internal/httpx"
	"scc/internal/idem"
	"scc/internal/ids"
	"scc/internal/jsonx"
	"scc/internal/live"
	"scc/internal/segment"
)

func mustSchema(doc map[string]any) *jsonx.Schema {
	s, err := jsonx.Compile(doc)
	if err != nil {
		panic(err)
	}
	return s
}

func campaignProperties() map[string]any {
	return map[string]any{
		"brief":    map[string]any{"type": "string"},
		"channels": map[string]any{"type": "array", "minItems": 1, "maxItems": 2, "items": map[string]any{"type": "string", "enum": []any{"sms", "email"}}},
		"cta_url":  map[string]any{"type": []any{"string", "null"}},
		// D30: the languages the campaign writes for; Turkish is always one.
		"content_languages": map[string]any{"type": "array", "maxItems": 2, "items": map[string]any{"type": "string", "enum": []any{"tr", "en"}}},
		// D30, R53: a second text set per language, each language split in two.
		"ab_test": map[string]any{"type": "boolean"},
	}
}

var (
	createSchema = mustSchema(map[string]any{
		"type": "object", "additionalProperties": false, "required": []any{"brief"},
		"properties": campaignProperties(),
	})
	patchSchema = mustSchema(map[string]any{
		"type": "object", "additionalProperties": false, "minProperties": 1,
		"properties": campaignProperties(),
	})
	// generateSchema: POST /segment takes no options yet; the body is {}.
	generateSchema = mustSchema(map[string]any{
		"type": "object", "additionalProperties": false, "properties": map[string]any{},
	})
)

func (a *API) meta(w http.ResponseWriter, r *http.Request) {
	cities, err := a.catalog.Cities(r.Context())
	if err != nil {
		a.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"llm": map[string]any{"provider": string(a.llm.Provider), "reason": a.llm.Reason, "model": a.model()},
		"limits": map[string]any{
			"brief_min": campaign.BriefMin, "brief_max": campaign.BriefMax,
			"sms": 160, "email_subject": 80, "email_body": 5000,
		},
		"cities":         cities,
		"languages":      segment.Languages,
		"segment_fields": segment.Fields,
		"segment_limits": map[string]any{
			"conditions": segment.MaxConditions, "window_days_min": segment.MinWindowDays,
			"window_days_max": segment.MaxWindowDays, "count_max": segment.MaxCount,
		},
		"send_rate_per_second": a.sendRate,
	})
}

const createScope = "POST /api/campaigns"

// approveSchema: the accepted warning ids and the reason (R13g).
var approveSchema = mustSchema(map[string]any{
	"type": "object", "additionalProperties": false,
	"properties": map[string]any{
		"acks": map[string]any{"type": "array", "maxItems": 500, "items": map[string]any{"type": "string", "maxLength": 200}},
		"note": map[string]any{"type": "string", "maxLength": campaign.MaxApprovalNote},
	},
})

// withReplay runs a side effect and its idempotency record in one
// transaction (D13): a repeated request with the same key gets the stored
// response again, the same key with another request is refused. The version
// the client sent is part of the request.
func (a *API) withReplay(w http.ResponseWriter, r *http.Request, scope string, body []byte, run func(tx pgx.Tx) (idem.Stored, error)) {
	key := r.Header.Get("Idempotency-Key")
	hash := idem.Hash(scope, append([]byte(r.Header.Get("If-Match")+"\n"), body...))
	var resp idem.Stored
	err := pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
		outcome, stored, err := idem.Begin(r.Context(), tx, scope, key, hash)
		if err != nil {
			return err
		}
		switch outcome {
		case idem.Replay:
			resp = replayed(*stored)
			return nil
		case idem.Mismatch:
			return apperr.New(apperr.IdempotencyKeyReused, "this Idempotency-Key was used with a different request")
		}
		if resp, err = run(tx); err != nil {
			return err
		}
		return idem.Complete(r.Context(), tx, scope, key, resp)
	})
	if err != nil {
		a.fail(w, r, err)
		return
	}
	for k, v := range resp.Headers {
		w.Header().Set(k, v)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(resp.Status)
	_, _ = w.Write(resp.Body)
}

// ReplayedHeader marks a repeated answer (audit, group 3): the body is the
// first answer's, byte for byte, and may be older than the campaign is now; a
// client that lost the first answer reads the campaign again.
const ReplayedHeader = "Idempotent-Replayed"

// replayed is a stored answer marked as a repeat.
func replayed(s idem.Stored) idem.Stored {
	h := make(map[string]string, len(s.Headers)+1)
	for k, v := range s.Headers {
		h[k] = v
	}
	h[ReplayedHeader] = "true"
	s.Headers = h
	return s
}

// storedJSON is a response to record: status, ETag and the JSON body.
func storedJSON(status, version int, v any) (idem.Stored, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return idem.Stored{}, err
	}
	return idem.Stored{Status: status, Headers: map[string]string{"ETag": etag(version)}, Body: append(b, '\n')}, nil
}

// approveCampaign locks the campaign for sending (R13). The version the
// person saw goes in If-Match; a repeated request gets the same answer.
func (a *API) approveCampaign(w http.ResponseWriter, r *http.Request) {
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
	var in campaign.ApproveInput
	if err := decodeBody(body, approveSchema, &in); err != nil {
		a.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	a.withReplay(w, r, "POST /api/campaigns/"+id+"/approve", body, func(tx pgx.Tx) (idem.Stored, error) {
		d, err := a.campaigns.Approve(r.Context(), tx, id, version, in)
		if err != nil {
			return idem.Stored{}, err
		}
		return storedJSON(http.StatusOK, d.Version, d)
	})
}

// sendCampaign starts an approved campaign and answers 202 with the frozen
// audience per channel; the worker queues the messages (R14a, D13, D24).
func (a *API) sendCampaign(w http.ResponseWriter, r *http.Request) {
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
	a.withReplay(w, r, "POST /api/campaigns/"+id+"/send", body, func(tx pgx.Tx) (idem.Stored, error) {
		res, err := a.campaigns.Send(r.Context(), tx, id, version)
		if err != nil {
			return idem.Stored{}, err
		}
		return storedJSON(http.StatusAccepted, res.Version, res)
	})
}

// createCampaign stores a draft. A repeated request with the same
// Idempotency-Key gets the first response again (D13, S1).
func (a *API) createCampaign(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	var in campaign.CreateInput
	if err := decodeBody(body, createSchema, &in); err != nil {
		a.fail(w, r, err)
		return
	}
	key := r.Header.Get("Idempotency-Key")
	hash := idem.Hash(createScope, body)
	var resp idem.Stored
	err = pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
		outcome, stored, err := idem.Begin(r.Context(), tx, createScope, key, hash)
		if err != nil {
			return err
		}
		switch outcome {
		case idem.Replay:
			resp = replayed(*stored)
			return nil
		case idem.Mismatch:
			return apperr.New(apperr.IdempotencyKeyReused, "this Idempotency-Key was used with a different request")
		}
		d, err := a.campaigns.Create(r.Context(), tx, in)
		if err != nil {
			return err
		}
		b, err := json.Marshal(d)
		if err != nil {
			return err
		}
		resp = idem.Stored{
			Status:  http.StatusCreated,
			Headers: map[string]string{"Location": "/api/campaigns/" + d.ID, "ETag": etag(d.Version)},
			Body:    append(b, '\n'),
		}
		return idem.Complete(r.Context(), tx, createScope, key, resp)
	})
	if err != nil {
		a.fail(w, r, err)
		return
	}
	for k, v := range resp.Headers {
		w.Header().Set(k, v)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(resp.Status)
	_, _ = w.Write(resp.Body)
}

func (a *API) listCampaigns(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, next, err := a.campaigns.List(r.Context(), limit, r.URL.Query().Get("cursor"), r.URL.Query().Get("status"))
	if err != nil {
		a.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}

func (a *API) getCampaign(w http.ResponseWriter, r *http.Request) {
	d, err := a.campaigns.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeVersioned(w, http.StatusOK, d.Version, d)
}

func (a *API) patchCampaign(w http.ResponseWriter, r *http.Request) {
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
	var in campaign.PatchInput
	if err := decodeBody(body, patchSchema, &in); err != nil {
		a.fail(w, r, err)
		return
	}
	d, err := a.campaigns.Patch(r.Context(), r.PathValue("id"), version, in)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeVersioned(w, http.StatusOK, d.Version, d)
}

// generateSegment asks the LLM for the rule of the campaign's brief (R2). The
// version the client saw is required: a stale version is refused before any
// LLM call (D13).
func (a *API) generateSegment(w http.ResponseWriter, r *http.Request) {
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
	// The model may take a minute: like a stream, the call ends when the
	// server starts shutting down, so it does not hold the drain; the lease is
	// released and the client may try again (audit, group 3).
	ctx, cancel := httpx.StreamContext(r)
	defer cancel()
	d, err := a.campaigns.GenerateSegment(ctx, r.PathValue("id"), version)
	if err != nil {
		if errors.Is(err, context.Canceled) && ctx.Err() != nil && r.Context().Err() == nil {
			err = apperr.New(apperr.Unavailable, "the server is shutting down")
		}
		a.fail(w, r, err)
		return
	}
	writeVersioned(w, http.StatusOK, d.Version, d)
}

// putSegment stores a rule written or corrected by a person (R5c).
func (a *API) putSegment(w http.ResponseWriter, r *http.Request) {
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
	d, err := a.campaigns.PutSegment(r.Context(), r.PathValue("id"), version, body)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeVersioned(w, http.StatusOK, d.Version, d)
}

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !ids.Valid(id) {
		a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
		return
	}
	s, err := live.Read(r.Context(), a.db, id)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, s)
}

// llmCalls lists the campaign's recorded model calls (R32d).
func (a *API) llmCalls(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !ids.Valid(id) {
		a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
		return
	}
	calls, err := a.campaigns.LLMCalls(r.Context(), id)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"calls": calls})
}

// heartbeat keeps idle proxies from closing the stream (D7).
const heartbeat = 15 * time.Second

// events streams the campaign snapshots (R21b): the current one at once, then
// each change; a reconnect starts with a full snapshot again (D7).
func (a *API) events(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !ids.Valid(id) {
		a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
		return
	}
	if _, err := live.Read(r.Context(), a.db, id); err != nil {
		a.fail(w, r, err)
		return
	}
	ctx, cancel := httpx.StreamContext(r)
	defer cancel()
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "retry: 1000\n\n")
	_ = rc.Flush()

	snaps, stop := a.hub.Subscribe(id)
	defer stop()
	ping := time.NewTicker(heartbeat)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case s := <-snaps:
			if err := writeEvent(w, "snapshot", s.Seq, s); err != nil {
				return
			}
		case <-ping.C:
			if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
				return
			}
		}
		if err := rc.Flush(); err != nil {
			return
		}
	}
}

func writeEvent(w io.Writer, event string, id int64, data any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", id, event, b)
	return err
}

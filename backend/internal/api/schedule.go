package api

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
	"scc/internal/idem"
	"scc/internal/jsonx"
)

// scheduleSchema: the planned moment, RFC 3339 with its offset (D28).
var scheduleSchema = mustSchema(map[string]any{
	"type": "object", "additionalProperties": false, "required": []any{"send_at"},
	"properties": map[string]any{"send_at": map[string]any{"type": "string", "maxLength": 40}},
})

// scheduleCampaign plans an approved campaign for a later moment (D28). The
// version the person saw goes in If-Match; a repeated request gets the same
// answer.
func (a *API) scheduleCampaign(w http.ResponseWriter, r *http.Request) {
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
	at, err := sendAtOf(body)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	a.withReplay(w, r, "POST /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
		d, err := a.campaigns.Schedule(r.Context(), tx, id, version, at)
		if err != nil {
			return idem.Stored{}, err
		}
		return storedJSON(http.StatusOK, d.Version, d)
	})
}

// sendAtOf reads the body's send_at: RFC 3339 with its offset.
func sendAtOf(body []byte) (time.Time, error) {
	var in struct {
		SendAt string `json:"send_at"`
	}
	if err := decodeBody(body, scheduleSchema, &in); err != nil {
		return time.Time{}, err
	}
	at, err := time.Parse(time.RFC3339, in.SendAt)
	if err != nil {
		return time.Time{}, apperr.New(apperr.ValidationFailed, "the request body is invalid").WithFields([]apperr.Field{
			{Path: "/send_at", Code: jsonx.CodeSchemaViolation, Params: map[string]any{"format": "date-time"}}})
	}
	return at, nil
}

// unscheduleCampaign cancels the plan the person saw: the version in
// If-Match, the planned moment in the body (a plan made since in another tab
// is not cancelled). The campaign is approved again.
func (a *API) unscheduleCampaign(w http.ResponseWriter, r *http.Request) {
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
	seen, err := sendAtOf(body)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	a.withReplay(w, r, "DELETE /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
		d, err := a.campaigns.Unschedule(r.Context(), tx, id, version, seen)
		if err != nil {
			return idem.Stored{}, err
		}
		return storedJSON(http.StatusOK, d.Version, d)
	})
}

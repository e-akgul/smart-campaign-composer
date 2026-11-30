package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"syscall"

	"github.com/jackc/pgx/v5/pgconn"

	"scc/internal/apperr"
	"scc/internal/httpx"
	"scc/internal/jsonx"
)

// fail writes the error envelope (Y24). Unknown errors are logged with the
// request id and reported as INTERNAL without detail; an unreachable
// database is UNAVAILABLE (R35e).
func (a *API) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, detail := a.errorDetail(r, err)
	httpx.WriteJSON(w, status, httpx.ErrorBody{Error: detail})
}

// errorDetail maps an error to its status and envelope; a stream sends the
// same envelope as its last event.
func (a *API) errorDetail(r *http.Request, err error) (int, httpx.ErrorDetail) {
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
			// The client went away; nobody reads this answer.
			ae = apperr.New(apperr.Unavailable, "the request was canceled")
		} else if dbUnreachable(err) {
			ae = apperr.New(apperr.Unavailable, "the database is unavailable")
		} else {
			a.log.Error("request failed", "request_id", RequestID(r.Context()), "error", err.Error())
			ae = apperr.New(apperr.Internal, "internal error")
		}
	}
	detail := httpx.ErrorDetail{Code: ae.Code, Message: ae.Message, Params: ae.Params}
	for _, f := range ae.Fields {
		detail.Errors = append(detail.Errors, httpx.FieldError{Path: f.Path, Code: f.Code, Params: f.Params})
	}
	return apperr.Status(ae.Code), detail
}

func etag(version int) string { return `"` + strconv.Itoa(version) + `"` }

// writeVersioned writes a JSON body with the campaign version as ETag.
func writeVersioned(w http.ResponseWriter, status, version int, v any) {
	w.Header().Set("ETag", etag(version))
	httpx.WriteJSON(w, status, v)
}

var ifMatchFormat = regexp.MustCompile(`^"([1-9][0-9]{0,8})"$`)

// ifMatch reads the campaign version the client saw (D13). Edits without it
// are refused, so two tabs cannot silently overwrite each other (S7).
func ifMatch(r *http.Request) (int, error) {
	h := r.Header.Get("If-Match")
	if h == "" {
		return 0, apperr.New(apperr.IfMatchRequired, `If-Match: "<version>" is required`)
	}
	m := ifMatchFormat.FindStringSubmatch(h)
	if m == nil {
		return 0, apperr.New(apperr.IfMatchInvalid, `If-Match must be "<version>"`)
	}
	v, _ := strconv.Atoi(m[1])
	return v, nil
}

// readBody reads a request body and runs the raw-byte checks (D14).
func readBody(r *http.Request) ([]byte, error) {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, apperr.New(apperr.BodyTooLarge, "request body too large").With("max_bytes", maxBody)
		}
		return nil, apperr.New(apperr.InvalidJSON, "could not read the request body")
	}
	if is := jsonx.CheckRaw(b, maxBody); is != nil {
		return nil, apperr.New(apperr.InvalidJSON, "the body is not a valid JSON document").
			WithFields([]apperr.Field{{Path: is.Path, Code: is.Code, Params: is.Params}})
	}
	return b, nil
}

// decodeBody validates the body against schema, then decodes it strictly.
func decodeBody(body []byte, schema *jsonx.Schema, dst any) error {
	if issues := schema.Validate(body); len(issues) > 0 {
		fields := make([]apperr.Field, len(issues))
		for i, is := range issues {
			fields[i] = apperr.Field{Path: is.Path, Code: is.Code, Params: is.Params}
		}
		return apperr.New(apperr.ValidationFailed, "the request body is invalid").WithFields(fields)
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperr.New(apperr.ValidationFailed, "the request body is invalid")
	}
	return nil
}

// dbUnreachable reports a database that cannot be reached: a refused or
// failed connection, or one of the pool's connections broken under a query
// (R35e). These are 503, not 500.
func dbUnreachable(err error) bool {
	var connErr *pgconn.ConnectError
	var netErr *net.OpError
	return errors.As(err, &connErr) || errors.As(err, &netErr) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.EPIPE)
}

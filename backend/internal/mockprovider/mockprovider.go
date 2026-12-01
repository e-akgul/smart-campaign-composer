// Package mockprovider imitates the SMS/e-mail provider (R18): idempotency
// keys with reservations, deterministic injected faults, latency, its own
// per-channel rate limit, a status endpoint and an inspection endpoint.
// Readiness also proves that the scc_mock role can use its own schema, so a
// grant regression makes the service unhealthy.
//
// Its limiter and latency use Go's monotonic clock on purpose: it imitates
// an external service, whose clock is not ours. Everything it records uses
// clock.app_now(), so tests can move time.
package mockprovider

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/fnv"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/httpx"
	"scc/internal/ids"
)

// Fault is an injected failure of one request (R18b).
type Fault int

// Faults.
const (
	FaultNone    Fault = iota
	Fault5xx           // 503
	Fault429           // 429 with Retry-After 1–3 s
	FaultTimeout       // accepted, but the answer comes after the client gave up
	FaultReject        // scripted tests only: refused as an invalid recipient (422)
)

// Config sets the behavior; the zero value injects nothing.
type Config struct {
	Percent5xx, Percent429, PercentTimeout int
	LatencyMin, LatencyMax                 time.Duration
	RateLimit                              int           // per channel in any 1 s window; 0: no limit
	Seed                                   uint64        // deterministic faults (R18c)
	StaleAfter                             time.Duration // a processing reservation older than this is taken over (30 s)
	HoldMax                                time.Duration // how long a timeout-after-accept answer is held at most
	RetryAfter                             time.Duration // Retry-After of an injected 429; 0: 1–3 s from the roll
	// Plan, when set, decides the fault of each request instead of the
	// seeded roll (scripted tests).
	Plan func(key string, attempt int) Fault
}

// Deps are the mock provider's dependencies.
type Deps struct {
	Log    *slog.Logger
	DB     *pgxpool.Pool
	Config Config
}

// maxBody bounds a request body.
const maxBody = 16 << 10

func hash64(seed uint64, parts ...string) uint64 {
	h := fnv.New64a()
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], seed)
	_, _ = h.Write(b[:])
	for _, p := range parts {
		_, _ = h.Write([]byte(p))
		_, _ = h.Write([]byte{0})
	}
	x := h.Sum64()
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// Roll is the fault of a request: a pure function of the seed, the key and
// the attempt (R18c), at the configured rates (R18f).
func Roll(cfg Config, key string, attempt int) Fault {
	if cfg.Plan != nil {
		return cfg.Plan(key, attempt)
	}
	r := int(hash64(cfg.Seed, key, strconv.Itoa(attempt), "fault") % 10000)
	switch {
	case r < cfg.Percent5xx*100:
		return Fault5xx
	case r < (cfg.Percent5xx+cfg.Percent429)*100:
		return Fault429
	case r < (cfg.Percent5xx+cfg.Percent429+cfg.PercentTimeout)*100:
		return FaultTimeout
	}
	return FaultNone
}

// limiter is the provider's own limit per channel: at most n admitted
// requests in any sliding 1 s window (R18b).
type limiter struct {
	mu     sync.Mutex
	n      int
	recent map[string][]time.Time
}

func (l *limiter) allow(channel string, now time.Time) bool {
	if l.n <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.recent[channel]
	cut := now.Add(-time.Second)
	i := 0
	for i < len(w) && !w[i].After(cut) {
		i++
	}
	w = w[i:]
	if len(w) >= l.n {
		l.recent[channel] = w
		return false
	}
	l.recent[channel] = append(w, now)
	return true
}

type server struct {
	d       Deps
	limiter *limiter
}

// NewHandler returns the mock provider's HTTP handler.
func NewHandler(d Deps) http.Handler {
	if d.Config.StaleAfter <= 0 {
		d.Config.StaleAfter = 30 * time.Second
	}
	if d.Config.HoldMax <= 0 {
		d.Config.HoldMax = 10 * time.Second
	}
	s := &server{d: d, limiter: &limiter{n: d.Config.RateLimit, recent: map[string][]time.Time{}}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/sms/messages", s.send("sms"))
	mux.HandleFunc("POST /v1/email/messages", s.send("email"))
	mux.HandleFunc("GET /v1/messages/{key}", s.status)
	mux.HandleFunc("GET /v1/inspect", s.inspect)
	mux.HandleFunc("GET /healthz", httpx.Liveness("mock-provider"))
	mux.HandleFunc("GET /readyz", httpx.Readiness("mock-provider", httpx.ReadyTimeout, map[string]httpx.Check{
		"database": d.DB.Ping,
		"schema":   schemaCheck(d.DB),
	}, d.Log))
	return mux
}

func schemaCheck(pool *pgxpool.Pool) httpx.Check {
	return func(ctx context.Context) error {
		var ok bool
		if err := pool.QueryRow(ctx, "SELECT has_schema_privilege('mock_provider', 'USAGE')").Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return errors.New("no USAGE privilege on schema mock_provider")
		}
		return nil
	}
}

var (
	e164  = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
	email = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

// message is a request body: {to, text} or {to, subject, body}.
type message struct {
	To      string `json:"to"`
	Text    string `json:"text"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code}})
}

// send is POST /v1/{channel}/messages. The order: strict validation, the own
// rate limit, the fault roll, the reservation of the key, the latency, then
// the acceptance written with the request's log line in one statement.
func (s *server) send(channel string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		arrived := time.Now()
		ctx := context.WithoutCancel(r.Context())
		key := r.Header.Get("Idempotency-Key")
		if key == "" || len(key) > 128 {
			fail(w, http.StatusBadRequest, "bad_request")
			return
		}
		attempt, err := s.attempt(ctx, key)
		if err != nil {
			fail(w, http.StatusInternalServerError, "internal")
			return
		}
		log := func(outcome string) {
			s.log(ctx, key, channel, attempt, outcome, arrived)
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
		var m message
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err != nil || len(raw) > maxBody || dec.Decode(&m) != nil || dec.Decode(&struct{}{}) != io.EOF || !complete(channel, m) {
			log("bad_request")
			fail(w, http.StatusBadRequest, "bad_request")
			return
		}
		if (channel == "sms" && !e164.MatchString(m.To)) || (channel == "email" && (!email.MatchString(m.To) || len(m.To) > 254)) {
			log("invalid_recipient")
			fail(w, http.StatusUnprocessableEntity, "invalid_recipient")
			return
		}
		if !s.limiter.allow(channel, arrived) {
			log("rate_limited")
			w.Header().Set("Retry-After", "1")
			fail(w, http.StatusTooManyRequests, "rate_limited")
			return
		}
		fault := Roll(s.d.Config, key, attempt)
		switch fault {
		case Fault5xx:
			log("fault_5xx")
			fail(w, http.StatusServiceUnavailable, "injected_5xx")
			return
		case Fault429:
			log("fault_429")
			w.Header().Set("Retry-After", s.retryAfter(key, attempt))
			fail(w, http.StatusTooManyRequests, "injected_429")
			return
		case FaultReject:
			log("invalid_recipient")
			fail(w, http.StatusUnprocessableEntity, "invalid_recipient")
			return
		}

		hash := sha256.Sum256(raw)
		token := ids.New()
		var got string
		err = s.d.DB.QueryRow(ctx, `INSERT INTO reservations AS r
			(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload)
			VALUES ($1, $2, $3, $4::uuid, 'processing', clock.app_now(), $5, $6::jsonb)
			ON CONFLICT (key) DO UPDATE SET channel = EXCLUDED.channel, payload_hash = EXCLUDED.payload_hash,
				reservation_token = EXCLUDED.reservation_token, reserved_at = EXCLUDED.reserved_at,
				to_address = EXCLUDED.to_address, payload = EXCLUDED.payload
			WHERE r.status = 'processing' AND r.reserved_at <= clock.app_now() - $7::bigint * interval '1 microsecond'
			RETURNING r.reservation_token::text`,
			key, channel, hash[:], token, m.To, string(raw), s.d.Config.StaleAfter.Microseconds()).Scan(&got)
		if errors.Is(err, pgx.ErrNoRows) {
			s.existing(ctx, w, r, key, hash[:], fault, log)
			return
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "internal")
			return
		}

		time.Sleep(s.latency(key, attempt)) //nolint:forbidigo // simulated provider latency
		id := "pm_" + strconv.FormatUint(hash64(s.d.Config.Seed, key, "id"), 16)
		outcome := "accepted"
		if fault == FaultTimeout {
			outcome = "timeout_after_accept"
		}
		var logged string
		err = s.d.DB.QueryRow(ctx, `WITH acc AS (
			UPDATE reservations SET status = 'accepted', provider_message_id = $3, accepted_at = clock.app_now()
			WHERE key = $1 AND reservation_token = $2::uuid AND status = 'processing' RETURNING key)
			INSERT INTO request_log (key, channel, attempt, received_at, outcome)
			SELECT $1, $4, $5, $6::timestamptz + `+skewSQL+`,
			       CASE WHEN EXISTS (SELECT 1 FROM acc) THEN $7 ELSE 'late_accept_rejected' END
			RETURNING outcome`,
			key, token, id, channel, attempt, arrived, outcome).Scan(&logged)
		if err != nil {
			fail(w, http.StatusInternalServerError, "internal")
			return
		}
		if logged == "late_accept_rejected" {
			fail(w, http.StatusConflict, "in_progress")
			return
		}
		if fault == FaultTimeout {
			s.hold(r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"id": id})
	}
}

// existing answers a key that is already reserved: the same body again
// replays the acceptance, another body is the caller's bug, a fresh
// reservation still processing is a conflict (D3, S16).
func (s *server) existing(ctx context.Context, w http.ResponseWriter, r *http.Request, key string, hash []byte, fault Fault, log func(string)) {
	var (
		status string
		same   bool
		id     *string
	)
	err := s.d.DB.QueryRow(ctx, `SELECT status, payload_hash = $2, provider_message_id FROM reservations WHERE key = $1`,
		key, hash).Scan(&status, &same, &id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal")
		return
	}
	switch {
	case status == "accepted" && same && id != nil:
		log("replayed")
		if fault == FaultTimeout {
			s.hold(r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"id": *id, "replayed": true})
	case status == "accepted":
		log("payload_mismatch")
		fail(w, http.StatusUnprocessableEntity, "payload_mismatch")
	default:
		log("in_progress")
		fail(w, http.StatusConflict, "in_progress")
	}
}

// hold keeps the answer back until the client gives up (or HoldMax).
func (s *server) hold(r *http.Request) {
	t := time.NewTimer(s.d.Config.HoldMax)
	defer t.Stop()
	select {
	case <-r.Context().Done():
	case <-t.C:
	}
}

func complete(channel string, m message) bool {
	if channel == "sms" {
		return m.To != "" && m.Text != "" && m.Subject == "" && m.Body == ""
	}
	return m.To != "" && m.Subject != "" && m.Body != "" && m.Text == ""
}

// attempt is this request's number for its key: one more than logged.
func (s *server) attempt(ctx context.Context, key string) (int, error) {
	var n int
	err := s.d.DB.QueryRow(ctx, `SELECT count(*) + 1 FROM request_log WHERE key = $1`, key).Scan(&n)
	return n, err
}

// skewSQL turns a Go time into the application clock: the same instant plus
// the test clock's skew (D9). An arrival is written as the Go time taken when
// the request came in, not as "now minus a duration": a statement that waits
// for a database connection would move it (R15a, D24).
const skewSQL = `(SELECT coalesce(max(skew), interval '0') FROM clock.app_clock)`

// log records a request with its arrival time (R15a), not its end.
func (s *server) log(ctx context.Context, key, channel string, attempt int, outcome string, arrived time.Time) {
	if _, err := s.d.DB.Exec(ctx, `INSERT INTO request_log (key, channel, attempt, received_at, outcome)
		VALUES ($1, $2, $3, $4::timestamptz + `+skewSQL+`, $5)`,
		key, channel, attempt, arrived, outcome); err != nil {
		s.d.Log.Error("request log failed", "error", err.Error())
	}
}

func (s *server) latency(key string, attempt int) time.Duration {
	lo, hi := s.d.Config.LatencyMin, s.d.Config.LatencyMax
	if hi <= lo {
		return lo
	}
	span := uint64(hi - lo)
	return lo + time.Duration(hash64(s.d.Config.Seed, key, strconv.Itoa(attempt), "latency")%span)
}

func (s *server) retryAfter(key string, attempt int) string {
	if d := s.d.Config.RetryAfter; d > 0 {
		return strconv.Itoa(int((d + time.Second - 1) / time.Second))
	}
	return strconv.Itoa(1 + int(hash64(s.d.Config.Seed, key, strconv.Itoa(attempt), "retry")%3))
}

// status is GET /v1/messages/{key}: the record of an idempotency key (D3).
func (s *server) status(w http.ResponseWriter, r *http.Request) {
	var (
		status string
		id     *string
	)
	err := s.d.DB.QueryRow(r.Context(), `SELECT status, provider_message_id FROM reservations WHERE key = $1`,
		r.PathValue("key")).Scan(&status, &id)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeJSON(w, http.StatusNotFound, map[string]any{"status": "not_found"})
	case err != nil:
		fail(w, http.StatusInternalServerError, "internal")
	case status == "accepted" && id != nil:
		writeJSON(w, http.StatusOK, map[string]any{"status": "accepted", "id": *id})
	default:
		writeJSON(w, http.StatusOK, map[string]any{"status": "processing"})
	}
}

// inspect is GET /v1/inspect (R18e): per channel the accepted messages, the
// addresses accepted more than once, every request outcome, the requests per
// second and the most requests in any 1 s window.
func (s *server) inspect(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	type channelStats struct {
		Accepted           int            `json:"accepted"`
		DuplicateAddresses int            `json:"duplicate_addresses"`
		Requests           int            `json:"requests"`
		Outcomes           map[string]int `json:"outcomes"`
		PeakPerSecond      int            `json:"peak_per_second"`
		PerSecond          []perSecond    `json:"per_second"`
	}
	out := map[string]*channelStats{}
	get := func(ch string) *channelStats {
		if out[ch] == nil {
			out[ch] = &channelStats{Outcomes: map[string]int{}, PerSecond: []perSecond{}}
		}
		return out[ch]
	}
	for _, ch := range []string{"sms", "email"} {
		get(ch)
	}
	scan := func(sql string, each func(rows pgx.Rows) error) bool {
		rows, err := s.d.DB.Query(ctx, sql)
		if err != nil {
			return false
		}
		defer rows.Close()
		for rows.Next() {
			if each(rows) != nil {
				return false
			}
		}
		return rows.Err() == nil
	}
	ok := scan(`SELECT channel, count(*), count(*) - count(DISTINCT to_address) FROM reservations
		WHERE status = 'accepted' GROUP BY channel`, func(rows pgx.Rows) error {
		var ch string
		var a, d int
		err := rows.Scan(&ch, &a, &d)
		get(ch).Accepted, get(ch).DuplicateAddresses = a, d
		return err
	}) && scan(`SELECT channel, outcome, count(*) FROM request_log GROUP BY channel, outcome`, func(rows pgx.Rows) error {
		var ch, o string
		var n int
		err := rows.Scan(&ch, &o, &n)
		get(ch).Outcomes[o] = n
		get(ch).Requests += n
		return err
	}) && scan(`SELECT channel, max(n) FROM (
		SELECT channel, count(*) OVER (PARTITION BY channel ORDER BY received_at
		       RANGE BETWEEN CURRENT ROW AND interval '999999 microseconds' FOLLOWING) AS n
		FROM request_log) w GROUP BY channel`, func(rows pgx.Rows) error {
		var ch string
		var n int
		err := rows.Scan(&ch, &n)
		get(ch).PeakPerSecond = n
		return err
	}) && scan(`SELECT channel, date_trunc('second', received_at), count(*) FROM request_log
		WHERE received_at > clock.app_now() - interval '10 minutes'
		GROUP BY 1, 2 ORDER BY 1, 2`, func(rows pgx.Rows) error {
		var ch string
		var p perSecond
		err := rows.Scan(&ch, &p.Second, &p.Requests)
		get(ch).PerSecond = append(get(ch).PerSecond, p)
		return err
	})
	if !ok {
		fail(w, http.StatusInternalServerError, "internal")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"channels": out})
}

type perSecond struct {
	Second   time.Time `json:"second"`
	Requests int       `json:"requests"`
}

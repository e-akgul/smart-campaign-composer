// Package metrics holds the Prometheus series of the api and the worker
// (R22, D25). Event counters live in the process and only move after the
// write they describe has committed (D12); state gauges are read from the
// database at scrape time, so they are right after a restart too. Every
// method is safe on a nil receiver, so code paths without metrics (tests,
// tools) need no checks.
package metrics

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewRegistry returns a registry with the Go runtime and process series.
func NewRegistry() *prometheus.Registry {
	r := prometheus.NewRegistry()
	r.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	return r
}

// Handler serves a registry in the Prometheus text format.
func Handler(r *prometheus.Registry) http.Handler {
	return promhttp.HandlerFor(r, promhttp.HandlerOpts{Registry: r})
}

// Send are the worker's sending series.
type Send struct {
	attempts   *prometheus.CounterVec
	responses  *prometheus.CounterVec
	retries    *prometheus.CounterVec
	finished   *prometheus.CounterVec
	slotMisses *prometheus.CounterVec
	reclaims   *prometheus.CounterVec
	duration   *prometheus.HistogramVec
}

// NewSend registers the sending series.
func NewSend(r prometheus.Registerer) *Send {
	s := &Send{
		attempts: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_send_attempts_total", Help: "Provider attempts recorded, by outcome.",
		}, []string{"channel", "outcome"}),
		responses: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_provider_responses_total", Help: `Provider HTTP status of recorded attempts; "none" when no answer came.`,
		}, []string{"channel", "code"}),
		retries: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_send_retries_total", Help: "Attempts that scheduled another attempt.",
		}, []string{"channel"}),
		finished: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_messages_finished_total", Help: "Messages that reached a final status, with the reason of failed and skipped ones.",
		}, []string{"channel", "status", "reason"}),
		slotMisses: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_send_slot_misses_total", Help: "Sends that took a new slot: later than their slot (a late reservation reply included) or sooner than the worker's own pace allows (D2).",
		}, []string{"channel"}),
		reclaims: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_lease_reclaims_total", Help: "In-flight messages taken again after their lease expired (S12-S14, S38).",
		}, []string{"channel"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "scc_send_attempt_duration_seconds", Help: "Provider request duration of recorded attempts.",
			Buckets: []float64{.025, .05, .1, .25, .5, 1, 2.5, 5},
		}, []string{"channel"}),
	}
	r.MustRegister(s.attempts, s.responses, s.retries, s.finished, s.slotMisses, s.reclaims, s.duration)
	return s
}

// Result is one committed result write.
type Result struct {
	Channel    string
	Attempted  bool   // an attempt row was written
	Outcome    string // attempt outcome
	HTTPStatus int    // 0 when no answer came
	Latency    time.Duration
	Status     string // the message's new status
	Reason     string
}

// Recorded counts a result whose guarded write committed.
func (s *Send) Recorded(r Result) {
	if s == nil {
		return
	}
	if r.Attempted {
		s.attempts.WithLabelValues(r.Channel, r.Outcome).Inc()
		code := "none"
		if r.HTTPStatus > 0 {
			code = strconv.Itoa(r.HTTPStatus)
		}
		s.responses.WithLabelValues(r.Channel, code).Inc()
		s.duration.WithLabelValues(r.Channel).Observe(r.Latency.Seconds())
	}
	switch r.Status {
	case "retry":
		s.retries.WithLabelValues(r.Channel).Inc()
	case "sent", "failed", "skipped":
		s.finished.WithLabelValues(r.Channel, r.Status, r.Reason).Inc()
	}
}

// Skipped counts messages skipped before any send (no consent, no contact,
// render limit) once their write committed.
func (s *Send) Skipped(channel, status, reason string, n int) {
	if s == nil || n == 0 {
		return
	}
	s.finished.WithLabelValues(channel, status, reason).Add(float64(n))
}

// SlotMiss counts a send that took a new slot.
func (s *Send) SlotMiss(channel string) {
	if s != nil {
		s.slotMisses.WithLabelValues(channel).Inc()
	}
}

// Reclaimed counts messages leased again after an expired lease.
func (s *Send) Reclaimed(channel string, n int) {
	if s != nil && n > 0 {
		s.reclaims.WithLabelValues(channel).Add(float64(n))
	}
}

// Queue reads the queue's state from the database at scrape time: messages
// by channel and status, the due backlog and the age of its oldest message.
type Queue struct {
	pool     *pgxpool.Pool
	messages *prometheus.Desc
	depth    *prometheus.Desc
	oldest   *prometheus.Desc
	up       *prometheus.Desc
}

// NewQueue registers the queue gauges.
func NewQueue(r prometheus.Registerer, pool *pgxpool.Pool) *Queue {
	q := &Queue{
		pool:     pool,
		messages: prometheus.NewDesc("scc_messages", "Messages by channel and status (all campaigns).", []string{"channel", "status"}, nil),
		depth:    prometheus.NewDesc("scc_queue_depth", "Messages waiting to be sent: pending, retry and in flight.", []string{"channel"}, nil),
		oldest:   prometheus.NewDesc("scc_queue_oldest_seconds", "Age of the oldest due pending or retry message.", []string{"channel"}, nil),
		up:       prometheus.NewDesc("scc_queue_scrape_ok", "1 when the queue gauges could be read from the database.", nil, nil),
	}
	r.MustRegister(q)
	return q
}

// Describe implements prometheus.Collector.
func (q *Queue) Describe(ch chan<- *prometheus.Desc) {
	ch <- q.messages
	ch <- q.depth
	ch <- q.oldest
	ch <- q.up
}

// queueSQL counts every channel and status, the zero rows included, so a
// gauge goes back to 0 instead of disappearing.
const queueSQL = `SELECT c.channel, s.status, count(m.id),
	coalesce(extract(epoch FROM clock.app_now() - min(m.next_attempt_at)
		FILTER (WHERE m.status IN ('pending','retry') AND m.next_attempt_at <= clock.app_now())), 0)::float8
	FROM (VALUES ('sms'), ('email')) c(channel)
	CROSS JOIN (VALUES ('pending'), ('in_flight'), ('retry'), ('sent'), ('failed'), ('skipped')) s(status)
	LEFT JOIN messages m ON m.channel = c.channel AND m.status = s.status
	GROUP BY c.channel, s.status`

// Collect implements prometheus.Collector.
func (q *Queue) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	rows, err := q.pool.Query(ctx, queueSQL)
	if err != nil {
		ch <- prometheus.MustNewConstMetric(q.up, prometheus.GaugeValue, 0)
		return
	}
	defer rows.Close()
	depth := map[string]float64{"sms": 0, "email": 0}
	oldest := map[string]float64{"sms": 0, "email": 0}
	for rows.Next() {
		var (
			channel, status string
			n               int64
			age             float64
		)
		if err := rows.Scan(&channel, &status, &n, &age); err != nil {
			ch <- prometheus.MustNewConstMetric(q.up, prometheus.GaugeValue, 0)
			return
		}
		ch <- prometheus.MustNewConstMetric(q.messages, prometheus.GaugeValue, float64(n), channel, status)
		if status == "pending" || status == "retry" || status == "in_flight" {
			depth[channel] += float64(n)
		}
		oldest[channel] = max(oldest[channel], age)
	}
	ok := 1.0
	if rows.Err() != nil {
		ok = 0
	}
	for _, c := range []string{"sms", "email"} {
		ch <- prometheus.MustNewConstMetric(q.depth, prometheus.GaugeValue, depth[c], c)
		ch <- prometheus.MustNewConstMetric(q.oldest, prometheus.GaugeValue, oldest[c], c)
	}
	ch <- prometheus.MustNewConstMetric(q.up, prometheus.GaugeValue, ok)
}

// LLM are the api's series about model calls (R22b, R32b).
type LLM struct {
	calls      *prometheus.CounterVec
	duration   *prometheus.HistogramVec
	firstEvent *prometheus.HistogramVec
	tokens     *prometheus.CounterVec
	invalid    *prometheus.CounterVec
	fallbacks  *prometheus.CounterVec
	runs       *prometheus.CounterVec
}

// NewLLM registers the LLM series.
func NewLLM(r prometheus.Registerer) *LLM {
	buckets := []float64{.1, .25, .5, 1, 2.5, 5, 10, 20, 30, 60, 90}
	l := &LLM{
		calls: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_llm_calls_total", Help: "Model calls recorded in llm_calls, by step, kind and outcome.",
		}, []string{"step", "kind", "outcome"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "scc_llm_call_duration_seconds", Help: "Duration of recorded model calls.", Buckets: buckets,
		}, []string{"step"}),
		firstEvent: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "scc_llm_first_event_seconds", Help: "Time to the first streamed event of recorded calls.", Buckets: buckets,
		}, []string{"step"}),
		tokens: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_llm_tokens_total", Help: "Tokens of recorded model calls.",
		}, []string{"step", "direction"}),
		invalid: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_llm_validation_failures_total", Help: "Model answers that failed validation (schema or content rules).",
		}, []string{"step"}),
		fallbacks: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_llm_fallbacks_total", Help: "Calls answered by the fallback model after a refusal.",
		}, []string{"step"}),
		runs: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_llm_runs_total", Help: "Finished generation runs (up to five calls each), by result.",
		}, []string{"step", "result"}),
	}
	r.MustRegister(l.calls, l.duration, l.firstEvent, l.tokens, l.invalid, l.fallbacks, l.runs)
	return l
}

// Call is one recorded model call.
type Call struct {
	Step, Kind, Outcome string
	Latency             time.Duration
	FirstEvent          time.Duration // 0 when not streamed
	InputTokens, Output int
	Fallback            bool
}

// Recorded counts a call whose llm_calls row was written.
func (l *LLM) Recorded(c Call) {
	if l == nil {
		return
	}
	l.calls.WithLabelValues(c.Step, c.Kind, c.Outcome).Inc()
	l.duration.WithLabelValues(c.Step).Observe(c.Latency.Seconds())
	if c.FirstEvent > 0 {
		l.firstEvent.WithLabelValues(c.Step).Observe(c.FirstEvent.Seconds())
	}
	l.tokens.WithLabelValues(c.Step, "input").Add(float64(c.InputTokens))
	l.tokens.WithLabelValues(c.Step, "output").Add(float64(c.Output))
	if c.Outcome == "invalid" {
		l.invalid.WithLabelValues(c.Step).Inc()
	}
	if c.Fallback {
		l.fallbacks.WithLabelValues(c.Step).Inc()
	}
}

// Run counts a finished generation run: "ok" or the error code it ended with.
func (l *LLM) Run(step, result string) {
	if l != nil {
		l.runs.WithLabelValues(step, result).Inc()
	}
}

// HTTP are the api's request series.
type HTTP struct {
	requests *prometheus.CounterVec
	duration *prometheus.HistogramVec
}

// NewHTTP registers the request series.
func NewHTTP(r prometheus.Registerer) *HTTP {
	h := &HTTP{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_http_requests_total", Help: "API requests by route pattern and status.",
		}, []string{"route", "code"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "scc_http_request_duration_seconds", Help: "API request duration by route pattern (streams included).",
			Buckets: prometheus.DefBuckets,
		}, []string{"route"}),
	}
	r.MustRegister(h.requests, h.duration)
	return h
}

// Observe counts one finished request.
func (h *HTTP) Observe(route string, code int, d time.Duration) {
	if h == nil {
		return
	}
	h.requests.WithLabelValues(route, strconv.Itoa(code)).Inc()
	h.duration.WithLabelValues(route).Observe(d.Seconds())
}

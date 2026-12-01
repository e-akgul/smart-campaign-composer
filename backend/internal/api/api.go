// Package api is the HTTP surface of the api service (docs/api.md): the
// request gate, the campaign endpoints and the live status streams.
package api

import (
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"scc/internal/apperr"
	"scc/internal/campaign"
	"scc/internal/httpx"
	"scc/internal/live"
	"scc/internal/llm"
	"scc/internal/llmprovider"
	"scc/internal/metrics"
	"scc/internal/segment"
)

// Deps are the api's dependencies.
type Deps struct {
	Log *slog.Logger
	DB  *pgxpool.Pool
	LLM llmprovider.Resolution
	// Runner calls the resolved LLM (mock-llm or Claude).
	Runner *llm.Runner
	// Messages configures rendering: SMS footer and unsubscribe links.
	Messages campaign.MessageConfig
	// LiveInterval is the dashboard poll interval; 500 ms when zero (D7).
	LiveInterval time.Duration
	// SendRate is the worker's limit per channel (SEND_RATE_PER_SECOND),
	// shown next to the dashboard's rates.
	SendRate float64
	// Registry receives the api's metrics and is served at /metrics; a new
	// one when nil (R22).
	Registry *prometheus.Registry
	// LLMRatePerMinute limits each client's LLM generations (R36g,
	// LLM_RATE_PER_MINUTE); 0: no limit.
	LLMRatePerMinute int
	// TrustProxy reports whether a peer is the proxy whose X-Real-IP names
	// the client (ProxyTrust("web") in compose); nil: never.
	TrustProxy func(net.IP) bool
}

// API holds the handlers' shared state.
type API struct {
	log        *slog.Logger
	http       *metrics.HTTP
	llmLimit   *clientLimiter
	trustProxy func(net.IP) bool
	db         *pgxpool.Pool
	llm        llmprovider.Resolution
	runner     *llm.Runner
	catalog    *segment.Catalog
	campaigns  *campaign.Service
	hub        *live.Hub
	sendRate   float64
}

type route struct {
	method  string
	pattern string
	handler http.HandlerFunc
}

// NewHandler returns the api router.
func NewHandler(d Deps) http.Handler {
	interval := d.LiveInterval
	if interval == 0 {
		interval = 500 * time.Millisecond
	}
	catalog := segment.NewCatalog(d.DB)
	reg := d.Registry
	if reg == nil {
		reg = metrics.NewRegistry()
	}
	a := &API{
		llmLimit:   newClientLimiter(d.LLMRatePerMinute),
		trustProxy: d.TrustProxy,
		http:       metrics.NewHTTP(reg),
		log:        d.Log,
		db:         d.DB,
		llm:        d.LLM,
		runner:     d.Runner,
		catalog:    catalog,
		campaigns:  campaign.NewService(d.DB, catalog, d.Runner, d.Messages).WithMetrics(metrics.NewLLM(reg)),
		hub:        live.NewHub(d.DB, interval, d.Log),
		sendRate:   d.SendRate,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", httpx.Liveness("api"))
	mux.HandleFunc("GET /readyz", httpx.Readiness("api", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
	// Inside the network only: nginx proxies /api/ alone (D16, D25).
	mux.Handle("GET /metrics", metrics.Handler(reg))
	routes := a.routes()
	for _, rt := range routes {
		mux.Handle(rt.method+" "+rt.pattern, a.gate(rt.method+" "+rt.pattern, rt.handler))
	}
	// Every other /api/ path: 405 on a known path, JSON 404 otherwise. The
	// 404 also proves the web proxy reaches Go (smoke test).
	mux.Handle("/api/", a.gate("unmatched", a.unmatched(routes)))
	return mux
}

func (a *API) routes() []route {
	return []route{
		{http.MethodGet, "/api/meta", a.meta},
		{http.MethodGet, "/api/campaigns", a.listCampaigns},
		{http.MethodPost, "/api/campaigns", a.createCampaign},
		{http.MethodGet, "/api/campaigns/{id}", a.getCampaign},
		{http.MethodPatch, "/api/campaigns/{id}", a.patchCampaign},
		{http.MethodPost, "/api/campaigns/{id}/segment", a.llmLimited(a.generateSegment)},
		{http.MethodPut, "/api/campaigns/{id}/segment", a.putSegment},
		{http.MethodPost, "/api/campaigns/{id}/content", a.llmLimited(a.generateContent)},
		{http.MethodPut, "/api/campaigns/{id}/content", a.putContent},
		{http.MethodGet, "/api/campaigns/{id}/preview", a.preview},
		{http.MethodGet, "/api/campaigns/{id}/llm-calls", a.llmCalls},
		{http.MethodPost, "/api/campaigns/{id}/approve", a.approveCampaign},
		{http.MethodPost, "/api/campaigns/{id}/send", a.sendCampaign},
		{http.MethodPost, "/api/campaigns/{id}/schedule", a.scheduleCampaign},
		{http.MethodDelete, "/api/campaigns/{id}/schedule", a.unscheduleCampaign},
		{http.MethodGet, "/api/campaigns/{id}/stats", a.stats},
		{http.MethodGet, "/api/campaigns/{id}/events", a.events},
	}
}

func (a *API) unmatched(routes []route) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var allow []string
		for _, rt := range routes {
			if pathMatches(rt.pattern, r.URL.Path) {
				allow = append(allow, rt.method)
			}
		}
		if len(allow) > 0 {
			w.Header().Set("Allow", strings.Join(allow, ", "))
			a.fail(w, r, apperr.New(apperr.MethodNotAllowed, "method not allowed on this route"))
			return
		}
		a.fail(w, r, apperr.New(apperr.NotFound, "route not found"))
	}
}

// pathMatches compares a mux pattern ("/api/campaigns/{id}") with a path.
func pathMatches(pattern, path string) bool {
	ps, xs := strings.Split(pattern, "/"), strings.Split(path, "/")
	if len(ps) != len(xs) {
		return false
	}
	for i := range ps {
		if strings.HasPrefix(ps[i], "{") {
			if xs[i] == "" {
				return false
			}
			continue
		}
		if ps[i] != xs[i] {
			return false
		}
	}
	return true
}

// model is the requested LLM model, shown next to the provider (R28g).
func (a *API) model() string {
	if a.runner == nil {
		return ""
	}
	return a.runner.Model()
}

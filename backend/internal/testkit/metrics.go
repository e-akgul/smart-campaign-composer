package testkit

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

// Sample is one scraped series: its labels and value.
type Sample struct {
	Labels map[string]string
	Value  float64
}

// Metrics are the scraped series by name.
type Metrics map[string][]Sample

// ScrapeURL reads base+"/metrics" over HTTP.
func ScrapeURL(t testing.TB, base string) Metrics {
	t.Helper()
	return Scrape(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, base+"/metrics", nil)
		if err != nil {
			t.Fatalf("GET /metrics: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("GET /metrics: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}))
}

// Scrape reads /metrics from a handler in the Prometheus text format.
func Scrape(t testing.TB, h http.Handler) Metrics {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /metrics: %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("GET /metrics: content type %q, want the text format", ct)
	}
	parser := expfmt.NewTextParser(model.UTF8Validation)
	families, err := parser.TextToMetricFamilies(rec.Body)
	if err != nil {
		t.Fatalf("parse /metrics: %v", err)
	}
	out := Metrics{}
	for name, f := range families {
		for _, m := range f.GetMetric() {
			s := Sample{Labels: map[string]string{}}
			for _, l := range m.GetLabel() {
				s.Labels[l.GetName()] = l.GetValue()
			}
			switch {
			case m.Counter != nil:
				s.Value = m.Counter.GetValue()
			case m.Gauge != nil:
				s.Value = m.Gauge.GetValue()
			case m.Histogram != nil:
				s.Value = float64(m.Histogram.GetSampleCount())
			default:
				continue
			}
			out[name] = append(out[name], s)
		}
	}
	return out
}

// Sum adds the samples of a series whose labels match every given pair
// ("channel", "sms", …); a histogram counts its observations.
func (m Metrics) Sum(name string, labels ...string) float64 {
	total := 0.0
next:
	for _, s := range m[name] {
		for i := 0; i+1 < len(labels); i += 2 {
			if s.Labels[labels[i]] != labels[i+1] {
				continue next
			}
		}
		total += s.Value
	}
	return total
}

// Package metrics keeps a minimal in-process HTTP request counter, served in
// the Prometheus text exposition format at GET /metrics.
//
// It is deliberately tiny: one counter keyed by method and status, plus an
// in-flight gauge and process uptime. Swap for a real client library when
// dashboards need histograms or labels beyond these.
package metrics

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Metrics records request counts. Create one with New.
type Metrics struct {
	mu        sync.Mutex
	startedAt time.Time
	requests  map[string]int64 // key: method + "\x00" + status
	inFlight  int64
}

// New returns an empty Metrics.
func New() *Metrics {
	return &Metrics{startedAt: time.Now(), requests: make(map[string]int64)}
}

// Middleware counts every request passing through it.
func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.inFlight++
		m.mu.Unlock()

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		m.mu.Lock()
		m.inFlight--
		m.requests[r.Method+"\x00"+strconv.Itoa(rec.status)]++
		m.mu.Unlock()
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Handler serves the current metrics in Prometheus text format.
func (m *Metrics) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		var b strings.Builder
		b.WriteString("# HELP http_requests_total Total HTTP requests handled.\n")
		b.WriteString("# TYPE http_requests_total counter\n")

		m.mu.Lock()
		keys := make([]string, 0, len(m.requests))
		for k := range m.requests {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			method, status, _ := strings.Cut(k, "\x00")
			fmt.Fprintf(&b, "http_requests_total{method=%q,status=%q} %d\n", method, status, m.requests[k])
		}
		inFlight := m.inFlight
		m.mu.Unlock()

		b.WriteString("# HELP http_requests_in_flight Current in-flight HTTP requests.\n")
		b.WriteString("# TYPE http_requests_in_flight gauge\n")
		fmt.Fprintf(&b, "http_requests_in_flight %d\n", inFlight)

		b.WriteString("# HELP process_uptime_seconds Seconds since process start.\n")
		b.WriteString("# TYPE process_uptime_seconds gauge\n")
		fmt.Fprintf(&b, "process_uptime_seconds %.3f\n", time.Since(m.startedAt).Seconds())

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write([]byte(b.String()))
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"
)

// ---------- Q6.1: capture the status code ----------

// http.ResponseWriter does not tell us the status code afterwards,
// so we wrap it and remember what WriteHeader was called with.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// ---------- Q6.2 and Q6.3: metrics kept in memory ----------

type endpointStats struct {
	Count        int
	Errors       int
	TotalLatency time.Duration
}

type Metrics struct {
	mu      sync.Mutex
	stats   map[string]*endpointStats
	started time.Time
}

func NewMetrics() *Metrics {
	return &Metrics{stats: make(map[string]*endpointStats), started: time.Now()}
}

func (m *Metrics) Record(endpoint string, status int, latency time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.stats[endpoint]
	if !ok {
		s = &endpointStats{}
		m.stats[endpoint] = s
	}
	s.Count++
	s.TotalLatency += latency
	if status >= 400 {
		s.Errors++
	}
}

func (m *Metrics) Summary() []map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []map[string]any
	for name, s := range m.stats {
		avg := float64(s.TotalLatency.Microseconds()) / float64(s.Count) / 1000
		out = append(out, map[string]any{
			"endpoint":       name,
			"requests":       s.Count,
			"errors":         s.Errors,
			"avg_latency_ms": fmt.Sprintf("%.2f", avg),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i]["endpoint"].(string) < out[j]["endpoint"].(string)
	})
	return out
}

// ---------- Q6.1: logging middleware ----------

func logging(m *Metrics, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		latency := time.Since(start)
		endpoint := r.Method + " " + r.URL.Path
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, latency)
		m.Record(endpoint, rec.status, latency)
	})
}

// ---------- handlers ----------

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func hello(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": "hello"})
}

func slow(w http.ResponseWriter, r *http.Request) {
	time.Sleep(300 * time.Millisecond)
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": "slow done"})
}

func fail(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": "something broke"})
}

// ---------- Q6.4: /health, and the metrics summary ----------

func health(m *Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"uptime": time.Since(m.started).Round(time.Second).String(),
		})
	}
}

func metricsHandler(m *Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": m.Summary()})
	}
}

func main() {
	m := NewMetrics()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", hello)
	mux.HandleFunc("GET /slow", slow)
	mux.HandleFunc("GET /fail", fail)
	mux.HandleFunc("GET /health", health(m))
	mux.HandleFunc("GET /metrics", metricsHandler(m))

	log.Println("Server running on :8083")
	log.Fatal(http.ListenAndServe(":8083", logging(m, mux)))
}

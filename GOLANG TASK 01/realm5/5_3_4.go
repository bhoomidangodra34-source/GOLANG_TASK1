package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

// ---------- token bucket (from Q5.1) ----------

type TokenBucket struct {
	mu         sync.Mutex
	tokens     float64
	capacity   float64
	refillRate float64
	lastRefill time.Time
}

func NewTokenBucket(capacity, refillRate float64) *TokenBucket {
	return &TokenBucket{tokens: capacity, capacity: capacity, refillRate: refillRate, lastRefill: time.Now()}
}

func (b *TokenBucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	b.tokens += now.Sub(b.lastRefill).Seconds() * b.refillRate
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}
	b.lastRefill = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// ---------- Q5.3: one bucket per IP ----------

type IPLimiter struct {
	mu         sync.Mutex
	buckets    map[string]*TokenBucket
	capacity   float64
	refillRate float64
}

func NewIPLimiter(capacity, refillRate float64) *IPLimiter {
	return &IPLimiter{
		buckets:    make(map[string]*TokenBucket),
		capacity:   capacity,
		refillRate: refillRate,
	}
}

// returns this IP's bucket, creating it the first time we see the IP
func (l *IPLimiter) get(ip string) *TokenBucket {
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[ip]
	if !ok {
		b = NewTokenBucket(l.capacity, l.refillRate)
		l.buckets[ip] = b
	}
	return b
}

// ---------- Q5.4: rate limit middleware (429) ----------

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func rateLimit(limiter *IPLimiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !limiter.get(clientIP(r)).Allow() {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests) // 429
			json.NewEncoder(w).Encode(map[string]any{
				"success": false,
				"error":   "too many requests, slow down",
			})
			return
		}
		next(w, r)
	}
}

// ---------- handlers and main ----------

func ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"success": true, "data": "pong"})
}

func main() {
	limiter := NewIPLimiter(3, 0.5) // each IP: burst of 3, then 1 request per second

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", rateLimit(limiter, ping)) // limited
	mux.HandleFunc("GET /free", ping)                     // not limited

	log.Println("Server running on :8082")
	log.Fatal(http.ListenAndServe(":8082", mux))
}

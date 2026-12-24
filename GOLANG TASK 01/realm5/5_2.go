package main

import (
	"fmt"
	"sync"
	"time"
)

// Sliding window: allow at most `limit` requests in any `window` of time.
type SlidingWindow struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   []time.Time // times of recent allowed requests
}

func NewSlidingWindow(limit int, window time.Duration) *SlidingWindow {
	return &SlidingWindow{limit: limit, window: window}
}

func (s *SlidingWindow) Allow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-s.window)

	// 1. forget requests that are older than the window
	i := 0
	for i < len(s.hits) && s.hits[i].Before(cutoff) {
		i++
	}
	s.hits = s.hits[i:]

	// 2. allow only if there is still room in the window
	if len(s.hits) < s.limit {
		s.hits = append(s.hits, now)
		return true
	}
	return false
}

func main() {
	sw := NewSlidingWindow(3, 2*time.Second) // max 3 requests in any 2 seconds

	for i := 1; i <= 5; i++ {
		fmt.Println("request", i, "allowed:", sw.Allow())
	}

	fmt.Println("waiting 2 seconds...")
	time.Sleep(2 * time.Second)

	for i := 6; i <= 8; i++ {
		fmt.Println("request", i, "allowed:", sw.Allow())
	}
}
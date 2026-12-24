package main

import (
	"fmt"
	"sync"
	"time"
)

type TokenBucket struct {
	mu         sync.Mutex
	tokens     float64   // tokens in the bucket right now
	capacity   float64   // the bucket can hold at most this many
	refillRate float64   // tokens added per second
	lastRefill time.Time // when we last added tokens
}

func NewTokenBucket(capacity, refillRate float64) *TokenBucket {
	return &TokenBucket{
		tokens:     capacity, // starts full
		capacity:   capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

func (b *TokenBucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	// 1. add the tokens that arrived since last time
	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens += elapsed * b.refillRate
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}
	b.lastRefill = now

	// 2. spend one token if we have it
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

func main() {
	bucket := NewTokenBucket(3, 1) // holds 3 tokens, gets 1 new token per second

	for i := 1; i <= 5; i++ {
		fmt.Println("request", i, "allowed:", bucket.Allow())
	}

	fmt.Println("waiting 2 seconds...")
	time.Sleep(2 * time.Second)

	for i := 6; i <= 8; i++ {
		fmt.Println("request", i, "allowed:", bucket.Allow())
	}
}

package main

import (
	"fmt"
	"sync"
)

const (
	workers   = 100
	perWorker = 1000 // correct final answer: 100 * 1000 = 100000
)

// ---------- Version 1: sync.Mutex (a lock) ----------

type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	c.value++
	c.mu.Unlock()
}

func withMutex() int {
	var c Counter
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				c.Inc()
			}
		}()
	}
	wg.Wait()
	return c.value
}

// ---------- Version 2: channels (one owner goroutine) ----------

func withChannel() int {
	inc := make(chan struct{})
	result := make(chan int)

	// only this goroutine ever touches count
	go func() {
		count := 0
		for range inc {
			count++
		}
		result <- count
	}()

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				inc <- struct{}{} // ask the owner to add 1
			}
		}()
	}
	wg.Wait()
	close(inc)

	return <-result
}

func main() {
	fmt.Println("mutex version:  ", withMutex())
	fmt.Println("channel version:", withChannel())
}

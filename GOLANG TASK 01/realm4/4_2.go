package main

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, done chan struct{}) {
	defer close(done) // tell main "I have finished"

	for i := 1; ; i++ {
		select {
		case <-ctx.Done():
			fmt.Println("worker: stop signal received, exiting")
			return
		default:
			fmt.Println("worker: working...", i)
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go worker(ctx, done)

	time.Sleep(2 * time.Second)
	fmt.Println("main: telling worker to stop")
	cancel()

	<-done // wait until the worker has really finished
	fmt.Println("main: done")
}

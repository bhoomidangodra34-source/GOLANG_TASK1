package main

import (
	"context"
	"fmt"
	"time"
)

// pretend this is a slow database call (takes 3 seconds)
func slowDBCall(ctx context.Context) (string, error) {
	select {
	case <-time.After(3 * time.Second):
		return "data from DB", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	result, err := slowDBCall(ctx)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(result)
}

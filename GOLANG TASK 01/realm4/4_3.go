package main

import (
	"fmt"
	"time"
)

func main() {
	fast := make(chan string)
	slow := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		fast <- "reply from fast server"
	}()

	go func() {
		time.Sleep(3 * time.Second)
		slow <- "reply from slow server"
	}()

	select {
	case msg := <-fast:
		fmt.Println(msg)
	case msg := <-slow:
		fmt.Println(msg)
	case <-time.After(2 * time.Second):
		fmt.Println("timeout: nobody replied in time")
	}
}

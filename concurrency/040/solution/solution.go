// Exercise: Channels and timeouts
// Use select with time.After to handle slow channel operations.
// Note (Go 1.23+/1.27): time.After timers are garbage-collected promptly even if not fired.

package main

import (
	"fmt"
	"time"
)

func slowTask(c chan<- string) {
	for {
		time.Sleep(10 * time.Second)
		c <- "10 seconds passed"
	}
}

func main() {
	c := make(chan string)
	go slowTask(c)

	for {
		select {
		case msg := <-c:
			fmt.Println(msg)
		case <-time.After(3 * time.Second):
			fmt.Println("Timeout!")
		}
	}
}

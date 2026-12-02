// Exercise: Channels and timeouts
// Launch a goroutine that waits 10 seconds before sending "10 seconds passed" into c.
// In main, select between receiving from c and a 3-second timeout via time.After.

package main

import (
	"fmt"
	"time"
)

func slowTask(c chan<- string) {
	// TODO: Loop, sleep 10 seconds, and send "10 seconds passed" into c.
	_ = c
	_ = time.Second
}

func main() {
	c := make(chan string)
	go slowTask(c)

	// TODO: Select between <-c and <-time.After(3 * time.Second).
	_ = c
	fmt.Println("TODO")
}

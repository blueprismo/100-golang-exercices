// Exercise: Range over an unbuffered channel
// Create an unbuffered int channel and a producer goroutine that sends the current second
// every second (for example, 5 times, then closes the channel).
// Iterate over the channel with range in main.

package main

import (
	"fmt"
	"time"
)

func sendSeconds(c chan<- int) {
	// TODO: Send time.Now().Second() each second, then close(c) when finished.
	_ = c
	_ = time.Second
}

func main() {
	c := make(chan int)
	// TODO: Start sendSeconds(c) in a goroutine and range over c.
	_, _ = c, sendSeconds
	fmt.Println("TODO")
}

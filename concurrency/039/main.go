// Exercise: Select with multiple channels
// Create three channels (c1, c2, c3) and launch three goroutines running sendName(c, label)
// which sends its label every 2 seconds.
// Use a select loop in main to print messages from whichever channel is ready first.

package main

import (
	"fmt"
	"time"
)

func sendName(c chan<- string, label string) {
	// TODO: Loop forever, sending label to c and sleeping 2 seconds.
	_, _ = c, label
	_ = time.Second
}

func main() {
	c1 := make(chan string)
	c2 := make(chan string)
	c3 := make(chan string)

	// TODO: Launch three sendName goroutines and read from c1, c2, c3 using select.
	_, _, _ = c1, c2, c3
	_ = sendName
	fmt.Println("TODO")
}

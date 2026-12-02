// Exercise: Channels
// Send "Hello from f1" from f1 into channel c, and receive and print it in f2.

package main

import (
	"fmt"
	"time"
)

func f1(c chan string) {
	// TODO: Send "Hello from f1" into c.
	_ = c
}

func f2(c chan string) {
	// TODO: Receive from c and print "I am f2 and..." followed by the message.
	_ = c
	fmt.Println("TODO")
}

func main() {
	// TODO: Create an unbuffered chan string and run f1 and f2 as goroutines.
	time.Sleep(1 * time.Second)
}

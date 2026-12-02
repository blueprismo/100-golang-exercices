// Exercise: Select with multiple channels
// Multiplex messages from three goroutines using a select statement.

package main

import (
	"fmt"
	"time"
)

func sendName(c chan<- string, label string) {
	for {
		c <- label
		time.Sleep(2 * time.Second)
	}
}

func main() {
	c1 := make(chan string)
	c2 := make(chan string)
	c3 := make(chan string)

	go sendName(c1, "John")
	go sendName(c2, "Mary")
	go sendName(c3, "Fritz")

	// Loop forever printing whichever channel delivers next (Ctrl+C to stop).
	for {
		select {
		case msg := <-c1:
			fmt.Println(msg)
		case msg := <-c2:
			fmt.Println(msg)
		case msg := <-c3:
			fmt.Println(msg)
		}
	}
}

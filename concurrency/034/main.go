// Exercise: Buffered channels
// Create a buffered string channel with capacity 4, send 4 strings into it,
// and read them back using popMessage.

package main

import "fmt"

func popMessage(c <-chan string) {
	msg := <-c
	fmt.Println(msg)
}

func main() {
	// TODO: Create make(chan string, 4), send 4 strings, and call popMessage 4 times.
	_ = popMessage
}

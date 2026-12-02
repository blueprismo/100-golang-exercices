// Exercise: Closing channels
// Closing a buffered channel still allows receivers to drain already-buffered values.

package main

import "fmt"

func main() {
	c := make(chan string, 2)

	c <- "Hello"
	c <- "How are you?"

	fmt.Println(<-c)
	close(c)

	// Remaining buffered values can still be read after close().
	if msg, ok := <-c; ok {
		fmt.Println(msg)
	}

	// Subsequent reads immediately return the zero value and ok == false.
	msg, ok := <-c
	fmt.Printf("after drain: msg=%q, ok=%t\n", msg, ok)
}

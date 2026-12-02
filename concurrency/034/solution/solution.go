// Exercise: Buffered channels
// Send 4 strings into a buffered channel of capacity 4 and read them in FIFO order.

package main

import "fmt"

func popMessage(c <-chan string) {
	msg := <-c
	fmt.Println(msg)
}

func main() {
	c := make(chan string, 4)
	c <- "My"
	c <- "Name"
	c <- "is"
	c <- "Enin"

	for range 4 {
		popMessage(c)
	}
}

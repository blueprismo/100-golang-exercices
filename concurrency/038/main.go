// Exercise: Channel directions (send-only)
// Create a function send(c chan<- string) that can only send to c.
// Call send(c) and print the received value in main.

package main

import "fmt"

func main() {
	c := make(chan string, 1)
	// TODO: Define send(c chan<- string), call send(c), and print <-c.
	_ = c
	fmt.Println("TODO")
}

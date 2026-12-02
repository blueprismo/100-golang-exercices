// Exercise: Channel directions (receive-only)
// A <-chan T parameter enforces at compile time that the function can only receive.

package main

import "fmt"

func receive(c <-chan string) {
	fmt.Println(<-c)
}

func main() {
	c := make(chan string, 1)
	c <- "Hello World!"
	receive(c)
}

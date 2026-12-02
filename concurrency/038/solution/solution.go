// Exercise: Channel directions (send-only)
// A chan<- T parameter enforces at compile time that the function can only send.

package main

import "fmt"

func send(c chan<- string) {
	c <- "Only send"
}

func main() {
	c := make(chan string, 1)
	send(c)
	fmt.Println(<-c)
}

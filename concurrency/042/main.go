// Exercise: Range over a buffered channel
// Create a buffered int channel of capacity 5, send 5 numbers, close the channel,
// and iterate over all values with range.
// Remember: ranging over a channel blocks until the channel is closed!

package main

import "fmt"

func main() {
	c := make(chan int, 5)
	// TODO: Send 5 integers into c, close(c), and print each element with for element := range c.
	_ = c
	fmt.Println("TODO")
}

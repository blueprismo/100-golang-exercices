// Exercise: Range over a buffered channel
// Buffered channels must be closed so that a range loop terminates instead of deadlocking.

package main

import "fmt"

func main() {
	c := make(chan int, 5)

	c <- 3
	c <- 6
	c <- 8
	c <- 22
	c <- 1
	close(c)

	for element := range c {
		fmt.Println(element)
	}
}

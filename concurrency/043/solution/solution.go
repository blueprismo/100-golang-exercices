// Exercise: Range over an unbuffered channel
// Stream values from a goroutine over an unbuffered channel and close it when done.

package main

import (
	"fmt"
	"time"
)

func sendSeconds(c chan<- int) {
	defer close(c)
	for range 5 {
		c <- time.Now().Second()
		time.Sleep(time.Second)
	}
}

func main() {
	c := make(chan int)
	go sendSeconds(c)

	for second := range c {
		fmt.Println(second)
	}
}

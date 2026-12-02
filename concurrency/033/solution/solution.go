// Exercise: Channels
// Communicate between two goroutines using an unbuffered channel.

package main

import (
	"fmt"
	"sync"
)

func f1(c chan<- string) {
	c <- "Hello from f1"
}

func f2(c <-chan string) {
	msg := <-c
	fmt.Println("I am f2 and...", msg)
}

func main() {
	c := make(chan string)

	var wg sync.WaitGroup
	wg.Go(func() { f1(c) })
	wg.Go(func() { f2(c) })
	wg.Wait()
}

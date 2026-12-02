// Exercise: Channel synchronization
// Wait for the task goroutine to finish by receiving from the done channel.

package main

import (
	"fmt"
	"time"
)

func task(done chan<- struct{}) {
	fmt.Print("running...")
	time.Sleep(time.Second)
	fmt.Println("done")

	done <- struct{}{}
}

func main() {
	done := make(chan struct{})
	go task(done)

	// TODO: Block until task signals completion on done.
}

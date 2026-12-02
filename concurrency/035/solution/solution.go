// Exercise: Channel synchronization
// Block until a goroutine signals completion via a channel.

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

	// Block until task sends its completion signal.
	<-done
}

// Exercise: Sequential execution with channels
// Run task1 as a goroutine and start task2 only after task1 completes.

package main

import (
	"fmt"
	"time"
)

func task1(done chan<- bool) {
	fmt.Print("running Task1 goroutine...")
	time.Sleep(time.Second)
	fmt.Println("done")
	done <- true
}

func task2(done chan<- bool) {
	fmt.Println("Task2 goroutine...")
	done <- true
}

func main() {
	done := make(chan bool, 1)
	fmt.Println("I am running in the main goroutine concurrently")

	go task1(done)
	if <-done {
		go task2(done)
		<-done
	}
}

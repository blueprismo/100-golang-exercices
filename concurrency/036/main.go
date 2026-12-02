// Exercise: Sequential execution with channels
// Run task1 as a goroutine and start task2 ONLY after task1 finishes.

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

	// TODO: Start task1, wait for done, then start task2 and wait for it to finish.
	_, _, _ = done, task1, task2
}

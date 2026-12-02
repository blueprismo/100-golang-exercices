// Exercise: Multiple Goroutines (Concurrency Recap)
// Run two goroutines concurrently and synchronize completion with sync.WaitGroup.Go (Go 1.25+).

package main

import (
	"fmt"
	"sync"
	"time"
)

func numbers() {
	for i := range 10 {
		fmt.Printf("%d ", i)
		time.Sleep(200 * time.Millisecond)
	}
}

func letters() {
	for i := range 10 {
		fmt.Printf("%c ", 'a'+i)
		time.Sleep(200 * time.Millisecond)
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Go(numbers)
	wg.Go(letters)
	wg.Wait()

	fmt.Println("\nmain finished")
}

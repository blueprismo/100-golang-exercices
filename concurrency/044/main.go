// Exercise: Multiple Goroutines (Concurrency Recap)
// Create two functions:
// - numbers(): prints 0..9, waiting 200ms between each number.
// - letters(): prints 'a'..'j', waiting 200ms between each letter.
// Run both concurrently using sync.WaitGroup.Go (Go 1.25+) and wait for both to finish.

package main

import (
	"fmt"
	"sync"
	"time"
)

func numbers() {
	// TODO: Print 0..9 with a 200ms pause between iterations.
	_ = time.Millisecond
}

func letters() {
	// TODO: Print 'a'..'j' with a 200ms pause between iterations.
}

func main() {
	var wg sync.WaitGroup
	// TODO: Launch numbers and letters concurrently with wg.Go and call wg.Wait().
	_, _, _ = &wg, numbers, letters
	fmt.Println("TODO")
}

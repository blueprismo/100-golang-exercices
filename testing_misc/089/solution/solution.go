// Exercise: Mutexes and WaitGroups
// Protect shared state with sync.Mutex and coordinate goroutines with sync.WaitGroup.Go (Go 1.25+).
// Try running with the race detector: go run -race solution.go

package main

import (
	"fmt"
	"sync"
)

type SafeCounter struct {
	mu sync.Mutex
	n  int
}

func (c *SafeCounter) Inc() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func main() {
	var c SafeCounter
	var wg sync.WaitGroup

	for range 5 {
		wg.Go(func() {
			for range 100_000 {
				c.Inc()
			}
		})
	}

	wg.Wait()
	fmt.Println(c.Value())
}

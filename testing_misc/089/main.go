// Exercise: Mutexes and WaitGroups
// Protect a shared counter with sync.Mutex and spawn 5 concurrent goroutines using
// Go 1.25+'s sync.WaitGroup.Go, each incrementing the counter 100,000 times.
// Verify the final value is exactly 500,000 (and run with `go run -race`!).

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

	// TODO: Spawn 5 goroutines with wg.Go, each calling c.Inc() 100_000 times, then call wg.Wait().
	_ = &wg
	fmt.Println(c.Value())
}

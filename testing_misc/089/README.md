# Exercise 89: Mutexes and `sync.WaitGroup.Go`

## Preventing Data Races with `sync.Mutex`

When multiple goroutines read and write shared memory concurrently, protect critical sections with a `sync.Mutex`:

```go
type SafeCounter struct {
    mu sync.Mutex
    n  int
}
```

Combined with **Go 1.25+'s `sync.WaitGroup.Go`**, coordinating concurrent workers becomes concise and eliminates mismatched `Add`/`Done` bugs:

```go
var wg sync.WaitGroup
for range 5 {
    wg.Go(func() {
        for range 100_000 {
            c.Inc()
        }
    })
}
wg.Wait()
```

### Race Detector & Leak Profiling

- Run with Go's built-in race detector: `go run -race ./testing_misc/089/solution`
- Try commenting out `c.mu.Lock()` / `c.mu.Unlock()` and re-running with `-race` to see Go catch the data race!
- In **Go 1.27**, you can also inspect blocked/leaked goroutines using the new `goroutineleak` profile in `runtime/pprof`.

## Your Task

Spawn 5 goroutines using `wg.Go`, each calling `c.Inc()` 100,000 times, wait with `wg.Wait()`, and verify the final count is `500000`.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>

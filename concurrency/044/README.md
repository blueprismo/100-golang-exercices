# Exercise 44: Multiple Goroutines with `sync.WaitGroup.Go`

## Coordinating Multiple Goroutines

Instead of guessing how long to `time.Sleep`, use `sync.WaitGroup` to wait until all goroutines finish.

Since **Go 1.25**, `wg.Go(fn)` launches a goroutine, increments the counter, and calls `Done()` automatically when `fn` returns — eliminating the classic `wg.Add(1)` / `defer wg.Done()` boilerplate:

```go
var wg sync.WaitGroup
wg.Go(numbers)
wg.Go(letters)
wg.Wait()
```

> **Go 1.27 Concurrency Debugging:** Go 1.27 makes the **`goroutineleak`** profile generally available (`runtime/pprof` and `/debug/pprof/goroutineleak`) to detect goroutines permanently blocked on unreachable channels or mutexes. For deterministic unit testing of concurrent/timed code, also explore `testing/synctest` (with `synctest.Sleep` in Go 1.27).

## Your Task

1. Implement `numbers()` to print `0` through `9`, pausing 200ms between each value.
2. Implement `letters()` to print `'a'` through `'j'`, pausing 200ms between each value.
3. Launch both concurrently with `wg.Go` and wait for both to complete with `wg.Wait()`.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>

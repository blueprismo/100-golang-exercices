# Exercise 45: Tickers

## Periodic Events with `time.NewTicker`

A `time.Ticker` delivers timestamps on its channel `ticker.C` at regular intervals. Always prefer `time.NewTicker` with `defer ticker.Stop()` over `time.Tick` so you have explicit lifecycle control:

```go
ticker := time.NewTicker(time.Second)
defer ticker.Stop()
```

> **Go 1.23–1.27 Note:** Timer and ticker channels are always synchronous (unbuffered) and are garbage-collected promptly once no longer referenced (`asynctimerchan` was permanently removed in Go 1.27).

## Your Task

1. Create a 1-second ticker with `time.NewTicker(time.Second)` and `defer ticker.Stop()`.
2. Use `select` with `ticker.C` and `time.After(5 * time.Second)` to print each tick for 5 seconds, then exit cleanly.

<!-- starter:start -->
```go
// Exercise: Tickers
// Create a ticker with time.NewTicker(time.Second) (and defer ticker.Stop()).
// Print "Tick" on each tick for 5 seconds, then exit cleanly.

package main

import (
	"fmt"
	"time"
)

func main() {
	// TODO: Create a time.NewTicker(time.Second), defer ticker.Stop(), and print "Tick" for 5 seconds.
	_ = time.Second
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Tickers
// Use time.NewTicker with defer ticker.Stop() and a done channel for clean shutdown.
// Note (Go 1.23+/1.27): Ticker channels are synchronous (unbuffered) and garbage-collected when unreferenced.

package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	done := time.After(5 * time.Second)

	for {
		select {
		case <-done:
			fmt.Println("Done!")
			return
		case t := <-ticker.C:
			fmt.Println("Tick at", t.Format(time.TimeOnly))
		}
	}
}
```
<!-- solution:end -->

</details>

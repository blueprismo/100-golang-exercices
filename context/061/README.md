# Exercise 61: Context with Timeout

## Relative Timeouts with `context.WithTimeout`

`context.WithTimeout(parent, duration)` is a convenient wrapper around `context.WithDeadline(parent, time.Now().Add(duration))`. Always call `defer cancel()` right after creating it.

> **Modern Go Tip:** Need a custom error explaining *why* a context timed out or was canceled? Look up `context.WithTimeoutCause` and `context.WithCancelCause` (plus `context.Cause(ctx)`).

## Your Task

1. Replace `context.WithCancel` with `context.WithTimeout(ctx, 1500*time.Millisecond)` and `defer cancel()`.
2. Observe how both `doSomething` (using `break sendLoop`) and `doAnother` stop cleanly with `context deadline exceeded`.

<!-- starter:start -->
```go
// Exercise: Contexts - Canceling with context.WithTimeout
// Use context.WithTimeout(ctx, 1500*time.Millisecond) instead of computing a deadline manually.

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func doSomething(ctx context.Context) {
	// TODO: Replace this with ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond) and defer cancel().
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	printCh := make(chan int)

	var wg sync.WaitGroup
	wg.Go(func() {
		doAnother(ctx, printCh)
	})

sendLoop:
	for num := 1; num <= 3; num++ {
		select {
		case printCh <- num:
			time.Sleep(time.Second)
		case <-ctx.Done():
			break sendLoop
		}
	}

	cancel()
	wg.Wait()
	fmt.Println("doSomething: finished")
}

func doAnother(ctx context.Context, printCh <-chan int) {
	for {
		select {
		case <-ctx.Done():
			if err := ctx.Err(); err != nil {
				fmt.Printf("doAnother err: %v\n", err)
			}
			fmt.Println("doAnother: finished")
			return
		case num := <-printCh:
			fmt.Printf("doAnother: %d\n", num)
		}
	}
}

func main() {
	doSomething(context.Background())
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Contexts - Canceling with context.WithTimeout
// Specify a relative timeout duration; Go automatically cancels the context when it expires.

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func doSomething(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()

	printCh := make(chan int)

	var wg sync.WaitGroup
	wg.Go(func() {
		doAnother(ctx, printCh)
	})

sendLoop:
	for num := 1; num <= 3; num++ {
		select {
		case printCh <- num:
			time.Sleep(time.Second)
		case <-ctx.Done():
			break sendLoop
		}
	}

	cancel()
	wg.Wait()
	fmt.Println("doSomething: finished")
}

func doAnother(ctx context.Context, printCh <-chan int) {
	for {
		select {
		case <-ctx.Done():
			if err := ctx.Err(); err != nil {
				fmt.Printf("doAnother err: %v\n", err)
			}
			fmt.Println("doAnother: finished")
			return
		case num := <-printCh:
			fmt.Printf("doAnother: %d\n", num)
		}
	}
}

func main() {
	doSomething(context.Background())
}
```
<!-- solution:end -->

</details>

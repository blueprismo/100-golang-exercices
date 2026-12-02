# Exercise 60: Context with Deadline

## Automatic Cancellation at a Specific Time

`context.WithDeadline(parent, deadline)` automatically cancels the context when the clock passes `deadline`. Always call `defer cancel()` to release timer resources early if work finishes before the deadline.

### Watch Out for `break` Inside `select`

A plain `break` inside a `select` only breaks out of the `select` statement — **not** the enclosing `for` loop! Use a **labeled break** (`break sendLoop`) to exit the loop cleanly:

```go
sendLoop:
for num := 1; num <= 3; num++ {
    select {
    case printCh <- num:
        time.Sleep(time.Second)
    case <-ctx.Done():
        break sendLoop
    }
}
```

## Your Task

1. Derive a context with a 1.5-second deadline using `context.WithDeadline` and `defer cancel()`.
2. Send numbers `1..3` to `doAnother` with a 1-second delay between sends, exiting the loop cleanly when `<-ctx.Done()` fires.
3. Wait for `doAnother` to finish using `sync.WaitGroup.Go`.

<!-- starter:start -->
```go
// Exercise: Contexts - Canceling with context.WithDeadline
// Set a deadline 1.5 seconds from now using context.WithDeadline.
// Send numbers 1..3 with a 1-second pause, and break out of the outer loop when ctx.Done() fires.

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func doSomething(ctx context.Context) {
	deadline := time.Now().Add(1500 * time.Millisecond)
	// TODO: Derive ctx, cancel := context.WithDeadline(ctx, deadline) and defer cancel().
	_ = deadline

	printCh := make(chan int)

	var wg sync.WaitGroup
	wg.Go(func() {
		doAnother(ctx, printCh)
	})

	// TODO: Send numbers 1..3 with a 1-second delay, breaking out of the loop on <-ctx.Done().
	_ = printCh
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
// Exercise: Contexts - Canceling with context.WithDeadline
// Automatically cancel work once an absolute wall-clock deadline is reached.

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func doSomething(ctx context.Context) {
	deadline := time.Now().Add(1500 * time.Millisecond)
	ctx, cancel := context.WithDeadline(ctx, deadline)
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
			// A labeled break exits the outer for loop, not just the select!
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

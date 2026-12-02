# Exercise 59: Context Cancellation

## What is Context Cancellation?

Context cancellation is a mechanism to signal that work should be stopped. It's essential for:
- **Resource cleanup**: Stop operations when they're no longer needed
- **Timeout handling**: Cancel slow operations
- **User cancellation**: Stop work when users cancel requests
- **Graceful shutdown**: Clean up when the application is stopping

## context.WithCancel()

`context.WithCancel()` creates a cancellable context:

```go
ctx, cancel := context.WithCancel(parentCtx)
defer cancel() // Always call cancel to free resources
```

Returns:
- **ctx**: The new cancellable context
- **cancel**: A function that cancels the context when called

## The Done Channel

Cancelled contexts signal through their `Done()` channel:

```go
select {
case <-ctx.Done():
    fmt.Println("Context cancelled!")
    return ctx.Err() // Returns cancellation reason
case result := <-workChannel:
    fmt.Println("Work completed:", result)
}
```

## Select with Context

The common pattern for cancellable operations:

```go
for {
    select {
    case <-ctx.Done():
        fmt.Println("Stopping due to cancellation")
        return
    case data := <-dataChannel:
        fmt.Println("Processing:", data)
    }
}
```

## Why Use Select with Context?

- **Responsive cancellation**: Check for cancellation between operations
- **Clean shutdown**: Exit loops and functions when cancelled
- **Resource management**: Stop goroutines that are no longer needed

## Your Task

This is a complex exercise involving:

1. **Create a cancellable context** using `context.WithCancel()`
2. **Create an unbuffered int channel** for communication
3. **Start a goroutine** (`doAnother`) that waits for cancellation or data
4. **Send data through the channel** (numbers 1-3)
5. **Cancel the context** to stop the goroutine
6. **Use select in the goroutine** to handle both cancellation and data

## Key Concepts

- `ctx.Done()` returns a channel that closes when context is cancelled
- Always call the cancel function to clean up resources
- Use select to make your goroutines responsive to cancellation

<!-- starter:start -->
```go
// Exercise: Contexts - Cancellation with context.WithCancel
// Create a cancellable context, send numbers 1..3 to a worker goroutine over printCh,
// then cancel the context so the worker exits cleanly.

package main

import (
	"context"
	"fmt"
	"sync"
)

func doSomething(ctx context.Context) {
	// TODO: Create ctx, cancel := context.WithCancel(ctx) with defer cancel().
	// Launch doAnother(ctx, printCh) via sync.WaitGroup.Go, send 1..3, cancel(), and wg.Wait().
	var wg sync.WaitGroup
	_, _, _ = ctx, &wg, doAnother
	fmt.Println("doSomething: TODO")
}

func doAnother(ctx context.Context, printCh <-chan int) {
	// TODO: Select on <-ctx.Done() (printing ctx.Err() and returning) and num := <-printCh.
	_, _ = ctx, printCh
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
// Exercise: Contexts - Cancellation with context.WithCancel
// Signal a worker goroutine to stop by canceling its context.

package main

import (
	"context"
	"fmt"
	"sync"
)

func doSomething(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	printCh := make(chan int)

	var wg sync.WaitGroup
	wg.Go(func() {
		doAnother(ctx, printCh)
	})

	for num := 1; num <= 3; num++ {
		printCh <- num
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

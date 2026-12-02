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

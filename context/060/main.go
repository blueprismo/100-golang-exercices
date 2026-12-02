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

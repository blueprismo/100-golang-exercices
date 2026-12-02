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

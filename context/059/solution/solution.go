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

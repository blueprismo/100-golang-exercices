// Exercise: Contexts - Background
// Use context.Background() as the root context in main, init, and tests.

package main

import (
	"context"
	"fmt"
)

func doSomething(ctx context.Context) {
	_ = ctx
	fmt.Println("Doing something!")
}

func main() {
	ctx := context.Background()
	doSomething(ctx)
}

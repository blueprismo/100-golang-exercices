// Exercise: Contexts - Background
// Use context.Background() as the root context at the top level of your program.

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
	// TODO: Initialize ctx := context.Background() and pass it to doSomething(ctx).
	_ = doSomething
	_ = context.Background
}

// Exercise: Contexts - Introduction
// Pass a context.TODO() when you are not yet sure which context to use.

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
	ctx := context.TODO()
	doSomething(ctx)
}

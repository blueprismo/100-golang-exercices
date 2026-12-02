// Exercise: Contexts - Introduction
// Create a function doSomething(ctx context.Context) that prints "Doing something!".
// In main, create ctx := context.TODO() and pass it to doSomething.

package main

import (
	"context"
	"fmt"
)

func main() {
	// TODO: Create doSomething(ctx context.Context), initialize ctx := context.TODO(), and call it.
	_ = context.TODO
	fmt.Println("TODO")
}

// Exercise: Contexts - Immutability
// Verify that overriding a value in a child context leaves the parent context unchanged.

package main

import (
	"context"
	"fmt"
)

type ctxKey string

const nameKey ctxKey = "name"

func doAnother(ctx context.Context) {
	fmt.Println("doAnother: name is", ctx.Value(nameKey))
}

func doSomething(ctx context.Context) {
	fmt.Println("doSomething (before): name is", ctx.Value(nameKey))
	anotherCtx := context.WithValue(ctx, nameKey, "Mary")
	doAnother(anotherCtx)
	// TODO: Print ctx.Value(nameKey) again to observe that ctx was not mutated.
}

func main() {
	ctx := context.WithValue(context.Background(), nameKey, "John")
	doSomething(ctx)
}

// Exercise: Contexts - Immutability
// Contexts are immutable: deriving anotherCtx wraps ctx without mutating it.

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
	fmt.Println("doSomething (after): name is", ctx.Value(nameKey))
}

func main() {
	ctx := context.WithValue(context.Background(), nameKey, "John")
	doSomething(ctx)
}

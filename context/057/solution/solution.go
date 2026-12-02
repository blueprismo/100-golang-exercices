// Exercise: Contexts - Chaining contexts
// Child contexts can override keys for downstream callers without affecting parent contexts.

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
	fmt.Println("doSomething: name is", ctx.Value(nameKey))
	anotherCtx := context.WithValue(ctx, nameKey, "Mary")
	doAnother(anotherCtx)
}

func main() {
	ctx := context.WithValue(context.Background(), nameKey, "John")
	doSomething(ctx)
}

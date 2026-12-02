// Exercise: Contexts - Storing request-scoped values
// Attach a value to a context with context.WithValue using a custom key type,
// and retrieve it in doSomething with ctx.Value.

package main

import (
	"context"
	"fmt"
)

type ctxKey string

const nameKey ctxKey = "name"

func doSomething(ctx context.Context) {
	// TODO: Print ctx.Value(nameKey).
	_, _ = ctx, nameKey
	fmt.Println("TODO")
}

func main() {
	ctx := context.Background()
	// TODO: Derive a child context with context.WithValue(ctx, nameKey, "John").
	doSomething(ctx)
}

// Exercise: Contexts - Chaining contexts
// Create a doAnother(ctx context.Context) function that prints ctx.Value(nameKey).
// Inside doSomething, derive anotherCtx := context.WithValue(ctx, nameKey, "Mary")
// and pass it to doAnother.

package main

import (
	"context"
	"fmt"
)

type ctxKey string

const nameKey ctxKey = "name"

// TODO: Define doAnother(ctx context.Context) and print ctx.Value(nameKey).

func doSomething(ctx context.Context) {
	fmt.Println("doSomething: name is", ctx.Value(nameKey))
	// TODO: Derive anotherCtx with nameKey="Mary" and pass it to doAnother.
}

func main() {
	ctx := context.WithValue(context.Background(), nameKey, "John")
	doSomething(ctx)
}

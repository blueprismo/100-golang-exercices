// Exercise: Contexts - Storing request-scoped values
// Always use a custom unexported key type to avoid key collisions across packages.

package main

import (
	"context"
	"fmt"
)

type ctxKey string

const nameKey ctxKey = "name"

func doSomething(ctx context.Context) {
	fmt.Println("doSomething: name is", ctx.Value(nameKey))
}

func main() {
	ctx := context.Background()
	ctx = context.WithValue(ctx, nameKey, "John")
	doSomething(ctx)
}

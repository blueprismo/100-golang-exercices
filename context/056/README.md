# Exercise 56: Context with Values

## Passing Request-Scoped Data

`context.WithValue(parent, key, val)` derives a new context carrying a key-value pair.

### Best Practice: Use a Custom Key Type

Always define an unexported custom type for context keys (e.g. `type ctxKey string`) instead of raw `string` literals so keys from different packages can never collide:

```go
type ctxKey string

const nameKey ctxKey = "name"

ctx := context.WithValue(context.Background(), nameKey, "John")
fmt.Println(ctx.Value(nameKey))
```

## Your Task

1. Derive a child context with `context.WithValue(ctx, nameKey, "John")`.
2. Retrieve and print `ctx.Value(nameKey)` inside `doSomething`.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>

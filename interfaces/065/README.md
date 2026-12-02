# Exercise 65: Empty Interface (`any`)

## What Is `any`?

The empty interface (`interface{}`) specifies zero methods, so **every** Go type satisfies it. Since Go 1.18, Go provides the predeclared alias **`any`** (`type any = interface{}`), which is now the idiomatic spelling in modern Go code:

```go
type human map[string]any
```

## Your Task

1. Define `type human map[string]any`.
2. Create a `person` map with `"name"` (`string`), `"age"` (`int`), and `"height"` (`float64`).
3. Print the map using `fmt.Printf("%+v\n", person)`.

<!-- starter:start -->
```go
// Exercise: Empty interfaces (any)
// "any" is Go's built-in alias for interface{} — every type satisfies it.
// Define type human map[string]any, store name ("Alice"), age (21), and height (167.64),
// and print the map.

package main

import "fmt"

// TODO: Declare type human map[string]any.

func main() {
	// TODO: Create a human map, populate name, age, height, and print it with fmt.Printf("%+v\n", person).
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Empty interfaces (any)
// "any" is a predeclared alias for interface{} that can hold a value of any type.

package main

import "fmt"

type human map[string]any

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	fmt.Printf("%+v\n", person)
}
```
<!-- solution:end -->

</details>

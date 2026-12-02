# Exercise 66: Type Assertions with `any`

## Extracting Concrete Types from `any`

Values stored inside `map[string]any` have static type `any`. Writing `person["age"] + 1` fails to compile:

```text
invalid operation: person["age"] + 1 (mismatched types any and untyped int)
```

To use the underlying value as an `int`, extract it with a **type assertion**:

```go
person["age"] = person["age"].(int) + 1
```

> **Caution:** Single-value assertions panic if the dynamic type doesn't match. In Exercise 67 we make this completely safe with the comma-ok idiom (and Go 1.27 generic methods!).

## Your Task

Increment `person["age"]` by 1 using a type assertion and print the updated map.

<!-- starter:start -->
```go
// Exercise: Type assertions with any
// Values retrieved from map[string]any have static type any, so you cannot write:
//   person["age"] = person["age"] + 1   // compile error: mismatched types any and untyped int
// Use a type assertion to extract person["age"] as an int and increment it by 1.

package main

import "fmt"

type human map[string]any

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	// TODO: Assert person["age"] to int and store age + 1 back into person["age"].
	fmt.Printf("%+v\n", person)
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Type assertions with any
// You cannot perform arithmetic directly on an "any" value; assert it to its concrete type first.
//
// Why `person["age"] + 1` fails to compile:
//   invalid operation: person["age"] + 1 (mismatched types any and untyped int)

package main

import "fmt"

type human map[string]any

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	// Type assertion extracts the underlying int value.
	// Note: if the key were not an int, this unchecked assertion would panic (see Exercise 67).
	person["age"] = person["age"].(int) + 1

	fmt.Printf("%+v\n", person)
}
```
<!-- solution:end -->

</details>

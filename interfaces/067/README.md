# Exercise 67: Safe Type Assertions & Go 1.27 Generic Methods

## Safe Type Assertions (Comma-OK Idiom)

Use the two-value form of a type assertion so a type mismatch returns `ok == false` instead of panicking:

```go
age, ok := person["age"].(int)
if !ok {
    log.Fatal("could not assert age to int")
}
```

## Go 1.27 Headline Feature: Generic Methods

**Go 1.27** introduces **generic methods** — concrete types can now declare their own type parameters on methods! This lets us attach a clean, type-safe `Get[T any]` method directly onto our `human` map type:

```go
func (h human) Get[T any](key string) (T, bool) {
    val, ok := h[key].(T)
    return val, ok
}

if name, ok := person.Get[string]("name"); ok {
    fmt.Println(name)
}
```

> **Note:** Interface methods cannot declare type parameters in Go 1.27 — generic methods are supported on concrete receiver types.

## Your Task

1. Safely assert `person["age"]` to `int` using the comma-ok idiom and increment it by 1.
2. Add a Go 1.27 generic method `func (h human) Get[T any](key string) (T, bool)` and use it to read `person.Get[string]("name")`.

<!-- starter:start -->
```go
// Exercise: Safe type assertions & Go 1.27 generic methods
// Use the comma-ok form `age, ok := person["age"].(int)` to safely assert types without panicking.
// Bonus (Go 1.27): Implement a generic method `func (h human) Get[T any](key string) (T, bool)`
// so callers can retrieve typed values cleanly!

package main

import (
	"fmt"
	"log"
)

type human map[string]any

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	// TODO: Safely assert person["age"] to int using comma-ok, log.Fatal if !ok, then increment it.
	_ = log.Fatal
	fmt.Printf("%+v\n", person)
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Safe type assertions & Go 1.27 generic methods
// Use comma-ok type assertions to avoid runtime panics.
// Go 1.27 also introduces generic methods on concrete types, making typed lookups ergonomic!

package main

import (
	"fmt"
	"log"
)

type human map[string]any

// Get is a Go 1.27 generic method that safely retrieves and type-asserts a value from human.
func (h human) Get[T any](key string) (T, bool) {
	val, ok := h[key].(T)
	return val, ok
}

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	// Classic safe comma-ok type assertion:
	age, ok := person["age"].(int)
	if !ok {
		log.Fatal("could not assert age to int")
	}
	person["age"] = age + 1

	// Equivalent using Go 1.27's generic method:
	if name, ok := person.Get[string]("name"); ok {
		fmt.Printf("%s is now %d years old\n", name, person["age"])
	}

	fmt.Printf("%+v\n", person)
}
```
<!-- solution:end -->

</details>

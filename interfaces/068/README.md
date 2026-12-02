# Exercise 68: Type Switch

## Handling Multiple Dynamic Types

A **type switch** inspects the dynamic type of an `any` value cleanly without chaining multiple comma-ok assertions:

```go
switch v := i.(type) {
case int:
    fmt.Printf("Twice %d is %d\n", v, v*2)
case string:
    fmt.Printf("%q is %d bytes long\n", v, len(v))
default:
    fmt.Printf("Unknown type %T\n", v)
}
```

## Your Task

Implement `do(i any)` using a type switch to handle `int`, `string`, and a `default` case, then call it with `21`, `"hello"`, and `true`.

<!-- starter:start -->
```go
// Exercise: Type switches
// Implement do(i any) using a type switch `switch v := i.(type)` to handle:
// - int: print twice the value
// - string: print its byte length
// - default: print its type with %T

package main

import "fmt"

func do(i any) {
	// TODO: Implement a type switch on i.(type).
	fmt.Printf("TODO: %v\n", i)
}

func main() {
	do(21)
	do("hello")
	do(true)
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Type switches
// Inspect the dynamic type of an "any" value cleanly with a type switch.

package main

import "fmt"

func do(i any) {
	switch v := i.(type) {
	case int:
		fmt.Printf("Twice %d is %d\n", v, v*2)
	case string:
		fmt.Printf("%q is %d bytes long\n", v, len(v))
	default:
		fmt.Printf("I don't know about type %T!\n", v)
	}
}

func main() {
	do(21)
	do("hello")
	do(true)
}
```
<!-- solution:end -->

</details>

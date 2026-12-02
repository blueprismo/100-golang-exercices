# Exercise 62: Introduction to Interfaces

## What Is an Interface in Go?

An **interface** defines a contract of method signatures without tying it to a specific concrete type:

```go
type geometry interface {
    area() float64
}
```

Unlike Java or TypeScript, Go interfaces are satisfied **implicitly** — any type that implements `area() float64` automatically implements `geometry`.

## Your Task

1. Declare an interface named `geometry` with a single method signature `area() float64`.
2. Keep the `rect` struct ready for the next exercise where we will implement `area()`.

<!-- starter:start -->
```go
// Exercise: Interfaces - Introduction
// Declare an interface named "geometry" with a single method signature: area() float64.
// Also define a "rect" struct with width and height float64 fields.

package main

import "fmt"

// TODO: Declare the geometry interface with area() float64.

type rect struct {
	width, height float64
}

func main() {
	r := rect{width: 3, height: 4}
	fmt.Printf("Defined rect: %+v\n", r)
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Interfaces - Introduction
// An interface defines a set of method signatures that concrete types can satisfy implicitly.

package main

import "fmt"

type geometry interface {
	area() float64
}

type rect struct {
	width, height float64
}

func main() {
	var g geometry
	r := rect{width: 3, height: 4}
	fmt.Printf("Interface zero value: %v, rect: %+v\n", g, r)
}
```
<!-- solution:end -->

</details>

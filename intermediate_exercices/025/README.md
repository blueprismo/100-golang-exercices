# Exercise 25: Pointers II & `new(expr)`

## Working with Pointer Variables

A pointer holds the memory address of a value:

- `&x` takes the address of `x` (yielding `*int32`).
- `*pointerX` dereferences the pointer to read or write the underlying value.
- Use `fmt.Printf` with `%d` for integers and `%p` for pointer addresses.

### Go 1.26+ `new(expr)`

Since Go 1.26, the built-in `new` function accepts an expression to allocate and initialize a pointer in a single step — especially handy for optional pointer fields in structs and JSON:

```go
p := new(int32(42)) // *int32 pointing to 42
```

## Your Task

1. Declare `var x int32 = 5` and store its address in `pointerX`.
2. Print `x`, `&x`, `pointerX`, and `*pointerX` using `fmt.Printf`.
3. Try allocating an initialized pointer with `new(int32(42))`.

<!-- starter:start -->
```go
// Exercise: Pointers II
// Declare a pointer variable of type *int32, store the address of x in it,
// and print the value of x, its memory address, and the dereferenced pointer value.
// Tip (Go 1.26+): You can also create an initialized pointer directly with new(int32(5)).

package main

import "fmt"

func main() {
	var x int32 = 5
	// TODO: Declare pointerX *int32 pointing to x, then print x, &x, pointerX, and *pointerX.
	_ = x
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Pointers II
// Declare a pointer variable of type *int32, store the address of x in it,
// and print the value, address, and dereferenced value.

package main

import "fmt"

func main() {
	var x int32 = 5
	pointerX := &x

	fmt.Printf("Value of x: %d\n", x)
	fmt.Printf("Memory address of x: %p\n", &x)
	fmt.Printf("Pointer value (address): %p\n", pointerX)
	fmt.Printf("Dereferenced pointer (*pointerX): %d\n", *pointerX)

	// Go 1.26+ also lets you allocate and initialize a pointer in one expression:
	p := new(int32(42))
	fmt.Printf("new(int32(42)) -> address=%p, value=%d\n", p, *p)
}
```
<!-- solution:end -->

</details>

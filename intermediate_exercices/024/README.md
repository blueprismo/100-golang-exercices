# Exercise: Pointers

A pointer is a variable that stores the memory address of another variable or object.
It's like a street address, pointing to the location where data is stored in the computer's memory. Pointers are useful for indirect memory access and memory manipulation.

The type `*T` is a pointer to a `T` value. Its zero value is `nil`.

The `&` operator generates a pointer to its operand, in other words: To access the memory address of a variable you can prepend that variable with the `&` sign. See the following snippet as an example:

```go
// declare a pointer "p" of type int
var p *int
// declare i (type int) and assign the value 42
i := 42

// assign the address of i to the pointer named "p"
p = &i

// The * operator denotes the pointer's underlying value.
fmt.Println(*p) // read i through the pointer p, prints: 42
*p = 21         // set i through the pointer p

fmt.Println(i) // prints: 21
// This is known as "dereferencing" or "indirecting".
```

Exercise: Print the memory address of a variable

<!-- starter:start -->
```go
// Exercise: Pointers
// Print the memory address of variable x using the address-of operator (&).

package main

import "fmt"

func main() {
	x := 5
	// TODO: Print the memory address of x.
	_ = x
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Pointers
// Print the memory address of a variable.

package main

import "fmt"

func main() {
	x := 5
	fmt.Printf("Address of x: %p\n", &x)
}
```
<!-- solution:end -->

</details>

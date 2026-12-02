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

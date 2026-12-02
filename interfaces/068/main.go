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

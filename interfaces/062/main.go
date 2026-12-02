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

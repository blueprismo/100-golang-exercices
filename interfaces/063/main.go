// Exercise: Interfaces - Implicit implementation
// Go does not have an "implements" keyword — a type satisfies an interface simply
// by implementing its methods.
// Implement area() float64 on rect and print its area via the geometry interface.

package main

import "fmt"

type geometry interface {
	area() float64
}

type rect struct {
	width, height float64
}

// TODO: Implement func (r rect) area() float64 returning r.width * r.height.

func main() {
	r := rect{width: 3, height: 4}
	// TODO: Call r.area() (or pass r to a function accepting geometry) and print the result.
	fmt.Printf("rect: %+v\n", r)
}

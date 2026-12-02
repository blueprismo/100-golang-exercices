// Exercise: Interfaces - Extending an interface
// Add perim() float64 to the geometry interface and implement it on rect.

package main

import "fmt"

type geometry interface {
	area() float64
	// TODO: Add perim() float64.
}

type rect struct {
	width, height float64
}

func (r rect) area() float64 {
	return r.width * r.height
}

// TODO: Implement func (r rect) perim() float64 returning 2*r.width + 2*r.height.

func main() {
	r := rect{width: 3, height: 4}
	fmt.Println("Area:", r.area())
	// TODO: Print r.perim().
}

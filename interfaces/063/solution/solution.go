// Exercise: Interfaces - Implicit implementation
// Because rect defines area() float64, it automatically satisfies the geometry interface.

package main

import "fmt"

type geometry interface {
	area() float64
}

type rect struct {
	width, height float64
}

func (r rect) area() float64 {
	return r.width * r.height
}

func printArea(g geometry) {
	fmt.Println("Area:", g.area())
}

func main() {
	r := rect{width: 3, height: 4}
	printArea(r)
}

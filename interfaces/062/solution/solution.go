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

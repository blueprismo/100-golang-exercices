# Exercise 64: Extending Interfaces

## Adding Methods to Interfaces

Interfaces can have multiple method signatures. When you add a method to an interface, all implementing types must provide that method to remain compatible.

## Interface Evolution

```go
// Version 1: Simple interface
type Shape interface {
    Area() float64
}

// Version 2: Extended interface  
type Shape interface {
    Area() float64
    Perimeter() float64  // New method added
}
```

## Multiple Method Implementation

Types must implement ALL methods in an interface:

```go
type Rectangle struct {
    width, height float64
}

// Must implement both methods
func (r Rectangle) Area() float64 { /* ... */ }
func (r Rectangle) Perimeter() float64 { /* ... */ }
```

## Rectangle Perimeter Formula

For a rectangle:
- **Perimeter = 2 × width + 2 × height**
- **Or: 2 × (width + height)**

## Your Task

1. **Add `perim()` method** to the geometry interface
2. **Implement `perim()` for rect type** using the perimeter formula
3. **Test both methods** - area and perimeter

## Key Concept

When you extend an interface, existing implementing types must be updated to include the new methods, or they'll no longer satisfy the interface.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Interfaces - Extending an interface
// Implement both area() and perim() on rect to satisfy geometry.

package main

import "fmt"

type geometry interface {
	area() float64
	perim() float64
}

type rect struct {
	width, height float64
}

func (r rect) area() float64 {
	return r.width * r.height
}

func (r rect) perim() float64 {
	return 2*r.width + 2*r.height
}

func measure(g geometry) {
	fmt.Println("Area:", g.area())
	fmt.Println("Perimeter:", g.perim())
}

func main() {
	r := rect{width: 3, height: 4}
	measure(r)
}
```
<!-- solution:end -->

</details>

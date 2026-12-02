// Exercise: Slices II
// From the slice below, create a new slice containing only the middle 3 elements (1, 2, 3).

package main

import "fmt"

func main() {
	numbers := []int32{0, 1, 2, 3, 4}
	middle := numbers[1:4]
	fmt.Printf("middle: %v, type: %T\n", middle, middle)
}

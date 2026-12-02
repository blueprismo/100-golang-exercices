// Exercise: Slices
// Create a sub-slice containing the first 5 numbers from myset.

package main

import "fmt"

func main() {
	myset := []int32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	firstFive := myset[:5]
	fmt.Println("Slice:", firstFive)
}

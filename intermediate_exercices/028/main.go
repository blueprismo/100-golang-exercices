// Exercise: Functions
// Implement sum(x, y) to add two integers, and secondSum(x, y, z) to call sum(x, y) and add z.
// In main, call only secondSum and print the result.

package main

import "fmt"

func sum(x, y int) int {
	// TODO: Return x + y.
	_, _ = x, y
	return 0
}

func secondSum(x, y, z int) int {
	// TODO: Call sum(x, y) and add z.
	_, _, _ = x, y, z
	return 0
}

func main() {
	result := secondSum(2, 3, 5)
	fmt.Println(result)
}

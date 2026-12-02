// Exercise: Functions
// Implement sum(x, y) and call it from secondSum(x, y, z).

package main

import "fmt"

func sum(x, y int) int {
	return x + y
}

func secondSum(x, y, z int) int {
	return sum(x, y) + z
}

func main() {
	result := secondSum(2, 3, 5)
	fmt.Println(result)
}

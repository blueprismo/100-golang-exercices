// Exercise: Functions with multiple return values
// Implement operation(x, y int) (int, int) returning (x + y, x - y).

package main

import "fmt"

func operation(x, y int) (int, int) {
	// TODO: Return sum and difference of x and y.
	_, _ = x, y
	return 0, 0
}

func main() {
	sum, diff := operation(10, 5)
	fmt.Println(sum, diff)
}

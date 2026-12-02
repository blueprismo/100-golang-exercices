// Exercise: Functions with multiple return values
// Return both the sum and difference of two integers.

package main

import "fmt"

func operation(x, y int) (int, int) {
	return x + y, x - y
}

func main() {
	sum, diff := operation(10, 5)
	fmt.Println(sum, diff)
}

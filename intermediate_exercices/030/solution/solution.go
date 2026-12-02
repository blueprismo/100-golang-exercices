// Exercise: Variadic functions
// Sum any number of integer arguments using a variadic parameter.

package main

import "fmt"

func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

func main() {
	fmt.Println(sum(2, 3, 4, 5, 6, 7))
}

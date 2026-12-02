// Exercise: Arrays
// Create an array of 10 int8 values and fill it with the numbers 0 through 9.

package main

import "fmt"

func main() {
	var arr [10]int8

	for i := range len(arr) {
		arr[i] = int8(i)
		fmt.Println(arr[i])
	}
}

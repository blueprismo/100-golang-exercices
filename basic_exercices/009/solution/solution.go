// Exercise: For loops
// Iterate through the array, add 2 to each element, and print the updated values.

package main

import "fmt"

func main() {
	arr := [10]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	for i := range len(arr) {
		arr[i] += 2
		fmt.Println(arr[i])
	}
}

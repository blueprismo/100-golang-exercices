// Exercise: Arrays II
// Create an array of 5 strings and initialize its first 2 elements with names.

package main

import "fmt"

func main() {
	arr := [5]string{"Thomas", "Phillip"}

	for i, name := range arr {
		fmt.Printf("[%d] %q\n", i, name)
	}
}

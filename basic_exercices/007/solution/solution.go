// Exercise: Accessing bytes in a string by index

package main

import "fmt"

func main() {
	helloWorld := "Hello World!"
	// Prints the ASCII byte value (72 for 'H').
	fmt.Println(helloWorld[0])
	// Prints the character representation ('H').
	fmt.Printf("%c\n", helloWorld[0])
}

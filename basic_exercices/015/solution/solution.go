// Exercise: Recap (User input, functions, and conditionals)
// Read a number from the console and check whether it is even or odd.

package main

import "fmt"

func main() {
	var number int
	fmt.Print("Enter a number: ")
	if _, err := fmt.Scanln(&number); err != nil {
		fmt.Println("Invalid number:", err)
		return
	}

	if isEven(number) {
		fmt.Println("It is even")
	} else {
		fmt.Println("It is odd")
	}
}

func isEven(number int) bool {
	return number%2 == 0
}

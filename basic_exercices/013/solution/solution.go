// Exercise: Conditionals
// Read a number from standard input and check if it is between 20 and 30 (inclusive):
// - Below 20: print "Too cold!"
// - Between 20 and 30 (inclusive): print "Perfect!"
// - Above 30: print "So hot!"

package main

import "fmt"

func main() {
	fmt.Print("Give me a number: ")
	var number int
	if _, err := fmt.Scanln(&number); err != nil {
		fmt.Println("Invalid number:", err)
		return
	}

	if number < 20 {
		fmt.Println("Too cold!")
	} else if number >= 20 && number <= 30 {
		fmt.Println("Perfect!")
	} else {
		fmt.Println("So hot!")
	}
}

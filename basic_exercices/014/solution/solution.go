// Exercise: User input
// Using the fmt package, ask the user for their name and surname,
// store them in two variables called "name" and "surname", and print them out.
// Tip: https://pkg.go.dev/fmt#hdr-Scanning

package main

import "fmt"

func main() {
	var name, surname string

	fmt.Print("Please enter your name: ")
	fmt.Scanln(&name)

	fmt.Print("Please enter your surname: ")
	fmt.Scanln(&surname)

	fmt.Printf("Your name is: %s %s\n", name, surname)
}

// Exercise: Format verbs
// Print the variables below using fmt.Printf with the appropriate format verbs.
// Example: fmt.Printf("Hello, my name is %s\n", name)
// Reference: https://pkg.go.dev/fmt#hdr-Printing

package main

import "fmt"

func main() {
	name := "Anna"
	age := int64(20)
	legal := true
	weight := float32(70.12)

	// TODO: Print name (%s), age (%d), legal (%t), and weight (%.2f) with fmt.Printf.
	_, _, _, _ = name, age, legal, weight
	fmt.Println("TODO")
}

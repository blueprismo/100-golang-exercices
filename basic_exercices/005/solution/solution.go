// Exercise: Format verbs
// Reference: https://pkg.go.dev/fmt#hdr-Printing

package main

import "fmt"

func main() {
	name := "Anna"
	age := int64(20)
	legal := true
	weight := float32(70.12)

	fmt.Printf(
		"My name is %s, I am %d years old, it is %t that I can drive a car, and my pet weighs %.2f kilograms.\n",
		name, age, legal, weight,
	)
}

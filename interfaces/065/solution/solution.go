// Exercise: Empty interfaces (any)
// "any" is a predeclared alias for interface{} that can hold a value of any type.

package main

import "fmt"

type human map[string]any

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	fmt.Printf("%+v\n", person)
}

// Exercise: Type assertions with any
// You cannot perform arithmetic directly on an "any" value; assert it to its concrete type first.
//
// Why `person["age"] + 1` fails to compile:
//   invalid operation: person["age"] + 1 (mismatched types any and untyped int)

package main

import "fmt"

type human map[string]any

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	// Type assertion extracts the underlying int value.
	// Note: if the key were not an int, this unchecked assertion would panic (see Exercise 67).
	person["age"] = person["age"].(int) + 1

	fmt.Printf("%+v\n", person)
}

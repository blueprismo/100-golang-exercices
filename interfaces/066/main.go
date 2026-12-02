// Exercise: Type assertions with any
// Values retrieved from map[string]any have static type any, so you cannot write:
//   person["age"] = person["age"] + 1   // compile error: mismatched types any and untyped int
// Use a type assertion to extract person["age"] as an int and increment it by 1.

package main

import "fmt"

type human map[string]any

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	// TODO: Assert person["age"] to int and store age + 1 back into person["age"].
	fmt.Printf("%+v\n", person)
}

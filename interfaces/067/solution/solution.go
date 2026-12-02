// Exercise: Safe type assertions & Go 1.27 generic methods
// Use comma-ok type assertions to avoid runtime panics.
// Go 1.27 also introduces generic methods on concrete types, making typed lookups ergonomic!

package main

import (
	"fmt"
	"log"
)

type human map[string]any

// Get is a Go 1.27 generic method that safely retrieves and type-asserts a value from human.
func (h human) Get[T any](key string) (T, bool) {
	val, ok := h[key].(T)
	return val, ok
}

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	// Classic safe comma-ok type assertion:
	age, ok := person["age"].(int)
	if !ok {
		log.Fatal("could not assert age to int")
	}
	person["age"] = age + 1

	// Equivalent using Go 1.27's generic method:
	if name, ok := person.Get[string]("name"); ok {
		fmt.Printf("%s is now %d years old\n", name, person["age"])
	}

	fmt.Printf("%+v\n", person)
}

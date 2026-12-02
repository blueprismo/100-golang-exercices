// Exercise: Safe type assertions & Go 1.27 generic methods
// Use the comma-ok form `age, ok := person["age"].(int)` to safely assert types without panicking.
// Bonus (Go 1.27): Implement a generic method `func (h human) Get[T any](key string) (T, bool)`
// so callers can retrieve typed values cleanly!

package main

import (
	"fmt"
	"log"
)

type human map[string]any

func main() {
	person := human{
		"name":   "Alice",
		"age":    21,
		"height": 167.64,
	}

	// TODO: Safely assert person["age"] to int using comma-ok, log.Fatal if !ok, then increment it.
	_ = log.Fatal
	fmt.Printf("%+v\n", person)
}

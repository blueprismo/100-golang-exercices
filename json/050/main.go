// Exercise: JSON arrays and slices
// Decode a JSON array of humans into a []Human slice and print each entry.

package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Human struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func main() {
	humansJSON := `[
		{"name": "Rick", "description": "has a grandson called Morty"},
		{"name": "Buttercup", "description": "is one of the Powerpuff Girls"}
	]`

	// TODO: Unmarshal humansJSON into a []Human slice and iterate over it with range.
	_, _, _ = humansJSON, json.Unmarshal, log.Fatal
	fmt.Println("TODO")
}

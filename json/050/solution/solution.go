// Exercise: JSON arrays and slices
// Decode a JSON array into a Go slice of structs.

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

	var humans []Human
	if err := json.Unmarshal([]byte(humansJSON), &humans); err != nil {
		log.Fatal(err)
	}

	for _, h := range humans {
		fmt.Printf("%s: %s\n", h.Name, h.Description)
	}
}

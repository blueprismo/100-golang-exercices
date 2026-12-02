// Exercise: JSON unmarshaling basics
// Decode a JSON object into a Go struct using encoding/json.
// Note (Go 1.27): encoding/json is now powered by the faster v2 engine under the hood.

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
	humanJSON := `{"name": "Rick", "description": "has a grandson called Morty"}`

	var human Human
	if err := json.Unmarshal([]byte(humanJSON), &human); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s is old and %s\n", human.Name, human.Description)
}

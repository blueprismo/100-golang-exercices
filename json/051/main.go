// Exercise: Nested JSON objects
// Create a Dimensions struct (Height, Weight strings) and nest it inside Human.
// Unmarshal humanJSON and print only the nested Dimensions values.

package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// TODO: Define Dimensions struct and add it as a field on Human.

type Human struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func main() {
	humanJSON := `{
		"name": "Rick",
		"description": "has a grandson called Morty",
		"dimensions": {
			"height": "1.80m",
			"weight": "50kg"
		}
	}`

	var human Human
	// TODO: Unmarshal humanJSON into &human and print its Dimensions.
	_, _, _ = humanJSON, &human, json.Unmarshal
	_ = log.Fatal
	fmt.Println("TODO")
}

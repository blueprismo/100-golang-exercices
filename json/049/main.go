// Exercise: JSON unmarshaling basics
// Create a Human struct with exported Name and Description string fields,
// unmarshal humanJSON into a Human variable (checking the error), and print the result.

package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Human struct {
	// TODO: Add exported Name and Description string fields.
}

func main() {
	humanJSON := `{"name": "Rick", "description": "has a grandson called Morty"}`

	var human Human
	// TODO: Unmarshal humanJSON into &human using json.Unmarshal and handle any error.
	_, _, _ = humanJSON, &human, json.Unmarshal
	_ = log.Fatal
	fmt.Printf("%+v\n", human)
}

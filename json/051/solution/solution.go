// Exercise: Nested JSON objects
// Unmarshal nested JSON objects into nested Go structs.

package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Dimensions struct {
	Height string `json:"height"`
	Weight string `json:"weight"`
}

type Human struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Dimensions  Dimensions `json:"dimensions"`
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
	if err := json.Unmarshal([]byte(humanJSON), &human); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Rick's height is %s and his weight is %s\n", human.Dimensions.Height, human.Dimensions.Weight)
}

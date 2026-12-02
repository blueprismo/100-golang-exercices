// Exercise: JSON struct tags & encoding/json/v2 (Go 1.27)
// Add struct tags to map custom JSON field names ("family name", "what does he say")
// to clean Go struct fields, and decode using Go 1.27's encoding/json/v2 package.

package main

import (
	"encoding/json/v2"
	"fmt"
	"log"
)

type Dimensions struct {
	Height string `json:"height"`
	Weight string `json:"weight"`
}

type Human struct {
	Name        string     // TODO: Add json tag for "family name"
	Description string     // TODO: Add json tag for "what does he say"
	Nickname    string     `json:"nickname,omitzero"`
	Dimensions  Dimensions `json:"dimensions"`
}

func main() {
	humanJSON := `{
		"family name": "Rick",
		"what does he say": "has a grandson called Morty",
		"dimensions": {
			"height": "1.80m",
			"weight": "50kg"
		}
	}`

	var human Human
	if err := json.Unmarshal([]byte(humanJSON), &human); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s is old and %s\n", human.Name, human.Description)
}

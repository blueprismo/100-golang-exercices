// Exercise: JSON struct tags & encoding/json/v2 (Go 1.27)
// Map custom JSON keys with struct tags and use Go 1.27's encoding/json/v2 (plus omitzero).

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
	Name        string     `json:"family name"`
	Description string     `json:"what does he say"`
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

	// Re-marshaling omits Nickname because it is zero and tagged with omitzero.
	out, err := json.Marshal(&human)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Marshaled JSON:", string(out))
}

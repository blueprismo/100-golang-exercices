// Exercise: Unstructured JSON with map[string]any
// When the JSON schema is unknown beforehand, unmarshal into map[string]any.
// Decode birdJSON into result, safely type-assert the "birds" map, and print its entries.

package main

import (
	"encoding/json/v2"
	"fmt"
	"log"
)

func main() {
	birdJSON := `{
		"birds": {
			"pigeon": "likes to perch on rocks",
			"eagle": "bird of prey"
		},
		"animals": "none"
	}`

	// TODO: Unmarshal birdJSON into map[string]any, assert result["birds"].(map[string]any), and print each bird.
	_, _, _ = birdJSON, json.Unmarshal, log.Fatal
	fmt.Println("TODO")
}

// Exercise: Unstructured JSON with map[string]any
// Unmarshal dynamic JSON into map[string]any and safely type-assert nested values.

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

	var result map[string]any
	if err := json.Unmarshal([]byte(birdJSON), &result); err != nil {
		log.Fatal(err)
	}

	birds, ok := result["birds"].(map[string]any)
	if !ok {
		log.Fatal("expected birds to be a JSON object")
	}

	for key, value := range birds {
		desc, ok := value.(string)
		if !ok {
			continue
		}
		fmt.Printf("%s: %s\n", key, desc)
	}
}

# Exercise 53: Unstructured JSON with `map[string]any`

## Handling Unknown JSON Schemas

When a JSON payload's keys are dynamic or unknown ahead of time, unmarshal into `map[string]any` (where `any` is Go's predeclared alias for `interface{}`):

| JSON Type | Go Type inside `any` |
| --- | --- |
| `string` | `string` |
| `number` | `float64` |
| `boolean` | `bool` |
| `array` | `[]any` |
| `object` | `map[string]any` |
| `null` | `nil` |

Always use safe **comma-ok** type assertions (`birds, ok := result["birds"].(map[string]any)`) so unexpected JSON shapes never panic at runtime.

## Your Task

1. Unmarshal `birdJSON` into `var result map[string]any` using `encoding/json/v2`.
2. Safely type-assert `result["birds"]` to `map[string]any`.
3. Loop over the birds map, safely assert each description to `string`, and print it.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>

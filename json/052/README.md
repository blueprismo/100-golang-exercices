# Exercise 52: JSON Struct Tags & `encoding/json/v2`

## Mapping Custom Keys & Go 1.27's `encoding/json/v2`

Struct tags map external JSON keys to idiomatic Go field names:

```go
type Human struct {
    Name        string `json:"family name"`
    Description string `json:"what does he say"`
    Nickname    string `json:"nickname,omitzero"`
}
```

### What's New in Go 1.24–1.27

- **`omitzero` (Go 1.24+):** Omits any field whose value is its Go zero value (works cleanly for structs like `time.Time`, unlike `omitempty`).
- **`encoding/json/v2` (Go 1.27):** A major revision of Go's JSON library now in the standard library alongside `encoding/json/jsontext`. It offers faster unmarshaling, variadic `Options`, stricter UTF-8 and duplicate-key validation, and case-sensitive field matching by default.

## Your Task

1. Add JSON struct tags to `Human` to map `"family name"` and `"what does he say"`.
2. Unmarshal the JSON using `encoding/json/v2` (`json.Unmarshal`) and check the error.
3. Re-marshal `&human` and observe that the zero-valued `Nickname` field is omitted thanks to `omitzero`.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>

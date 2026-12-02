# Exercise 69: JSON Marshaling (Encoding)

## What is JSON Marshaling?

**Marshaling** is the process of converting Go data structures into JSON format. It's the opposite of unmarshaling - instead of JSON → Go, it's Go → JSON.

## json.Marshal() Function

```go
data, err := json.Marshal(goStruct)
if err != nil {
    // Handle error
}
jsonString := string(data) // Convert []byte to string
```

## Marshaling Examples

**Simple struct:**
```go
type Person struct {
    Name string `json:"name"`
    Age  int    `json:"age"`
}

person := Person{Name: "Alice", Age: 30}
jsonData, _ := json.Marshal(person)
// Result: {"name":"Alice","age":30}
```

**Array of structs:**
```go
people := []Person{
    {Name: "Alice", Age: 30},
    {Name: "Bob", Age: 25},
}
jsonData, _ := json.Marshal(people)
// Result: [{"name":"Alice","age":30},{"name":"Bob","age":25}]
```

## Key Points

- `json.Marshal()` returns `[]byte`, not string
- Use `string(data)` to convert to readable format
- Struct fields must be exported (capitalized) to be marshaled
- Use struct tags to control JSON field names

## Your Task

1. Create a `user` struct with Username and Password fields
2. Create an array of 3 users
3. Marshal the array to JSON using `json.Marshal()`
4. Print the resulting JSON string

This demonstrates how to convert Go data to JSON format for APIs, file storage, or data transmission.

<!-- starter:start -->
```go
// Exercise: JSON marshaling (encoding)
// Create a User struct with Username and Password string fields,
// build a slice of 3 users, and marshal them to JSON using json.Marshal.

package main

import (
	"encoding/json/v2"
	"fmt"
	"log"
)

type User struct {
	// TODO: Add Username and Password fields with json struct tags.
}

func main() {
	// TODO: Create a []User slice with 3 users, marshal it with json.Marshal, and print the JSON string.
	_, _ = json.Marshal, log.Fatal
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: JSON marshaling (encoding)
// Encode a Go slice of structs into JSON using Go 1.27's encoding/json/v2 package.

package main

import (
	"encoding/json/v2"
	"fmt"
	"log"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func main() {
	users := []User{
		{Username: "John", Password: "123456"},
		{Username: "Anna", Password: "42"},
		{Username: "Mike", Password: "33"},
	}

	out, err := json.Marshal(users)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(out))
}
```
<!-- solution:end -->

</details>

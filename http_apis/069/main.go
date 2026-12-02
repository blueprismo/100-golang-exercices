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

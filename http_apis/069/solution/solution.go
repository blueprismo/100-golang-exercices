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

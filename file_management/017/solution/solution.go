// Exercise: Read a file
// Run from file_management/017 (or pass a path) so "read.txt" can be found.

package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	data, err := os.ReadFile("read.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))
}

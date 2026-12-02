// Exercise: Rename a file from name1.txt to name2.txt
// Tip: use os.Rename from the "os" package.

package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	src := "name1.txt"
	dest := "name2.txt"
	// TODO: Rename src to dest using os.Rename and handle any error.
	_, _ = src, dest
	_ = log.Fatal
	_ = os.Rename
	fmt.Println("TODO")
}

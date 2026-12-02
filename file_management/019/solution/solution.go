// Exercise: Rename a file from name1.txt to name2.txt
// Tip: use os.Rename from the "os" package.

package main

import (
	"log"
	"os"
)

func main() {
	src := "name1.txt"
	dest := "name2.txt"

	if err := os.Rename(src, dest); err != nil {
		log.Fatal(err)
	}
}

// Exercise: Write a list of 5 countries to a file
// Tip: use os.WriteFile for simple writes, or os.Create for streaming writes.

package main

import (
	"log"
	"os"
)

func main() {
	content := "Germany\nFrance\nUSA\nSpain\nUK\n"

	if err := os.WriteFile("countries.txt", []byte(content), 0o644); err != nil {
		log.Fatal(err)
	}
}

// Exercise: Check if a file exists
// Tip: use os.Stat and errors.Is(err, os.ErrNotExist).

package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	filename := "file-exists.go"

	_, err := os.Stat(filename)
	switch {
	case err == nil:
		fmt.Printf("File %q exists\n", filename)
	case errors.Is(err, os.ErrNotExist):
		fmt.Printf("File %q does not exist\n", filename)
	default:
		fmt.Printf("Could not check file %q: %v\n", filename, err)
	}
}

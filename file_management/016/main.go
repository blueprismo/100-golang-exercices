// Exercise: Check if a file exists
// Tip: use os.Stat and errors.Is(err, os.ErrNotExist).

package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	filename := "main.go"
	// TODO: Use os.Stat(filename) and errors.Is(err, os.ErrNotExist) to check if the file exists.
	_, _ = filename, errors.Is
	_ = os.ErrNotExist
	fmt.Println("TODO")
}

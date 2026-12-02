// Exercise: Table-Driven Tests
// Write table-driven subtests in main_test.go for the UTF-8-safe Reverse function below.

package main

import (
	"fmt"
	"slices"
)

func Reverse(s string) string {
	runes := []rune(s)
	slices.Reverse(runes)
	return string(runes)
}

func main() {
	input := "The quick brown fox jumped over the lazy dog"
	rev := Reverse(input)
	doubleRev := Reverse(rev)
	fmt.Printf("original:       %q\n", input)
	fmt.Printf("reversed:       %q\n", rev)
	fmt.Printf("reversed again: %q\n", doubleRev)
}

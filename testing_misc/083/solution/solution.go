// Exercise: Introduction to Testing
// Run `go test -v` in this directory to execute the unit test.

package main

import "fmt"

func HelloTest() string {
	return "Hello, Test"
}

func main() {
	fmt.Println(HelloTest())
}

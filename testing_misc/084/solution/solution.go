// Exercise: Understanding Test Failures
// After observing a failing test output, fixing the implementation makes `go test` pass.

package main

import "fmt"

func HelloTest() string {
	return "Hello, Test"
}

func main() {
	fmt.Println(HelloTest())
}

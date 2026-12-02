// Exercise: Type switches
// Inspect the dynamic type of an "any" value cleanly with a type switch.

package main

import "fmt"

func do(i any) {
	switch v := i.(type) {
	case int:
		fmt.Printf("Twice %d is %d\n", v, v*2)
	case string:
		fmt.Printf("%q is %d bytes long\n", v, len(v))
	default:
		fmt.Printf("I don't know about type %T!\n", v)
	}
}

func main() {
	do(21)
	do("hello")
	do(true)
}

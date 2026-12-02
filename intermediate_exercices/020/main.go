// Exercise: Structs
// Create a Hotel struct with:
// - numRooms int32
// - streetName string
// - hasPool bool
// Then initialize a Hotel value and print its fields.

package main

import "fmt"

type Hotel struct {
	// TODO: Add numRooms, streetName, and hasPool fields.
}

func main() {
	var myHotel Hotel
	// TODO: Populate myHotel fields and print them.
	fmt.Printf("%+v\n", myHotel)
}

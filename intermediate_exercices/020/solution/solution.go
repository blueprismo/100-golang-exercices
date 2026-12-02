// Exercise: Structs
// Create a Hotel struct with numRooms, streetName, and hasPool, then populate and print it.

package main

import "fmt"

type Hotel struct {
	numRooms   int32
	streetName string
	hasPool    bool
}

func main() {
	myHotel := Hotel{
		numRooms:   30,
		streetName: "Thaerstrasse",
		hasPool:    true,
	}

	fmt.Printf(
		"My hotel on %s has %d rooms and hasPool=%t\n",
		myHotel.streetName, myHotel.numRooms, myHotel.hasPool,
	)
}

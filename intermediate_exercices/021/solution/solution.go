// Exercise: Maps
// Create a map from int to string where 1 -> "A", 2 -> "B", 3 -> "C".

package main

import "fmt"

func main() {
	letters := map[int]string{
		1: "A",
		2: "B",
		3: "C",
	}

	fmt.Println(letters[2])
}

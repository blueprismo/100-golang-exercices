# Exercise: SLICES

Slices are arrays that are dynamically-sized, meaning they have no fixed size!
Like arrays, they store multiple values of the same type in a single variable.

```go
// ARRAY
// Example of an array containing 5 integer numbers.
var array = [5]int32{0,1,2,3,4}
array = append(array, 3) // Compile-time ERROR: first argument to append must be a slice

// SLICE
// Example of a slice containing 5 integer numbers
var slice = []int32{0,1,2,3,4}
slice = append(slice, 3) // ✅ OK
```

In the snippet above we can see that the difference in the declaration between array and slice is the absence of the size.

Exercise: Create a slice of 5 integers from an already existing slice called 'myset'
(This is called reslicing)

<!-- starter:start -->
```go
// Exercise: Slices
// Create a sub-slice containing the first 5 numbers from myset and print it.

package main

import "fmt"

func main() {
	myset := []int32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	// TODO: Slice the first 5 elements of myset and print the result.
	_ = myset
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Slices
// Create a sub-slice containing the first 5 numbers from myset.

package main

import "fmt"

func main() {
	myset := []int32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	firstFive := myset[:5]
	fmt.Println("Slice:", firstFive)
}
```
<!-- solution:end -->

</details>

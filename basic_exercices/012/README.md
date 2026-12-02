# Exercise: Range

Ranges are an idiomatic way for iterating over data structures, it is widely used to iterate over arrays, maps or slices.

The syntax for range is:

```go
for index, value := range <data_structure> {
  // index and value are populated automatically for each element of the data structure.
}
```

- Use range to print the values and index of the array

<!-- starter:start -->
```go
// Exercise: Range
// Range is used to iterate over collections (arrays, slices, maps, strings, channels, and integers/iterators).
// Use range to print both the index and value of each element in the array.

package main

import "fmt"

func main() {
	arr := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	// TODO: Iterate over arr with range and print both index and value.
	_ = arr
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Range
// Use range to print both the index and value of each element in the array.

package main

import "fmt"

func main() {
	arr := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	for index, value := range arr {
		fmt.Printf("%d) %d\n", index, value)
	}
}
```
<!-- solution:end -->

</details>

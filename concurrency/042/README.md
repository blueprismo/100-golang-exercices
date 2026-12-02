# Exercise 42: Range Over Buffered Channels

## Using Range with Channels

The `range` keyword works with channels just like with slices and maps. It's a clean way to receive all values from a channel until it's closed.

## Range Syntax with Channels

```go
for value := range channel {
    fmt.Println(value)
}
```

## Important: Channels Must Be Closed

For `range` to work properly with channels, the channel **must be closed**. Otherwise, the range loop will block forever waiting for more values.

```go
ch := make(chan int, 3)
ch <- 1
ch <- 2
ch <- 3
close(ch)  // Essential for range to work!

for value := range ch {
    fmt.Println(value)  // Prints 1, 2, 3, then exits
}
```

## What Range Does

1. **Receives values**: Gets each value from the channel
2. **Blocks when empty**: Waits for new values if channel is open
3. **Exits when closed**: Loop ends when channel is closed AND empty
4. **No index**: Unlike slices, only gives you the value, not an index

## Buffered Channels and Range

With buffered channels, you can:
1. Fill the buffer with multiple values
2. Close the channel
3. Range over all buffered values

This is perfect for producer-consumer patterns where you generate all data first, then process it.

## Your Task

Use the `range` keyword to iterate over a buffered channel containing integers. Remember that the channel must be closed before you can range over it.

<!-- starter:start -->
```go
// Exercise: Range over a buffered channel
// Create a buffered int channel of capacity 5, send 5 numbers, close the channel,
// and iterate over all values with range.
// Remember: ranging over a channel blocks until the channel is closed!

package main

import "fmt"

func main() {
	c := make(chan int, 5)
	// TODO: Send 5 integers into c, close(c), and print each element with for element := range c.
	_ = c
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Range over a buffered channel
// Buffered channels must be closed so that a range loop terminates instead of deadlocking.

package main

import "fmt"

func main() {
	c := make(chan int, 5)

	c <- 3
	c <- 6
	c <- 8
	c <- 22
	c <- 1
	close(c)

	for element := range c {
		fmt.Println(element)
	}
}
```
<!-- solution:end -->

</details>

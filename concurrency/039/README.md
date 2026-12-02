# Exercise 39: Select Statement with Multiple Channels

## The Select Statement

The `select` statement is like a `switch` statement for channels. It allows a goroutine to wait on multiple channel operations simultaneously and execute whichever case becomes ready first.

## How Select Works

1. **Evaluation**: All channel expressions are evaluated
2. **Selection**: If multiple cases are ready, one is chosen **randomly**
3. **Blocking**: If no cases are ready, select blocks until one becomes ready
4. **Execution**: The chosen case executes, then select completes

## Basic Select Syntax

```go
select {
case msg1 := <-channel1:
    fmt.Println("Received from channel1:", msg1)
case msg2 := <-channel2:
    fmt.Println("Received from channel2:", msg2)
case channel3 <- "hello":
    fmt.Println("Sent to channel3")
}
```

## Key Properties

- **Non-deterministic**: If multiple channels are ready, Go randomly chooses one
- **Blocking**: Will wait until at least one case can proceed
- **One execution**: Only one case runs per select statement
- **Fair scheduling**: Random selection prevents one fast channel from starving others

## Infinite Select Loop

Common pattern for continuously monitoring multiple channels:

```go
for {
    select {
    case msg := <-ch1:
        handleMessage1(msg)
    case msg := <-ch2:
        handleMessage2(msg)
    }
}
```

## Why Use Select?

- **Multiplexing**: Handle multiple channels in one place
- **Non-blocking patterns**: With default case (not in this exercise)
- **Timeouts**: Using `time.After()` (you'll see this in exercise 40)
- **Fan-in**: Combine multiple input channels into one handler

## Your Task

Complete the exercise to create a system with:
1. Three channels (`c1`, `c2`, `c3`)
2. A `name` function that sends names to a channel in an infinite loop
3. Three goroutines running the `name` function with different names
4. A select statement that receives from all three channels and prints the names

## Expected Behavior

You should see names from all three goroutines appearing in random order, demonstrating that select fairly chooses between ready channels.

## Important Notes

- The goroutines run forever (infinite loops)
- Select will randomly pick among ready channels
- You'll see interleaved output from all three goroutines
- The program runs forever (use Ctrl+C to stop)

<!-- starter:start -->
```go
// Exercise: Select with multiple channels
// Create three channels (c1, c2, c3) and launch three goroutines running sendName(c, label)
// which sends its label every 2 seconds.
// Use a select loop in main to print messages from whichever channel is ready first.

package main

import (
	"fmt"
	"time"
)

func sendName(c chan<- string, label string) {
	// TODO: Loop forever, sending label to c and sleeping 2 seconds.
	_, _ = c, label
	_ = time.Second
}

func main() {
	c1 := make(chan string)
	c2 := make(chan string)
	c3 := make(chan string)

	// TODO: Launch three sendName goroutines and read from c1, c2, c3 using select.
	_, _, _ = c1, c2, c3
	_ = sendName
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Select with multiple channels
// Multiplex messages from three goroutines using a select statement.

package main

import (
	"fmt"
	"time"
)

func sendName(c chan<- string, label string) {
	for {
		c <- label
		time.Sleep(2 * time.Second)
	}
}

func main() {
	c1 := make(chan string)
	c2 := make(chan string)
	c3 := make(chan string)

	go sendName(c1, "John")
	go sendName(c2, "Mary")
	go sendName(c3, "Fritz")

	// Loop forever printing whichever channel delivers next (Ctrl+C to stop).
	for {
		select {
		case msg := <-c1:
			fmt.Println(msg)
		case msg := <-c2:
			fmt.Println(msg)
		case msg := <-c3:
			fmt.Println(msg)
		}
	}
}
```
<!-- solution:end -->

</details>

# Exercise 40: Channels and Timeouts

## Implementing Timeouts with Select

Timeouts are crucial in concurrent programming to avoid waiting indefinitely for slow or unresponsive operations. Go makes timeouts elegant using the `select` statement combined with `time.After()`.

## The time.After() Function

`time.After(duration)` returns a channel that will receive a value after the specified duration:

```go
timeout := time.After(3 * time.Second)
<-timeout  // Blocks for 3 seconds
```

## Timeout Pattern with Select

Combine `time.After()` with `select` to create timeouts:

```go
select {
case result := <-workChannel:
    fmt.Println("Work completed:", result)
case <-time.After(5 * time.Second):
    fmt.Println("Operation timed out!")
}
```

## Why Timeouts Matter

- **Prevent hanging**: Don't wait forever for slow operations
- **Resource management**: Free up goroutines that are waiting
- **User experience**: Provide feedback when operations take too long
- **System reliability**: Detect and handle unresponsive components

## Your Task

Create a timeout mechanism where:
1. A goroutine sleeps for 10 seconds then sends a message
2. The main program waits for either:
   - The message from the channel, OR
   - A timeout after 3 seconds
3. Since the timeout (3s) is shorter than the work time (10s), the timeout should occur first

## Expected Behavior

You should see "Timeout!!!!" printed because the 3-second timeout occurs before the 10-second work completes.

## Key Concepts

- `time.After()` creates a timeout channel
- `select` waits for whichever happens first
- This pattern is non-blocking and deterministic

<!-- starter:start -->
```go
// Exercise: Channels and timeouts
// Launch a goroutine that waits 10 seconds before sending "10 seconds passed" into c.
// In main, select between receiving from c and a 3-second timeout via time.After.

package main

import (
	"fmt"
	"time"
)

func slowTask(c chan<- string) {
	// TODO: Loop, sleep 10 seconds, and send "10 seconds passed" into c.
	_ = c
	_ = time.Second
}

func main() {
	c := make(chan string)
	go slowTask(c)

	// TODO: Select between <-c and <-time.After(3 * time.Second).
	_ = c
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Channels and timeouts
// Use select with time.After to handle slow channel operations.
// Note (Go 1.23+/1.27): time.After timers are garbage-collected promptly even if not fired.

package main

import (
	"fmt"
	"time"
)

func slowTask(c chan<- string) {
	for {
		time.Sleep(10 * time.Second)
		c <- "10 seconds passed"
	}
}

func main() {
	c := make(chan string)
	go slowTask(c)

	for {
		select {
		case msg := <-c:
			fmt.Println(msg)
		case <-time.After(3 * time.Second):
			fmt.Println("Timeout!")
		}
	}
}
```
<!-- solution:end -->

</details>

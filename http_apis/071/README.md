# Exercise 71: TCP Client with net Package

## Creating TCP Clients

A TCP client connects to a server and can send/receive data. This complements the server from the previous exercise.

## Key Client Functions

**net.Dial()** - Connect to server:
```go
conn, err := net.Dial("tcp", "localhost:8000")
```

**Writing to connection:**
```go
fmt.Fprintf(conn, "Hello server\n")
```

**Reading from stdin:**
```go
reader := bufio.NewReader(os.Stdin)
text, err := reader.ReadString('\n')
```

## Basic Client Structure

```go
// Connect to server
conn, err := net.Dial("tcp", "localhost:8000")

for {
    // Get user input
    reader := bufio.NewReader(os.Stdin) 
    fmt.Print("Enter message: ")
    text, _ := reader.ReadString('\n')
    
    // Send to server
    fmt.Fprintf(conn, text)
    
    // Read server response
    message, _ := bufio.NewReader(conn).ReadString('\n')
    fmt.Print("Server:", message)
}
```

## Testing Client-Server

1. **Start server** (exercise 70) in one terminal
2. **Start client** (this exercise) in another terminal
3. **Type messages** in client - they appear on server
4. **Bidirectional communication** possible

## Your Task

Create a TCP client that:
1. Connects to localhost:8000 (your server from previous exercise)
2. Prompts user for text input
3. Sends input to server
4. Waits for server response
5. Repeats in a loop

This demonstrates the client side of network communication and completes your client-server pair.

<!-- starter:start -->
```go
// Exercise: TCP Client with the net package
// Connect to localhost:8000 over TCP, read lines from stdin, send them to the server,
// and print the server's reply.

package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	// TODO: Dial "localhost:8000" with net.Dial("tcp", "localhost:8000"),
	// read lines from os.Stdin, send them to conn, and read the server reply.
	_, _, _, _ = net.Dial, bufio.NewReader, os.Stdin, log.Fatal
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: TCP Client with the net package
// Connect to the TCP server from Exercise 70 on localhost:8000 and exchange messages.

package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8000")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	stdin := bufio.NewReader(os.Stdin)
	server := bufio.NewReader(conn)

	for {
		fmt.Print("Text to send: ")
		text, err := stdin.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		if _, err := fmt.Fprint(conn, text); err != nil {
			log.Fatal(err)
		}

		reply, err := server.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print("Message from server: ", reply)
	}
}
```
<!-- solution:end -->

</details>

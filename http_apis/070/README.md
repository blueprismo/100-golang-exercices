# Exercise 70: TCP Server with net Package

## Introduction to Network Programming

Go's `net` package provides excellent support for network programming. You can create TCP/UDP servers and clients with minimal code.

## TCP Server Basics

A TCP server:
1. **Listens** on a specific port
2. **Accepts** incoming connections  
3. **Handles** client communications
4. **Reads/Writes** data to/from clients

## Key Functions

**net.Listen()** - Start listening:
```go
listener, err := net.Listen("tcp", ":8080")
```

**listener.Accept()** - Accept connections:
```go
conn, err := listener.Accept()
```

**Reading from connection:**
```go
reader := bufio.NewReader(conn)
message, err := reader.ReadString('\n')
```

## Basic Server Structure

```go
// Listen on port
listener, err := net.Listen("tcp", ":8000")

// Accept connection  
conn, err := listener.Accept()

// Read messages in loop
for {
    reader := bufio.NewReader(conn)
    message, err := reader.ReadString('\n')
    fmt.Println("Received:", message)
}
```

## Testing Your Server

Once your server runs:
- **netcat**: `nc localhost 8000`
- **telnet**: `telnet localhost 8000`  
- **curl**: For HTTP-like testing

## Your Task

Create a basic TCP server that:
1. Listens on port 8000
2. Accepts a connection
3. Reads messages from the client in a loop
4. Prints received messages

This is foundational for building web servers, chat servers, and other networked applications.

<!-- starter:start -->
```go
// Exercise: TCP Server with the net package
// Listen on TCP port :8000, accept a connection, read newline-delimited messages,
// print them, and echo a confirmation back to the client.
// Docs: https://pkg.go.dev/net

package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func main() {
	fmt.Println("Starting TCP server on :8000...")
	// TODO: Call net.Listen("tcp", ":8000"), accept a connection, and read lines with bufio.NewReader(conn).ReadString('\n').
	_, _, _ = net.Listen, bufio.NewReader, log.Fatal
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: TCP Server with the net package
// Listen on TCP :8000, read lines from a connected client, and echo a reply.

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	fmt.Println("TCP server listening on :8000")

	conn, err := ln.Accept()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("Client disconnected")
				return
			}
			log.Fatal(err)
		}
		fmt.Print("Message received: ", message)
		if _, err := fmt.Fprintf(conn, "Echo: %s", message); err != nil {
			log.Fatal(err)
		}
	}
}
```
<!-- solution:end -->

</details>

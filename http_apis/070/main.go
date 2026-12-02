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

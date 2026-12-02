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

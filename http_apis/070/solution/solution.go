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

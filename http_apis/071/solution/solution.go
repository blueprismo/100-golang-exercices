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

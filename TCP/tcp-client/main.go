package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {

	// Dial to server
	conn, err := net.Dial("tcp", "192.168.16.227:9090")
	if err != nil {
		fmt.Println("Connection error:", err)
		return
	}
	defer conn.Close()

	serverReader := bufio.NewReader(conn)
	userReader := bufio.NewReader(os.Stdin)

	fmt.Println("Connected to server")
	fmt.Println("Type your command (e.g., 01STERNA). Type 'exit' to quit.")

	for {
		fmt.Print("> ")

		//  Read from terminal
		input, err := userReader.ReadString('\n')
		if err != nil {
			fmt.Println("Input error:", err)
			return
		}

		input = strings.TrimSpace(input)

		//  Exit condition
		if input == "exit" {
			fmt.Println("Closing connection...")
			return
		}

		//  Send to server
		fmt.Fprintf(conn, input+"\n")

		//  Read response
		response, err := serverReader.ReadString('\n')
		if err != nil {
			fmt.Println("Server disconnected")
			return
		}

		fmt.Println("Server:", strings.TrimSpace(response))
	}
}

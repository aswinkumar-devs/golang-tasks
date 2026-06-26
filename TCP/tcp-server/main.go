package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func main() {

	listener, err := net.Listen("tcp", ":8888")
	if err != nil {
		fmt.Println("TCP Server Error:", err)
	}

	fmt.Println("TCP Server started on port", 8888)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	addr := conn.RemoteAddr().String()
	fmt.Println("Client connected:", addr)

	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Read error:", err)
			return
		}

		message = strings.TrimSpace(message)
		fmt.Println("Received:", message)

		response, valid := processMessage(message)

		//  STRICT MODE: close on invalid
		if !valid {
			fmt.Println("Invalid message. Closing:", addr)

			conn.Write([]byte(response + "\n"))
			conn.Write([]byte("Connection closed\n"))

			return //  IMPORTANT → closes connection
		}

		conn.Write([]byte(response + "\n"))
	}
}

func processMessage(msg string) (string, bool) {

	now := time.Now().Format("2006-01-02 15:04:05")

	// Length validation
	if len(msg) < 8 {
		return fmt.Sprintf("INVALID COMMAND | %s", now), false
	}

	code := msg[:2]
	suffix := msg[2:]

	// Suffix validation
	if suffix != "STERNA" {
		return fmt.Sprintf("INVALID COMMAND | %s", now), false
	}

	// Command routing
	switch code {

	case "01":
		return fmt.Sprintf("WELCOME | %s", now), true

	case "02":
		return fmt.Sprintf("HELLO | %s", now), true

	case "03":
		return fmt.Sprintf("THANK YOU | %s", now), true

	default:
		return fmt.Sprintf("INVALID COMMAND | %s", now), false
	}
}

// package main

// import (
// 	"fmt"
// 	"net"
// 	"strings"
// 	"time"
// )

// func main() {
// 	listener, err := net.Listen("tcp", ":8080")
// 	if err != nil {
// 		panic(err)
// 	}
// 	fmt.Println("Server started on port 8080")

// 	for {
// 		conn, err := listener.Accept()
// 		if err != nil {
// 			continue
// 		}

// 		fmt.Println("New client connected:", conn.RemoteAddr())

// 		go handleClient(conn)
// 	}
// }

// func handleClient(conn net.Conn) {
// 	defer conn.Close()

// 	validRequests := []string{
// 		"REQ1",
// 		"REQ2",
// 		"REQ3",
// 	}
// 	buffer := make([]byte, 1024)
// 	i := 0

// 	for {
// 		n, err := conn.Read(buffer)
// 		if err != nil {
// 			fmt.Println("Client disconnected:", conn.RemoteAddr())
// 			return
// 		}

// 		msg := strings.TrimSpace(string(buffer[:n]))
// 		fmt.Printf("Client %s sent: %s\n", conn.RemoteAddr(), msg)

// 		//  Validate request
// 		if i >= len(validRequests) || msg != validRequests[i] {
// 			conn.Write([]byte("ERROR: Invalid Request. Connection Closed"))
// 			return //  close connection
// 		}

// 		//  valid request
// 		currentTime := time.Now().Format("2006-01-02 15:04:05")
// 		response := fmt.Sprintf("ACK %d | Time: %s", i+1, currentTime)
// 		conn.Write([]byte(response))
// 		i++
// 	}

// }

// // package main

// // import (
// // 	"fmt"
// // 	"net"
// // )

// // func main() {
// // 	// 1. Start listening on port
// // 	listener, err := net.Listen("tcp", ":8080")
// // 	if err != nil {
// // 		panic(err)
// // 	}
// // 	fmt.Println("Server started on port 8080")

// // 	for {
// // 		// 2. Accept connection
// // 		conn, err := listener.Accept()
// // 		if err != nil {
// // 			continue
// // 		}

// // 		// 3. Handle client in goroutine
// // 		go handleConnection(conn)
// // 	}
// // }

// // func handleConnection(conn net.Conn) {
// // 	defer conn.Close()

// // 	buffer := make([]byte, 1024)

// // 	// 4. Read data
// // 	n, err := conn.Read(buffer)
// // 	if err != nil {
// // 		return
// // 	}

// // 	msg := string(buffer[:n])
// // 	fmt.Println("Received:", msg)

// // 	// 5. Send response
// // 	conn.Write([]byte("Hello Client"))
// // }

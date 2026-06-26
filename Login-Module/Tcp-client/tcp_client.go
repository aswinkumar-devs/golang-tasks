package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"

	"Login-Module/protocol"
	"Login-Module/security"

	"github.com/joho/godotenv"
)

func main() {

	// -------------------------------
	// Load ENV
	// -------------------------------
	err := godotenv.Load("../.env")
	if err != nil {
		fmt.Println("Error loading .env file")
		return
	}

	key := []byte(os.Getenv("TCP_SECRET_KEY"))

	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		fmt.Println("Invalid TCP_SECRET_KEY length")
		return
	}

	// -------------------------------
	// Connect to Server
	// -------------------------------
	conn, err := net.Dial("tcp", "localhost:9090")
	if err != nil {
		fmt.Println("Connection error:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected to server")

	// -------------------------------
	// Write Channel (IMPORTANT)
	// -------------------------------
	writeChan := make(chan []byte)

	// -------------------------------
	// Writer Goroutine (ONLY writer)
	// -------------------------------
	go func() {
		for data := range writeChan {

			err := binary.Write(conn, binary.BigEndian, int32(len(data)))
			if err != nil {
				fmt.Println("Length write error:", err)
				return
			}

			written, err := conn.Write(data)
			if err != nil {
				fmt.Println("Write error:", err)
				return
			}

			if written != len(data) {
				fmt.Println("Partial write detected")
				return
			}
		}
	}()

	// -------------------------------
	// Start Heartbeat
	// -------------------------------
	startHeartbeat(writeChan, key)

	// -------------------------------
	// Start Reader Goroutine
	// -------------------------------
	go readResponses(conn, key)

	// -------------------------------
	// User Input Loop
	// -------------------------------
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Format: <code> <message> (e.g., 04 Aswin) | type 'exit' to quit")

	for {
		fmt.Print("> ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "exit" {
			return
		}

		parts := strings.SplitN(input, " ", 2)
		if len(parts) < 2 {
			fmt.Println("Invalid input")
			continue
		}

		msg := protocol.TCPMessage{
			Code: protocol.Command(parts[0]),
			Data: parts[1],
			Time: time.Now().Format(time.RFC3339),
		}

		sendMessage(msg, writeChan, key)
	}
}

func sendMessage(msg protocol.TCPMessage, writeChan chan []byte, key []byte) {

	// Marshal
	jsonData, err := json.Marshal(msg)
	if err != nil {
		fmt.Println("Marshal error:", err)
		return
	}

	// Encrypt
	encrypted, err := security.Encrypt(jsonData, key)
	if err != nil {
		fmt.Println("Encrypt error:", err)
		return
	}

	// Send via channel (SAFE)
	writeChan <- encrypted
}

func startHeartbeat(writeChan chan []byte, key []byte) {

	ticker := time.NewTicker(20 * time.Second)

	go func() {
		for range ticker.C {

			msg := protocol.TCPMessage{
				Code: "01",
				Data: "PING",
				Time: time.Now().Format(time.RFC3339),
			}

			sendMessage(msg, writeChan, key)

			fmt.Println("Heartbeat Sent")
		}
	}()
}

func readResponses(conn net.Conn, key []byte) {

	for {

		// Read length
		var length int32
		err := binary.Read(conn, binary.BigEndian, &length)
		if err != nil {
			fmt.Println("Server disconnected")
			return
		}

		if length <= 0 || length > 4096 {
			fmt.Println("Invalid response length:", length)
			return
		}

		// Read payload
		data := make([]byte, length)
		_, err = io.ReadFull(conn, data)
		if err != nil {
			fmt.Println("Read error:", err)
			return
		}

		// Decrypt
		decrypted, err := security.Decrypt(data, key)
		if err != nil {
			fmt.Println("Decrypt error:", err)
			return
		}

		var resp protocol.TCPMessage
		err = json.Unmarshal(decrypted, &resp)
		if err != nil {
			fmt.Println("JSON error:", err)
			return
		}

		fmt.Println("Server:", resp.Data)
	}
}

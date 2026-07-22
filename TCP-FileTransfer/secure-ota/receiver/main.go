package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"secure-ota/common"
	"strings"
	"sync"
	"syscall"
	"time"
)

var connMutex sync.Mutex

const LocalPinFile = "client_pin.txt"

func saveLocalPin(hashedPin string) {
	_ = os.WriteFile(LocalPinFile, []byte(hashedPin), 0644)
}

func getLocalPin() string {
	b, err := os.ReadFile(LocalPinFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func safeSendEvent(conn net.Conn, devID byte, payload []byte) error {
	connMutex.Lock()
	defer connMutex.Unlock()
	return common.WriteEventPacket(conn, devID, payload)
}

func safeSendPacket(conn net.Conn, pType byte, idx uint16, payload []byte) error {
	connMutex.Lock()
	defer connMutex.Unlock()
	return common.WritePacket(conn, pType, idx, payload)
}

func showMenu() {
	fmt.Println("\n--- TCP CLIENT MENU ---")
	fmt.Println("01 <pin> : Login (e.g. '01 482910')")
	fmt.Println("02       : Reset PIN")
	fmt.Println("03       : Logout (Keep App Running)")
	fmt.Println("04       : Exit Application")
	fmt.Println("-----------------------")
	fmt.Print("Enter option: ")
}

func main() {
	if err := common.LoadConfig(); err != nil {
		log.Printf("Warning: Failed to load workspace configuration settings")
	}

	targetAddr := "127.0.0.1:" + common.AppConfig.TcpPort
	conn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		log.Fatalf("[CLIENT] Could not link up to network interface %s: %v", targetAddr, err)
	}
	defer conn.Close()

	fmt.Printf("\n[CLIENT] Connected to %s. Waiting for Auth...\n", targetAddr)

	// REMOVED the blind startup file check here to prevent race conditions on first-time connection.

	isAuthenticated := false
	fileTransferActive := false

	showMenu()

	// 1. Interactive Terminal Input Loop
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			input := strings.TrimSpace(scanner.Text())
			parts := strings.Fields(input)

			if len(parts) == 0 {
				fmt.Print("Enter option: ")
				continue
			}

			command := parts[0]

			switch command {
			case "01": // Login validation
				if isAuthenticated {
					fmt.Println("[CLIENT] You are already logged in.")
					break
				}
				if len(parts) != 2 {
					fmt.Println("[CLIENT] Usage: 01 <6-digit-pin>")
					break
				}

				inputPin := parts[1]
				storedHash := getLocalPin()

				if storedHash == "" {
					fmt.Println("[CLIENT] No PIN saved locally. Please wait for server sync.")
					break
				}

				// Phase 3: Hash validation
				hashedInput := common.HashPin(inputPin)

				if hashedInput == storedHash {
					fmt.Println("[CLIENT] PIN Validated Locally. Requesting Access (GRANTED) from server...")
					_ = safeSendEvent(conn, 0x00, common.BuildEventPayload(common.CmdLoginGranted))
				} else {
					fmt.Println("[CLIENT] PIN Mismatch. Sending Access (DENIED) to server...")
					_ = safeSendEvent(conn, 0x00, common.BuildEventPayload(common.CmdLoginDenied))
				}

			case "02": // Reset PIN
				if !isAuthenticated {
					fmt.Println("[CLIENT] Unauthorized! You must login (01) first.")
				} else {
					fmt.Println("[CLIENT] Requesting new PIN from server...")
					_ = safeSendEvent(conn, 0x00, common.BuildEventPayload(common.CmdResetPin))
				}

			case "03": // Soft Logout
				if isAuthenticated {
					fmt.Println("[CLIENT] Logging out... Session closed, but app remains running.")
					_ = safeSendEvent(conn, 0x00, common.BuildEventPayload(common.CmdLogout))
					isAuthenticated = false
					fileTransferActive = false
					showMenu()
				} else {
					fmt.Println("[CLIENT] You are not logged in.")
				}

			case "04": // Hard Exit
				fmt.Println("[CLIENT] Exiting application...")
				if isAuthenticated {
					_ = safeSendEvent(conn, 0x00, common.BuildEventPayload(common.CmdLogout))
				}
				os.Exit(0)

			default:
				fmt.Println("[CLIENT] Unknown option. Please select 01, 02, 03, or 04.")
			}
			fmt.Print("\nEnter option: ")
		}
	}()

	// Graceful Shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		if isAuthenticated {
			_ = safeSendEvent(conn, 0x00, common.BuildEventPayload(common.CmdLogout))
		}
		conn.Close()
		os.Exit(0)
	}()

	// Automatic Background Heartbeat
	startHeartbeat := func() {
		go func() {
			ticker := time.NewTicker(time.Duration(common.AppConfig.HeartbeatIntervalSec) * time.Second)
			clientFirmwarePath := filepath.Join("received_files", "firmware.bin")

			for range ticker.C {
				if !isAuthenticated || fileTransferActive {
					continue
				}
				version, err := readVersionFromFile(clientFirmwarePath)
				if err != nil {
					_ = safeSendEvent(conn, 0x00, common.BuildEventPayload(common.CmdFileReq, 0x00))
				} else {
					_ = safeSendEvent(conn, 0x00, common.BuildEventPayload(common.CmdHeartbeat, version))
				}
			}
		}()
	}

	var fileBuffer bytes.Buffer
	var expectedSize uint64
	var expectedPackets uint16
	var expectedCRC byte
	var expectedVersion byte
	var fileName string
	var receivedPackets uint16

	for {
		packetType, index, payload, err := common.ReadPacket(conn)
		if err != nil {
			fmt.Println("\n[CLIENT] Connection closed by server.")
			os.Exit(0)
		}

		if packetType == common.TypePing {
			_, decData, err := common.ReadEventPacket(payload)
			if err == nil && len(decData) >= 1+common.RTCLen {
				command := decData[0]
				rtc := string(decData[1 : 1+common.RTCLen])

				// Phase 1: Answer Zero-Knowledge Challenge
				if command == common.CmdChallenge {
					fmt.Println("\n[CLIENT] Server issued Auth Challenge. Solving...")
					nonce := decData[1+common.RTCLen:]
					respPayload := append(common.BuildEventPayload(common.CmdChallengeRes), nonce...)
					_ = safeSendEvent(conn, 0x00, respPayload)
					fmt.Print("Enter option: ")
					continue
				}

				// Handle Server Ready signal for returning clients
				if command == common.CmdServerReady {
					if getLocalPin() == "" {
						fmt.Println("\n[CLIENT] Local PIN missing. Requesting old PIN recovery from server...")
						_ = safeSendEvent(conn, 0x00, common.BuildEventPayload(common.CmdFetchOldPin))
					}
					fmt.Print("Enter option: ")
					continue
				}

				if command == common.CmdLimitReached {
					fmt.Println("\n[CLIENT] SERVER WARNING: Rate limit reached. Please wait 1 minute before resetting PIN.")
					fmt.Print("Enter option: ")
					continue
				}

				if command == common.CmdPinSync {
					if len(decData) >= 1+common.RTCLen+6 {
						rawPin := string(decData[1+common.RTCLen : 1+common.RTCLen+6])
						// Phase 3: Hash before saving!
						hashedPin := common.HashPin(rawPin)
						saveLocalPin(hashedPin)

						fmt.Printf("\n[CLIENT] Received Sync: New PIN saved locally (Hashed) -> %s\n", rtc)
						fmt.Print("Enter option: ")
					}
				} else if command == common.CmdLoginSuccess && !isAuthenticated {
					fmt.Println("\n[AUTH] Login Acknowledged by server! Starting normal operations.")
					isAuthenticated = true
					startHeartbeat()
					fmt.Print("Enter option: ")
				}
			}
			continue
		}

		if !isAuthenticated {
			continue
		}

		switch packetType {
		case common.TypeStart:
			if len(payload) < 12 {
				continue
			}
			expectedSize = binary.BigEndian.Uint64(payload[0:8])
			expectedPackets = binary.BigEndian.Uint16(payload[8:10])
			expectedVersion = payload[10]
			expectedCRC = payload[11]
			fileName = string(payload[12:])

			fileBuffer.Reset()
			receivedPackets = 0
			fileTransferActive = true
			fmt.Printf("\n[CLIENT] OTA Blast Started: '%s' (Size: %d bytes, Target V%d)\n", fileName, expectedSize, expectedVersion)

		case common.TypeData:
			if !fileTransferActive {
				continue
			}
			fileBuffer.Write(payload)
			receivedPackets++

		case common.TypeEnd:
			if !fileTransferActive {
				continue
			}

			fmt.Println("[CLIENT] Blast complete. Validating payload...")
			actualSize := uint64(fileBuffer.Len())
			actualCRC := common.CalculateCRC8(fileBuffer.Bytes())
			isValid := (receivedPackets == expectedPackets) && (actualSize == expectedSize) && (actualCRC == expectedCRC)

			if isValid {
				destDir := "received_files"
				_ = os.MkdirAll(destDir, 0755)
				outputName := filepath.Join(destDir, fileName)

				if err = os.WriteFile(outputName, fileBuffer.Bytes(), 0644); err != nil {
					_ = safeSendPacket(conn, common.TypeAck, index, []byte{common.NackSignal})
				} else {
					fmt.Printf("[CLIENT] Process verified! Firmware V%d saved to %s\n", expectedVersion, outputName)
					_ = safeSendPacket(conn, common.TypeAck, index, []byte{expectedCRC})
				}
			} else {
				fmt.Println("[CLIENT] Validation failed! Dropping corrupt file and sending NACK.")
				_ = safeSendPacket(conn, common.TypeAck, index, []byte{common.NackSignal})
			}

			fileTransferActive = false
			fmt.Print("\nEnter option: ")
		}
	}
}

func readVersionFromFile(filePath string) (byte, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	header := make([]byte, 6)
	if _, err := io.ReadFull(file, header); err != nil {
		return 0, fmt.Errorf("under-sized block data trace")
	}
	if string(header[0:4]) != "FIRM" {
		return 0, fmt.Errorf("bad magic validation string")
	}
	return header[5], nil
}

package main

import (
	"bytes"
	crand "crypto/rand" // Cryptographically secure random for the challenge nonce
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"secure-ota/common"
	"strings"
	"sync"
	"time"
)

const TargetFirmwareFile = "firmware.bin"
const ServerPinDB = "server_pins.json"
const ServerLogFile = "server.log"

// In-Memory Data Stores replacing the old Mutex file-reads
var (
	ipRegistry       sync.Map
	rateLimitTracker sync.Map
)

func init() {
	rand.Seed(time.Now().UnixNano())
	loadRegistryIntoMemory()
}

// loadRegistryIntoMemory reads the JSON once on startup (Phase 2)
func loadRegistryIntoMemory() {
	data, err := os.ReadFile(ServerPinDB)
	if err == nil {
		var pins map[string]string
		if err := json.Unmarshal(data, &pins); err == nil {
			for ip, pin := range pins {
				ipRegistry.Store(ip, pin)
			}
		}
	}
}

// syncRegistryToDisk runs in a background goroutine so it never blocks the network
func syncRegistryToDisk() {
	go func() {
		pins := make(map[string]string)
		ipRegistry.Range(func(key, value interface{}) bool {
			pins[key.(string)] = value.(string)
			return true
		})

		b, err := json.MarshalIndent(pins, "", "  ")
		if err == nil {
			_ = os.WriteFile(ServerPinDB, b, 0644)
		}
	}()
}

// writeLog handles appending timestamped events to server.log (Phase 3)
func writeLog(event string) {
	f, err := os.OpenFile(ServerLogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logEntry := fmt.Sprintf("[%s] %s\n", timestamp, event)
	f.WriteString(logEntry)
}

func main() {
	if err := common.LoadConfig(); err != nil {
		log.Printf("Warning: Failed to load configuration setup: %v", err)
	}

	port := common.AppConfig.TcpPort
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to bind TCP server on port %s: %v", port, err)
	}
	defer listener.Close()

	startupMsg := fmt.Sprintf("[SERVER] Concurrent connection broker running on port %s...", port)
	fmt.Println(startupMsg)
	writeLog("SERVER BOOT: " + startupMsg)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept connection error: %v", err)
			continue
		}
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	remoteIP := strings.Split(remoteAddr, ":")[0]

	connMsg := fmt.Sprintf("New TCP connection established from %s", remoteIP)
	fmt.Printf("[SERVER] %s\n", connMsg)
	writeLog("NETWORK: " + connMsg)

	// Step 1: Zero-Knowledge Handshake & Trust Validation (Phase 1)
	_, isKnown := ipRegistry.Load(remoteIP)
	if !isKnown {
		fmt.Printf("[AUTH] IP %s is unknown. Issuing cryptographic challenge...\n", remoteIP)
		writeLog(fmt.Sprintf("AUTH: Issuing challenge to unknown IP %s", remoteIP))

		nonce := make([]byte, 16)
		crand.Read(nonce)

		challengePayload := append(common.BuildEventPayload(common.CmdChallenge), nonce...)
		_ = common.WriteEventPacket(conn, 0x00, challengePayload)

		// Set a strict 10-second deadline for the challenge response
		_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		pType, _, payload, err := common.ReadPacket(conn)
		_ = conn.SetReadDeadline(time.Time{})

		if err != nil || pType != common.TypePing {
			fmt.Printf("[AUTH] IP %s failed challenge (timeout/bad packet). Dropping.\n", remoteIP)
			writeLog(fmt.Sprintf("SECURITY: Challenge failed for %s. Connection dropped.", remoteIP))
			return
		}

		_, decData, err := common.ReadEventPacket(payload)
		if err != nil || len(decData) < 1+common.RTCLen || decData[0] != common.CmdChallengeRes {
			fmt.Printf("[AUTH] IP %s provided invalid challenge response. Dropping.\n", remoteIP)
			return
		}

		respNonce := decData[1+common.RTCLen:]
		if !bytes.Equal(nonce, respNonce) {
			fmt.Printf("[AUTH] IP %s provided incorrect nonce. Dropping.\n", remoteIP)
			writeLog(fmt.Sprintf("SECURITY: Incorrect nonce from %s. Connection dropped.", remoteIP))
			return
		}

		// Challenge passed: Generate PIN and register IP
		newPin := fmt.Sprintf("%06d", rand.Intn(1000000))
		ipRegistry.Store(remoteIP, newPin)
		syncRegistryToDisk()

		fmt.Printf("[SERVER] Challenge passed! Generating First-Time PIN for %s\n", remoteIP)
		writeLog(fmt.Sprintf("AUTH: Challenge passed. IP %s added to registry.", remoteIP))

		syncPayload := append(common.BuildEventPayload(common.CmdPinSync), []byte(newPin)...)
		_ = common.WriteEventPacket(conn, 0x00, syncPayload)

	} else {
		// UPDATED BLOCK: Server now transmits CmdServerReady if the IP is already registered
		fmt.Printf("[SERVER] Client %s already registered. Sending Ready signal...\n", remoteIP)
		_ = common.WriteEventPacket(conn, 0x00, common.BuildEventPayload(common.CmdServerReady))
	}

	lastActivity := time.Now()
	timeoutDuration := time.Duration(common.AppConfig.HeartbeatTimeoutSec) * time.Second
	isAuthenticated := false

	// Heartbeat monitor
	go func() {
		for {
			time.Sleep(1 * time.Second)
			if time.Since(lastActivity) > timeoutDuration {
				fmt.Printf("[SERVER] Timeout: No activity from %s. Closing connection.\n", remoteIP)
				writeLog(fmt.Sprintf("NETWORK: Connection timeout for %s", remoteIP))
				conn.Close()
				return
			}
		}
	}()

	// Main packet processing loop
	for {
		packetType, _, payload, err := common.ReadPacket(conn)
		if err != nil {
			fmt.Printf("[SERVER] Connection closed for %s.\n", remoteIP)
			return
		}

		lastActivity = time.Now()

		if packetType == common.TypePing {
			_, decData, err := common.ReadEventPacket(payload)
			if err != nil || len(decData) < 1+common.RTCLen {
				continue
			}

			command := decData[0]
			rtc := string(decData[1 : 1+common.RTCLen])
			var clientVersion byte
			if len(decData) >= 1+common.RTCLen+1 {
				clientVersion = decData[1+common.RTCLen]
			}

			fmt.Printf("[NETWORK] Received Command 0x%02X from Client %s (%s)\n", command, remoteIP, rtc)

			// --- UNAUTHENTICATED STATE ---
			if !isAuthenticated {
				if command == common.CmdLoginGranted {
					isAuthenticated = true
					fmt.Printf("[AUTH] Client %s validated PIN locally. Login GRANTED.\n", remoteIP)
					writeLog(fmt.Sprintf("AUTH: Successful login from %s", remoteIP))
					_ = common.WriteEventPacket(conn, 0x00, common.BuildEventPayload(common.CmdLoginSuccess, 0x00))

				} else if command == common.CmdLoginDenied {
					fmt.Printf("[AUTH] Client %s provided wrong PIN. Awaiting retry...\n", remoteIP)
					writeLog(fmt.Sprintf("SECURITY: Failed login attempt from %s", remoteIP))
					continue // Keep the connection alive and wait for the next attempt
				} else if command == common.CmdFetchOldPin { // Phase 3 Recovery
					if storedPin, ok := ipRegistry.Load(remoteIP); ok {
						fmt.Printf("[SERVER] Client %s requested old PIN recovery. Sending...\n", remoteIP)
						writeLog(fmt.Sprintf("AUTH: PIN recovery requested by %s", remoteIP))
						syncPayload := append(common.BuildEventPayload(common.CmdPinSync), []byte(storedPin.(string))...)
						_ = common.WriteEventPacket(conn, 0x00, syncPayload)
					}

				} else {
					fmt.Printf("[SERVER] Ignoring command 0x%02X from %s prior to authentication.\n", command, remoteIP)
				}
				continue
			}

			// --- AUTHENTICATED STATE ---
			serverFirmwarePath := filepath.Join("files", TargetFirmwareFile)

			switch command {
			case common.CmdLogout:
				// Phase 3: Soft Logout (Do not return/close connection)
				isAuthenticated = false
				fmt.Printf("[AUTH] Client %s initiated safe Logout. Returning to login state.\n", remoteIP)
				writeLog(fmt.Sprintf("AUTH: Client %s logged out safely.", remoteIP))

			case common.CmdResetPin:
				// Phase 3: Rate Limiting
				now := time.Now()
				if lastReset, ok := rateLimitTracker.Load(remoteIP); ok {
					if now.Sub(lastReset.(time.Time)) < 60*time.Second {
						fmt.Printf("[SERVER] Rate limit triggered for %s on Reset PIN.\n", remoteIP)
						_ = common.WriteEventPacket(conn, 0x00, common.BuildEventPayload(common.CmdLimitReached))
						continue
					}
				}

				newPin := fmt.Sprintf("%06d", rand.Intn(1000000))
				ipRegistry.Store(remoteIP, newPin)
				rateLimitTracker.Store(remoteIP, now)
				syncRegistryToDisk()

				fmt.Printf("[SERVER] Processed Reset PIN request for %s. Syncing new PIN...\n", remoteIP)
				writeLog(fmt.Sprintf("SEC-AUDIT: PIN reset generated for IP %s", remoteIP))

				syncPayload := append(common.BuildEventPayload(common.CmdPinSync), []byte(newPin)...)
				_ = common.WriteEventPacket(conn, 0x00, syncPayload)

			case common.CmdHeartbeat:
				serverVersion, err := readVersionFromFile(serverFirmwarePath)
				if err != nil {
					continue
				}
				if clientVersion != serverVersion {
					fmt.Printf("[SERVER] Firmware divergence detected for %s (Client V%d vs Server V%d). Initializing OTA...\n", remoteIP, clientVersion, serverVersion)
					writeLog(fmt.Sprintf("OTA: Blast initiated for %s (V%d -> V%d)", remoteIP, clientVersion, serverVersion))
					triggerOTAWithRetry(conn)
				} else {
					fmt.Printf("[SERVER] Heartbeat OK from Client %s (System up to date on V%d)\n", remoteIP, clientVersion)
				}
			}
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
		return 0, fmt.Errorf("invalid binary size")
	}
	if string(header[0:4]) != "FIRM" {
		return 0, fmt.Errorf("corrupt file signature header")
	}
	return header[5], nil
}

func triggerOTAWithRetry(conn net.Conn) {
	filePath := filepath.Join("files", TargetFirmwareFile)
	for attempt := 1; attempt <= 3; attempt++ {
		fmt.Printf("[SERVER] Initiating OTA Blast sequence (Attempt %d/3)...\n", attempt)
		if transmitFileBlast(conn, filePath, TargetFirmwareFile) {
			fmt.Println("[SERVER] OTA pipeline transaction finished safely.")
			return
		}
		time.Sleep(2 * time.Second)
	}
}

func transmitFileBlast(conn net.Conn, filePath, fileName string) bool {
	fwData, err := os.ReadFile(filePath)
	if err != nil {
		return false
	}
	totalSize := int64(len(fwData))
	chunkSize := int64(common.AppConfig.OtaPacketSize)
	totalPackets := uint16((totalSize + chunkSize - 1) / chunkSize)
	fileCRC := common.CalculateCRC8(fwData)
	targetVersion, _ := readVersionFromFile(filePath)

	fileNameBytes := []byte(fileName)
	startPayload := make([]byte, 12+len(fileNameBytes))
	binary.BigEndian.PutUint64(startPayload[0:8], uint64(totalSize))
	binary.BigEndian.PutUint16(startPayload[8:10], totalPackets)
	startPayload[10] = targetVersion
	startPayload[11] = fileCRC
	copy(startPayload[12:], fileNameBytes)

	if err := common.WritePacket(conn, common.TypeStart, 0, startPayload); err != nil {
		return false
	}

	var index uint16 = 1
	var offset int64 = 0
	for offset < totalSize {
		end := offset + chunkSize
		if end > totalSize {
			end = totalSize
		}
		if err := common.WritePacket(conn, common.TypeData, index, fwData[offset:end]); err != nil {
			return false
		}
		offset = end
		index++
	}

	if err := common.WritePacket(conn, common.TypeEnd, index, []byte("EOF")); err != nil {
		return false
	}
	return waitForFinalVerdict(conn, index)
}

func waitForFinalVerdict(conn net.Conn, expectedEndIndex uint16) bool {
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	defer func() { _ = conn.SetReadDeadline(time.Time{}) }()

	packetType, index, ackPayload, err := common.ReadPacket(conn)
	if err != nil || packetType != common.TypeAck {
		return false
	}
	if len(ackPayload) > 0 && ackPayload[0] == common.NackSignal {
		return false
	}
	return index == expectedEndIndex
}

// generate_firmware.go
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// 1. Ensure the directories exist
	if err := os.MkdirAll("files", 0755); err != nil {
		fmt.Printf("Failed to create files directory: %v\n", err)
		return
	}
	if err := os.MkdirAll("received_files", 0755); err != nil {
		fmt.Printf("Failed to create received_files directory: %v\n", err)
		return
	}

	// 2. Generate Server Firmware (Version 2)
	serverFile := filepath.Join("files", "firmware.bin")
	err := createFirmwareFile(serverFile, 0x55, 0x02, "This is the NEW server firmware payload data...")
	if err != nil {
		fmt.Printf("Error creating server firmware: %v\n", err)
	} else {
		fmt.Printf("[OK] Created Server Firmware -> %s (Version: 2)\n", serverFile)
	}

	// 3. Generate Client Firmware (Version 1)
	clientFile := filepath.Join("received_files", "firmware.bin")
	err = createFirmwareFile(clientFile, 0x55, 0x01, "This is the OLD client firmware payload data...")
	if err != nil {
		fmt.Printf("Error creating client firmware: %v\n", err)
	} else {
		fmt.Printf("[OK] Created Client Firmware -> %s (Version: 1)\n", clientFile)
	}
}

// createFirmwareFile writes a binary file with the exact header structure needed
func createFirmwareFile(filePath string, devID byte, version byte, payload string) error {
	var buffer bytes.Buffer

	// --- HEADER (22 Bytes Total) ---

	// 1. Magic Word (4 bytes)
	buffer.WriteString("FIRM")

	// 2. Device ID (1 byte)
	buffer.WriteByte(devID)

	// 3. Firmware Version (1 byte)
	buffer.WriteByte(version)

	// 4. Signature (Exactly 16 bytes)
	signature := []byte("VALID_SIG_123456")
	buffer.Write(signature)

	// --- PAYLOAD ---

	// 5. The actual file data (variable length)
	buffer.WriteString(payload)

	// Write the complete buffer to the disk
	return os.WriteFile(filePath, buffer.Bytes(), 0644)
}

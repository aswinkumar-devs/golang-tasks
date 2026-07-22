package common

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"
)

// Frame types
const (
	TypeStart byte = 0x01
	TypeData  byte = 0x02
	TypeEnd   byte = 0x03
	TypeAck   byte = 0x04
	TypePing  byte = 0x05
)

// Event/Heartbeat Commands (Encrypted payload targets)
const (
	CmdHeartbeat byte = 0x01
	CmdFileReq   byte = 0x02 // Kept for the automated heartbeat system fallback

	// New PIN & Auth Commands
	CmdPinSync      byte = 0x10 // Server -> Client: Sending generated PIN
	CmdLoginGranted byte = 0x11 // Client -> Server: Local PIN validation matched
	CmdLoginDenied  byte = 0x12 // Client -> Server: Local PIN validation failed
	CmdLoginSuccess byte = 0x13 // Server -> Client: Auth successful, start normal ops
	CmdResetPin     byte = 0x14 // Client -> Server: Request a new PIN
	CmdLogout       byte = 0x15 // Client -> Server: Safe shutdown

	// Phase 1 & Phase 3 Additions (New Auth & Limit Logic)
	CmdFetchOldPin  byte = 0x16 // Client -> Server: Missing file, send old PIN
	CmdLimitReached byte = 0x17 // Server -> Client: Rate limit hit for PIN reset
	CmdChallenge    byte = 0x18 // Server -> Client: Zero-knowledge challenge (Nonce)
	CmdChallengeRes byte = 0x19 // Client -> Server: Decrypted challenge response
	CmdServerReady  byte = 0x1A // Server -> Client: IP known, ready for login
)

// OTA NACK Signal
const NackSignal byte = 0x00

// RTC String Format: date-month-year-hour-minute-second
const RTCFormat = "02-01-2006-15-04-05"
const RTCLen = 19

// GetRTCBytes returns the current timestamp formatted as 19 bytes: "DD-MM-YYYY-HH-MM-SS"
func GetRTCBytes() []byte {
	return []byte(time.Now().Format(RTCFormat))
}

// BuildEventPayload creates [Cmd (1B) | RTC (19B) | ExtraBytes...]
func BuildEventPayload(cmd byte, extraData ...byte) []byte {
	rtcBytes := GetRTCBytes()
	payload := make([]byte, 1+len(rtcBytes)+len(extraData))
	payload[0] = cmd
	copy(payload[1:1+len(rtcBytes)], rtcBytes)
	if len(extraData) > 0 {
		copy(payload[1+len(rtcBytes):], extraData)
	}
	return payload
}

// WriteEventPacket packs plaintext DevID along with encrypted Cmd, RTC, and Version/Data bytes
func WriteEventPacket(conn net.Conn, devID byte, unencryptedCmdData []byte) error {
	encryptedData, err := Encrypt(unencryptedCmdData)
	if err != nil {
		return fmt.Errorf("failed to encrypt event data: %v", err)
	}

	payload := append([]byte{devID}, encryptedData...)
	return WritePacket(conn, TypePing, 0, payload)
}

// ReadEventPacket splits the plaintext DevID out and decrypts the trailing network fields
func ReadEventPacket(payload []byte) (devID byte, decryptedData []byte, err error) {
	if len(payload) < 1 {
		return 0, nil, fmt.Errorf("event package wire frame too short")
	}

	devID = payload[0]
	encryptedData := payload[1:]

	decryptedData, err = Decrypt(encryptedData)
	if err != nil {
		return devID, nil, fmt.Errorf("event decryption payload error: %v", err)
	}

	return devID, decryptedData, nil
}

// WritePacket encapsulates the header, updates target CRC calculations, and handles body layer encryption
func WritePacket(conn net.Conn, packetType byte, index uint16, payload []byte) error {
	var encryptedPayload []byte
	var err error

	if len(payload) > 0 && (packetType == TypeData || packetType == TypeEnd) {
		encryptedPayload, err = Encrypt(payload)
		if err != nil {
			return fmt.Errorf("encryption error: %v", err)
		}
	} else {
		encryptedPayload = payload
	}

	payloadLen := uint16(len(encryptedPayload))
	crc := CalculateCRC8(encryptedPayload)

	header := make([]byte, 6)
	header[0] = packetType
	binary.BigEndian.PutUint16(header[1:3], index)
	binary.BigEndian.PutUint16(header[3:5], payloadLen)
	header[5] = crc

	frame := append(header, encryptedPayload...)
	_, err = conn.Write(frame)
	return err
}

// ReadPacket parses framing structures from stream and handles core structural data validation
func ReadPacket(conn net.Conn) (byte, uint16, []byte, error) {
	header := make([]byte, 6)
	_, err := io.ReadFull(conn, header)
	if err != nil {
		return 0, 0, nil, err
	}

	packetType := header[0]
	index := binary.BigEndian.Uint16(header[1:3])
	payloadLen := binary.BigEndian.Uint16(header[3:5])
	expectedCRC := header[5]

	payload := make([]byte, payloadLen)
	if payloadLen > 0 {
		_, err = io.ReadFull(conn, payload)
		if err != nil {
			return 0, 0, nil, err
		}
	}

	actualCRC := CalculateCRC8(payload)
	if actualCRC != expectedCRC {
		return 0, 0, nil, fmt.Errorf("CRC verification failed (expected 0x%02X, got 0x%02X)", expectedCRC, actualCRC)
	}

	if payloadLen > 0 && (packetType == TypeData || packetType == TypeEnd) {
		decryptedPayload, err := Decrypt(payload)
		if err != nil {
			return 0, 0, nil, fmt.Errorf("decryption error: %v", err)
		}
		return packetType, index, decryptedPayload, nil
	}

	return packetType, index, payload, nil
}

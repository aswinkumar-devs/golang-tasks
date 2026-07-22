package common

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
)

const polynomial uint8 = 0x07

// SharedKey is initialized dynamically during LoadConfig()
var SharedKey []byte

// HashPin takes a raw string PIN, hashes it using SHA-256, and returns a hex string
func HashPin(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:])
}

func CalculateCRC8(data []byte) uint8 {
	var crc uint8 = 0
	for _, b := range data {
		crc ^= b
		for i := 0; i < 8; i++ {
			if crc&0x80 != 0 {
				crc = (crc << 1) ^ polynomial
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func Encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(SharedKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return append(nonce, gcm.Seal(nil, nonce, plaintext, nil)...), nil
}

func Decrypt(encryptedData []byte) ([]byte, error) {
	block, err := aes.NewCipher(SharedKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := gcm.NonceSize()
	if len(encryptedData) < nonceSize {
		return nil, fmt.Errorf("encrypted data too short")
	}
	return gcm.Open(nil, encryptedData[:nonceSize], encryptedData[nonceSize:], nil)
}

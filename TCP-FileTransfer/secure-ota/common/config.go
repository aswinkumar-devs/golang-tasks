package common

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	TcpPort              string
	OtaPacketSize        int
	HeartbeatIntervalSec int
	HeartbeatTimeoutSec  int
	AesSecretKey         string
}

// Global AppConfig instance
var AppConfig Config

// LoadConfig loads the .env file and maps environment variables strictly
func LoadConfig() error {
	// Load environment variables from the .env file
	err := godotenv.Load()
	if err != nil {
		fmt.Println("[WARN] Error loading .env file:", err)
	}

	// If any of these are missing from your .env, the program will instantly crash (panic)
	AppConfig = Config{
		TcpPort:              getEnvOrPanic("TCP_PORT"),
		OtaPacketSize:        getEnvAsIntOrPanic("OTA_PACKET_SIZE"),
		HeartbeatIntervalSec: getEnvAsIntOrPanic("HEARTBEAT_INTERVAL_SEC"),
		HeartbeatTimeoutSec:  getEnvAsIntOrPanic("HEARTBEAT_TIMEOUT_SEC"),
		AesSecretKey:         getEnvOrPanic("AES_SECRET_KEY"),
	}

	// Safely process and initialize the shared crypto key (declared in security.go)
	initSharedKey()

	fmt.Println("[CONFIG] Application configurations loaded successfully!")
	return nil
}

// getEnvOrPanic retrieves a string env variable or panics if it is missing
func getEnvOrPanic(key string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		panic(fmt.Sprintf("FATAL: Environment variable '%s' is not set", key))
	}
	return strings.TrimSpace(value)
}

// getEnvAsIntOrPanic retrieves an env variable and strictly parses it to an int, or panics
func getEnvAsIntOrPanic(key string) int {
	valueStr := getEnvOrPanic(key)
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		panic(fmt.Sprintf("FATAL: Environment variable '%s' must be a valid integer, got: '%s'", key, valueStr))
	}
	return value
}

func initSharedKey() {
	keyBytes := []byte(AppConfig.AesSecretKey)

	// Enforce exactly 32 bytes (AES-256 requirement)
	if len(keyBytes) < 32 {
		padding := make([]byte, 32-len(keyBytes))
		for i := range padding {
			padding[i] = '!'
		}
		SharedKey = append(keyBytes, padding...)
	} else if len(keyBytes) > 32 {
		SharedKey = keyBytes[:32]
	} else {
		SharedKey = keyBytes
	}
}

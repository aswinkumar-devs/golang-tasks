package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

// DB is the global database connection
var DB *gorm.DB

// ConnectDatabase
func ConnectDatabase() {

	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	// Get the database connection string from environment variables
	dsn := os.Getenv("DB_DSN")

	// Connect to the database
	db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	// Set the global DB variable
	DB = db
	log.Println("Database connected")
}

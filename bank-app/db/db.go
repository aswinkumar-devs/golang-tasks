package db

import (
	"log"

	"bank-app/model"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := "sqlserver://sa:Sterna123@localhost:1433?database=myappdb"

	var err error
	DB, err = gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	// VERY IMPORTANT
	if DB == nil {
		log.Fatal("DB is nil after connection ❌")
	}

	err = DB.AutoMigrate(&model.Account{})
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Connection Established")
}

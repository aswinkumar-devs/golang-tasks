package database

import (
	"banking-app/model"
	"fmt"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := "sqlserver://sa:Sterna123@localhost:1433?database=myappdb"
	database, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("DataBase Connection Failed!")
	}

	fmt.Println("DataBase Connected Succesdully")
	database.AutoMigrate(&model.User{})

	DB = database

}

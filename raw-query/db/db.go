package db

import (
	"database/sql"
	"log"

	_ "github.com/microsoft/go-mssqldb"
)

var DB *sql.DB

func Connect() {
	var err error

	dsn := "sqlserver://sa:Sterna123@localhost:1433?database=myappdb"

	DB, err = sql.Open("sqlserver", dsn)
	if err != nil {
		log.Fatal(err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to SQL Server")

}

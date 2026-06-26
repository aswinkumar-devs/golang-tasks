package db

import(
	"database/sql"
	"log"
	_ "github.com/microsoft/go-mssqldb"
)

var DB *sql.DB

func Connect()  {
	var err error
	
	connString := "sqlserver://sa:Sterna123@localhost:1433?database=myappdb"

	DB, err = sql.Open("sqlserver", connString)
	if err != nil {
		log.Fatal("DB Connection Error ", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("DB Ping Error ", err)
	}

	log.Println("DB Connected")
}
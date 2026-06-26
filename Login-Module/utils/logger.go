package utils

import (
	"io"
	"log"
	"os"
)

var Logger *log.Logger

func InitLogger() {

	file, err := os.OpenFile("app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}

	multi := io.MultiWriter(os.Stdout, file)

	Logger = log.New(multi, "APP: ", log.Ldate|log.Ltime|log.Lshortfile)
}
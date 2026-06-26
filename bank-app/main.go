package main

import (
	"bank-app/db"
	"bank-app/router"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	db.Connect()
	r := mux.NewRouter()
	router.RegisterRouters(r)
	log.Println("Server running on 8080")
	http.ListenAndServe(":8080", r)
}

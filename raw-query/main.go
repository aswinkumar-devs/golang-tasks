package main

import (
	"log"
	"net/http"
	"raw-query/db"
	"raw-query/router"

	"github.com/gorilla/mux"
)

func main() {
	db.Connect()
	r := mux.NewRouter()
	router.RegisterRouters(r)
	log.Println("Server running on port : 8080")
	http.ListenAndServe(":8080", r)

}

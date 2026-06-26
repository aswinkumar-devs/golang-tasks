package router

import (
	"raw-query/handler"

	"github.com/gorilla/mux"
)

func RegisterRouters(r *mux.Router) {
	r.HandleFunc("/accounts", handler.GetAccount).Methods("GET")
	r.HandleFunc("/account", handler.CreateAccount).Methods("POST")
}

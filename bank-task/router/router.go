package router

import (
	"bank-task/handler"

	"github.com/gorilla/mux"
)

// RegisterRoutes sets up the API routes for the application
func RegisterRoutes(r *mux.Router) {

	// AccountCreation routes
	r.HandleFunc("/accounts", handler.CreateAccount).Methods("POST")

	// Account retrieval routes
	r.HandleFunc("/accounts", handler.GetAccounts).Methods("GET")
}

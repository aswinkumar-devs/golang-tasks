package main

import (
	"log"
	"net/http"

	"go-auth-app/handler"
	"go-auth-app/middleware"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Server is running 🚀"))
	}).Methods("GET")

	r.HandleFunc("/login", handler.Login).Methods("POST")

	userRoute := r.PathPrefix("/user").Subrouter()
	userRoute.Use(middleware.JWTMiddleware)
	userRoute.HandleFunc("/dashboard", handler.UserDashboard)

	adminRoute := r.PathPrefix("/admin").Subrouter()
	adminRoute.Use(middleware.JWTMiddleware)
	adminRoute.Use(middleware.AdminOnly)
	adminRoute.HandleFunc("/dashboard", handler.AdminDashboard)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}

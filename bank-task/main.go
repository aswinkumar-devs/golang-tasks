package main

import (
	"bank-task/config"
	"bank-task/model"
	"bank-task/router"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	// Connect to the database and run migrations
	config.ConnectDatabase()
	config.DB.AutoMigrate(&model.Data{})

	// Set up the router and routes
	r := mux.NewRouter()

	// Register API routes
	router.RegisterRoutes(r)

	// Serve static files for the frontend
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./frontend/")))

	// Set up logging to a .log file
	file, err := os.OpenFile("logs/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal("Failed to open log file:", err)
	}

	// Log to both file + terminal
	multi := io.MultiWriter(os.Stdout, file)
	log.SetOutput(multi)

	port := os.Getenv("PORT")

	// Start the server
	log.Println("Server running on http://localhost:" + port)
	http.ListenAndServe(":"+port, r)
}

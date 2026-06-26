package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Login-Module/config"
	"Login-Module/routes"
	"Login-Module/tcp"
	"Login-Module/utils"
)

func main() {

	//  Load ENV
	config.LoadEnv()

	//  Init Logger
	utils.InitLogger()

	//  Validate critical ENV
	tcpKey := config.GetEnv("TCP_SECRET_KEY")
	if len(tcpKey) != 16 && len(tcpKey) != 24 && len(tcpKey) != 32 {
		utils.Logger.Fatal("TCP_SECRET_KEY must be 16, 24, or 32 bytes")
	}

	//  Connect DB
	config.ConnectDB()

	//  Setup Routes
	routes.SetupRoutes()

	//  Start TCP Server 
	tcpPort := config.GetEnv("TCP_PORT")
	go func() {
		defer func() {
			if r := recover(); r != nil {
				utils.Logger.Println("TCP Server panic:", r)
			}
		}()

		utils.Logger.Println("Starting TCP Server on port", tcpPort)
		tcp.StartTCPServer(tcpPort)
	}()

	//  Serve Frontend
	fs := http.FileServer(http.Dir("./frontend"))
	http.Handle("/", fs)

	port := config.GetEnv("PORT")

	//  HTTP Server Config 
	server := &http.Server{
		Addr:         ":" + port,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	utils.Logger.Println("HTTP Server starting on port", port)
	fmt.Println("http://localhost:" + port)

	//  Using Graceful Shutdown 
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Logger.Fatal("HTTP Server failed:", err)
		}
	}()

	//  Wait for interrupt signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	utils.Logger.Println("Shutting down servers...")

	//  Graceful shutdown (HTTP)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		utils.Logger.Println("Shutdown error:", err)
	}

	utils.Logger.Println("Server stopped.....!")
}
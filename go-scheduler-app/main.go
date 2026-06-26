package main

import (
	"fmt"
	"strconv"
	"time"

	"go-scheduler-app/config"
	"go-scheduler-app/scheduler"
)

func main() {
	config.LoadEnv()

	appName := config.GetEnv("APP_NAME")
	intervalStr := config.GetEnv("INTERVAL")

	intervalMin, _ := strconv.Atoi(intervalStr)

	fmt.Println("Starting:", appName)

	scheduler.StartJob(time.Duration(intervalMin) * time.Minute)
}

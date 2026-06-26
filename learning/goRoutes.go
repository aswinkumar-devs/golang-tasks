package main

import (
	"fmt"
	"time"
)

func sayHello() {
	for i := 0; i < 10; i++ {
		println(i)
	}
}

func main1() {
	go sayHello() // runs concurrently

	time.Sleep(time.Second) // wait for goroutine to finish
	fmt.Println("Main function")
}

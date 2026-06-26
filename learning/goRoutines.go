package main

import (
	"fmt"
	"time"
)

func printNumbers() {
	for i := 1; i <= 20; i++ {
		fmt.Println("Number:", i)
		time.Sleep(500 * time.Millisecond)
	}
}

func printLetters() {
	for i := 'A'; i <= 'M'; i++ {
		fmt.Printf("Letter: %c\n", i)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {

	go printNumbers() // goroutine 1
	go printLetters() // goroutine 2

	time.Sleep(5 * time.Second) // wait for goroutines

	fmt.Println("Main function finished")
}

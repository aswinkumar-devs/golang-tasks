package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Welcome to Expence Tracker")
	fmt.Println("1.Add Expence")
	fmt.Println("2.View Expence")
	fmt.Println("3.Exit")

	var choice int
	fmt.Println("Enter your Choice-")
	fmt.Scan(&choice)

	switch choice {
	case 1:
		fmt.Println("Add expence")

	case 2:
		fmt.Println("View Expence")

	case 3:
		fmt.Println("exit")

	default:
		fmt.Println("Invaild Input")
	}

	var expences []Expence
}

func Case1(expences []Expence) {

	var amount float32
	var category string
	var note string

	fmt.Println("Enter the Expence :")
	fmt.Scan(&amount)
	fmt.Println("Enter the Category :")
	fmt.Scan(&category)
	fmt.Println("Enter the note :")
	fmt.Scan(&note)

	exp := Expence{
		Amount: amount,
		Category: category,
		Note: note,
		Date: time.Now(),
	}
	expences = append(expences, exp)
}

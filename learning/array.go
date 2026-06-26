package main

import (
	"fmt"
)

func main4() {

	var arr = [3]int{1, 2, 3}
	fmt.Printf("the array value is %v\n", arr)
	var arr1 = [...]int{1, 2, 3, 4, 5}
	fmt.Println(arr1)
	arr2 := [...]int{1, 2, 3, 4, 5, 6, 7}
	fmt.Println(arr2)
	fmt.Println(len(arr2))

	slice := []int{10, 20, 30}
	fmt.Println(slice)
	slice1 := arr2[1:4]
	fmt.Printf("the slice1 : %v\n", slice1)
	fmt.Printf("the slice1 len: %v\n", len(slice1))
	fmt.Printf("the slice1 cap: %v\n", cap(slice1))

	slice2 := make([]int, 5, 10)
	slice2[0] = 10
	slice2[1] = 20
	slice2[2] = 30
	slice2[3] = 40
	slice2[4] = 50
	slice2[4] = 55

	slice2 = append(slice2, 66, 77)
	slice3 := append(slice1, slice2...)
	fmt.Println(slice3)

	fmt.Printf("the slice 2 : %v\n", slice2)
	fmt.Printf("the slice 2 len: %v\n", len(slice2))
	fmt.Printf("the slice 2 cap: %v\n", cap(slice2))

	// var name string
	// fmt.Println("Enter your Name :")
	// fmt.Scanln(&name)
	// fmt.Println("Welcome ,",name)

	n := 1
	if n > 10 {
		fmt.Println("Not elligible")
	} else if n < 10 {
		fmt.Println("you are elligible")
	} else {
		fmt.Println("wrong number")
	}

	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	for i, v := range days {
		fmt.Printf("The index %v, and days are : %v\n", i, v)
	}

	fmt.Println("Enter a Number")
	var ne int
	fmt.Scan(&ne)
	// isPrime(ne)
	// fmt.Println(Add10(ne))
	// fmt.Println(mulDataReturn())
	fmt.Println("Recursive Function")
	recursiveFunc(1)

}

func isPrime(num int) {

	if num <= 1 {
		fmt.Println("Not a Prime")
	} else {
		c := 0
		for i := 1; i <= num; i++ {
			if num%i == 0 {
				c++
			}
		}
		if c == 2 {
			fmt.Println("It is Prime number")
		} else {
			fmt.Println("it is not a prime number")
		}
	}

}

func Add10(n int) int {
	return n + 10
}

// Multiple data returning function

func mulDataReturn() (a int, b bool) {
	a = 10
	b = true
	c := "Hello"
	fmt.Println(c)
	return

}

/* Recursive Function */

func recursiveFunc(x int) int {
	if x == 5 {
		return 0
	}
	fmt.Println(x)
	return recursiveFunc(x + 1)

}

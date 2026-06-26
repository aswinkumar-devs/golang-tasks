package main

import (
	"errors"
	"fmt"
)

func divide(a int, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("Can't divisible by 0")
	}
	return a / b, nil
}

func main5() {
	result, err := divide(20, 0)

	if err != nil {
		fmt.Println("Error", err)
		return
	}
	fmt.Println("result ", result)
}

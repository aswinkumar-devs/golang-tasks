package main

import "fmt"

//Multiple const declaration

const (
	A = "AB"
	B = 67
)

func main3() {
	// var a int = 20
	// var b bool
	// c := "hello"
	// var d = "19.03"
	// var e string
	// e="mass"

	//multiple var delclaration

	// var a,b,c,d = 10,true,30,"hi"

	// a,b,c,d := 10,true,30,"hi"

	//  Using block
	var (
		a          = 10
		b  bool    = true
		c          = "hi"
		d_ float32 = 19.09
	)

	// const PI float32= 3.14
	const PI = 3.14

	fmt.Println("hi hello")
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)
	fmt.Println(d_)
	fmt.Println(PI)
	fmt.Println(A, B)

	var pf int = 77
	fmt.Printf("the pf value is : %v and type is : %T\n", pf, pf)
	fmt.Printf("the pf value is : %v%%\n", pf)

	var C complex128 = 2 + 5i
	fmt.Print(C)
}

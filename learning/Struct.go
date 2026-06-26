package main

import "fmt"

type person struct {
	name string
	age  int
	dept string
	mark float32
}

func main2() {
	var p1 person

	p1.name = "Aswin Kumar M"
	p1.age = 21
	p1.dept = "CSE"
	p1.mark = 84.2
	printPerson(p1)


	var a = map[string]string{"name":"Aswin", "skill":"Java,Go"}
	fmt.Printf("The map values are \t %v\n",a)

	var b= make(map[string]int)
	b["a"]=10
	b["b"]=20
	b["c"]=30
	b["d"]=40
	b["e"]=50

	fmt.Println(b)
	fmt.Println(b["e"])
	b["a"]=100
	fmt.Println(b["a"])
	delete(b,"c")
	fmt.Println(b)

	val1,ok2 := b["c"]
	val3,ok3 := b["e"]
	val4,ok5 := b["f"]

	fmt.Println(val1,ok2)
	fmt.Println(val3,ok3)
	fmt.Println(val4,ok5)

	for k,v := range b{
		fmt.Println(k ,v)
	}


	// var c = make(map[string]int)
	// var d map[string]int
	// fmt.Println(c==nil)
	// fmt.Println(d==nil)
}

func printPerson(p1 person)  {
	fmt.Println(p1.name)
	fmt.Println(p1.age)
	fmt.Println(p1.dept)
	fmt.Println(p1.mark)
}


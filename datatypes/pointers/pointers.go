package main

import "fmt"

type person struct {
	name string
	age  int
}

func main() {
	intValue := 0

	var intPtr *int

	intPtr = &intValue

	intPtr2 := &intValue

	fmt.Println(intPtr)
	fmt.Println(intPtr2)

	fmt.Println(*intPtr)
	*intPtr = 100
	fmt.Println(*intPtr2)

	newPerson := &person{
		name: "John",
		age:  30,
	}
	fmt.Println(newPerson)

	person := new(person)
	fmt.Println(person)
}

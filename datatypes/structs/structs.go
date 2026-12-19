package main

import "fmt"

type person struct {
	name string
	age  int
}

func main() {
	srini := person{
		name: "Srini",
		age:  30,
	}
	sravani := person{
		name: "Sravani",
		age:  28,
	}
	fmt.Println(srini.name, srini.age)
	fmt.Println(sravani.name, sravani.age)
}

package main

import "fmt"

type CoffeeType string

func (coffee CoffeeType) Describe() {
	fmt.Println("This is delicious", coffee)
}

func main() {
	var myCoffee CoffeeType = "Latte"
	myCoffee.Describe()
}

package main

import "fmt"

type CofeeShop struct {
	Name  string
	Greet func(shop CofeeShop)
}

func greetShop(shop CofeeShop) {
	fmt.Println("Welcome to the", shop.Name)
}

func main() {
	myShop := CofeeShop{
		Name:  "My Coffee Shop",
		Greet: greetShop,
	}

	myShop.Greet(myShop)
}

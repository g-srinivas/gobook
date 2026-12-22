package main

import "fmt"

type CofeeShop struct {
	Name string
}

// Method with receiver of type CofeeShop
func (shop CofeeShop) Greet() {
	fmt.Println("Welcome to the", shop.Name)
}

func main() {
	myShop := CofeeShop{
		Name: "My Coffee Shop",
	}

	myShop.Greet()
}

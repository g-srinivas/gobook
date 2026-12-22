package main

import "fmt"

type CoffeeOrder struct {
	CoffeeType string
	CoffeeSize string
}

func main() {
	order := CoffeeOrder{CoffeeType: "Latte", CoffeeSize: "Medium"}

	fmt.Println(order)

	fmt.Println("CoffeeType", order.CoffeeType)
	fmt.Println("CoffeeSize", order.CoffeeSize)
}

package main

import "fmt"

type CoffeeOrder struct {
	CoffeeType   string
	CoffeeSize   string
	CustomerName string
	BonusPoints  int
}

func main() {
	var order CoffeeOrder

	fmt.Println(order)

	order.CoffeeType = "Latte"
	order.CoffeeSize = "Medium"
	order.CustomerName = "John Doe"
	order.BonusPoints = 10
	fmt.Println(order)
}

package main

import "fmt"

type CoffeeOrder struct {
	CoffeeName   string
	CoffeeType   string
	CoffeeSize   string
	CustomerName string
}

func main() {
	orderStruct := CoffeeOrder{
		CoffeeName:   "Latte",
		CoffeeType:   "Cappuccino",
		CoffeeSize:   "Medium",
		CustomerName: "John Doe",
	}

	orderMap := map[string]string{
		"CoffeeName":   "Latte",
		"CoffeeType":   "Cappuccino",
		"CoffeeSize":   "Medium",
		"CustomerName": "John Doe",
	}

	fmt.Println("----  Using Struct ----")
	fmt.Println("Customer:", orderStruct.CustomerName)
	fmt.Println("Coffee Name:", orderStruct.CoffeeName)
	fmt.Println("Coffee Type:", orderStruct.CoffeeType)
	fmt.Println("Coffee Size:", orderStruct.CoffeeSize)

	fmt.Println("----  Using Map ----")
	fmt.Println("Customer:", orderMap["CustomerName"])
	fmt.Println("Coffee Name:", orderMap["CoffeeName"])
	fmt.Println("Coffee Type:", orderMap["CoffeeType"])
	fmt.Println("Coffee Size:", orderMap["CoffeeSize"])

}

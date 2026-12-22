package main

/** List of types in Go that are passed by value:
- Basic types: int, float64, float32, bool, string, complex64, complex128, etc.
- Structs: Custom data types defined using the struct keyword.
- Arrays: Fixed-size collections of elements of the same type.
- Function types: Functions are also passed by value.
- Channels: Channels are passed by value, but they reference the same underlying channel.
- Interfaces: Interfaces are passed by value, but they reference the same underlying concrete type.
**/

type CoffeeOrder struct {
	CoffeeType string
	CoffeeSize string
}

func printReceiptCopy(order CoffeeOrder) {
	order.CoffeeType = "Cappuccino"
	order.CoffeeSize = "Large"
	println("Receipt Copy:", order.CoffeeType, order.CoffeeSize)
}

func main() {
	order := CoffeeOrder{"Latte", "Medium"}

	printReceiptCopy(order)

	println("Original Order:", order.CoffeeType, order.CoffeeSize)
}

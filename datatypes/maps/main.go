package main

import "fmt"

func main() {
	fruitWeight := map[string]int{
		"Orange": 100,
		"Apple":  200,
		"Banana": 300,
	}

	fmt.Println(10*fruitWeight["Orange"] + 20*fruitWeight["Banana"])

	for key, value := range fruitWeight {
		fmt.Println(key, value)
	}

	familyAges := map[string]int{
		"John":  30,
		"Jane":  25,
		"Jimmy": 5,
	}
	for key, value := range familyAges {
		if value < 18 {
			delete(familyAges, key)
		}
	}
	fmt.Println(familyAges)
}

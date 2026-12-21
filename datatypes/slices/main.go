package main

import "fmt"

func main() {
	slice := []int{1, 2, 3, 4, 5}

	length := len(slice)
	fmt.Println(length)

	capacity := cap(slice)
	fmt.Println(capacity)

	for _, value := range slice {
		fmt.Println(value)
	}

	sliceWithLen := make([]int, 5)
	fmt.Println(len(sliceWithLen))
	fmt.Println(cap(sliceWithLen))

	sliceWithLenAndCap := make([]int, 5, 10)
	fmt.Println(len(sliceWithLenAndCap))
	fmt.Println(cap(sliceWithLenAndCap))

	fmt.Println(sliceWithLenAndCap)

	var sliceVar []int
	fmt.Println(sliceVar == nil)
	fmt.Println(len(sliceVar))
	fmt.Println(cap(sliceVar))

	stringSlice := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"}
	newSlice1 := stringSlice[2:5]
	fmt.Println(newSlice1)

	newSlice2 := stringSlice[3:]
	fmt.Println(newSlice2)

	newSlice3 := stringSlice[:4]
	fmt.Println(newSlice3)
}

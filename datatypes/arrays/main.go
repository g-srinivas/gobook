package main

import "fmt"

func main() {
	var intArr [5]int
	intArr[0] = 10
	intArr[1] = 20
	intArr[2] = 30
	intArr[3] = 40
	intArr[4] = 50

	var arr1 = [5]int{1, 2, 3, 4, 5}
	fmt.Println(arr1)

	for _, value := range arr1 {
		fmt.Println(value)
	}

	var arr2 = [...]int{10, 20, 30, 40, 50}
	fmt.Println(arr2)

	var arr3 = [5]int{1, 2, 3}
	fmt.Println(arr3)

	var arr4 = [5]string{"a", "b", "c"}
	fmt.Println(arr4)

	var arr5 = [5]int{1: 20, 4: 60}
	fmt.Println(arr5)

	fmt.Println(len(arr1))

	ptrArr := [5]*int{1: new(int), 4: new(int)}
	*ptrArr[1] = 100
	fmt.Println(*ptrArr[1])
}

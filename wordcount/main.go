package main

import (
	"fmt"
)

func main() {
	text := "Hello, World!  "
	var numSpaces int
	for i := 0; i < len(text); i++ {
		if text[i] == ' ' {
			numSpaces++
		}
	}
	fmt.Println("Found", numSpaces+1, "Words")
}

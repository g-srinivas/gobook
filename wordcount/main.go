package main

import (
	"fmt"
	"strings"
)

func main() {
	text := "Hello, World!  "
	words := strings.Fields(text)
	fmt.Println("Found", len(words), "Words:", words)
}

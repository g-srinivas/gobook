package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("need to provide filename!")
		os.Exit(1)
	}

	for _, filename := range os.Args[1:] {
		wordCount, err := countWords(filename)
		if err != nil {
			log.Println(err)
			os.Exit(1)
		}
		fmt.Printf("Found %d words in %s\n", wordCount, filename)
	}
}

func countWords(filename string) (int, error) {
	file, err := os.Open(filename)
	if err != nil {
		log.Println(err)
		return 0, err
	}
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	var wordCount int
	for scanner.Scan() {
		wordCount++
	}
	if scanner.Err() != nil {
		log.Println(scanner.Err())
		return 0, scanner.Err()
	}
	return wordCount, nil
}

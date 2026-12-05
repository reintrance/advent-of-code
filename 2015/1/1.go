package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	content, err := os.ReadFile("1-input.txt")
	if err != nil {
		log.Fatal(err)
	}

	floor := 0

	for i := 0; i < len(content); i++ {
		if string(content[i]) == "(" {
			floor++
		}
		if string(content[i]) == ")" {
			floor--
		}
	}

	fmt.Println(floor)
}

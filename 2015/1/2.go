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
	basementEnteredAt := 0

	for i := 0; i < len(content); i++ {
		if string(content[i]) == "(" {
			floor++
		}
		if string(content[i]) == ")" {
			floor--
			if floor == -1 {
				basementEnteredAt = i + 1
				break
			}
		}
	}

	fmt.Println(basementEnteredAt)
}

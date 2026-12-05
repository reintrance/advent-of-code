package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	visitedHouses := make(map[string]int)
	x := 0
	y := 0

	visitedHouses["00"] = 1

	content, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	for i := 0; i < len(content); i++ {
		switch content[i] {
		case '^':
			y++
		case '>':
			x++
		case 'v':
			y--
		case '<':
			x--
		}

		house := fmt.Sprintf("%d%d", x, y)
		val, ok := visitedHouses[house]
		if ok {
			visitedHouses[house] = val + 1
		} else {
			visitedHouses[house] = 1
		}
	}

	fmt.Println(len(visitedHouses))
}

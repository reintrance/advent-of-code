package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	scanner := bufio.NewReader(file)

	if err != nil {
		log.Fatal(err)
	}

	total := int(0)

	for {
		line, err := scanner.ReadString('\n')

		if err == io.EOF {
			if len(line) > 0 {
				total += calculatePiece(line)
			}
			break
		}

		total += calculatePiece(line)
	}

	fmt.Println(total)
}

func calculatePiece(dimensionsStr string) int {
	l, w, h := parseDimensions(dimensionsStr)

	lw := l * w
	wh := w * h
	hl := h * l

	val := 2*lw + 2*wh + 2*hl + min(lw, wh, hl)

	return val
}

func parseDimensions(dimensionsStr string) (int, int, int) {
	str := strings.Trim(dimensionsStr, "\n")
	parts := strings.Split(str, "x")

	if len(parts) != 3 {
		log.Fatal(fmt.Printf("There's invalid entry in the data: %v\n", str))
	}

	var values [3]int
	for i := 0; i < 3; i++ {
		val, err := strconv.Atoi(parts[i])
		if err != nil {
			log.Fatal(err)
			break
		}
		values[i] = int(val)
	}

	return values[0], values[1], values[2]
}

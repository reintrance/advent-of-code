package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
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

	totalWrap := uint(0)
	totalRibon := uint(0)

	for {
		line, err := scanner.ReadString('\n')

		if err == io.EOF {
			if len(line) > 0 {
				wrap, ribon := calculatePiece(line)
				totalWrap += wrap
				totalRibon += ribon
			}
			break
		}

		wrap, ribon := calculatePiece(line)
		totalWrap += wrap
		totalRibon += ribon
	}

	fmt.Println(totalRibon)
}

func calculatePiece(dimensionsStr string) (uint, uint) {
	l, w, h := parseDimensions(dimensionsStr)

	lw := l * w
	wh := w * h
	hl := h * l

	sides := []uint{l, w, h}
	slices.Sort(sides)

	wrap := 2*lw + 2*wh + 2*hl + min(lw, wh, hl)
	ribbon := 2*sides[0] + 2*sides[1] + l*w*h

	return wrap, ribbon
}

func parseDimensions(dimensionsStr string) (uint, uint, uint) {
	str := strings.Trim(dimensionsStr, "\n")
	parts := strings.Split(str, "x")

	if len(parts) != 3 {
		log.Fatal(fmt.Printf("There's inwrapid entry in the data: %v\n", str))
	}

	var values [3]uint
	for i := 0; i < 3; i++ {
		val, err := strconv.Atoi(parts[i])
		if err != nil {
			log.Fatal(err)
			break
		}
		values[i] = uint(val)
	}

	return values[0], values[1], values[2]
}

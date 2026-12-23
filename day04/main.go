// Command day04 solves Advent of Code 2026, day 4.
// https://adventofcode.com/2026/day/4
//
// Usage: go run ./day04 < day04/input.txt
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Part 1:", part1(string(input)))
	fmt.Println("Part 2:", part2(string(input)))
}

func part1(input string) int {
	total := 0
	for _, barcode := range parseBarcodeList(input) {
		total += shortestPatternLength(barcode)
	}
	return total
}

func part2(input string) int {
	return shortestPatternLength(slices.Concat(parseBarcodeList(input)...))
}

// parseBarcodeList validates an input string and returns one []byte per line,
// representing each barcode pattern.
func parseBarcodeList(input string) [][]byte {
	var list [][]byte
	const legalCodes = "?roygbv"
	for line := range strings.Lines(input) {
		barcode := []byte(strings.TrimSpace(line))
		for _, b := range barcode {
			if strings.IndexByte(legalCodes, b) < 0 {
				panic(fmt.Sprintf("invalid barcode character %q", b))
			}
		}
		list = append(list, barcode)
	}
	return list
}

// shortestPatternLength returns the length of the shortest pattern that can be
// tiled to reproduce the known parts of the given barcode.
func shortestPatternLength(barcode []byte) int {
	// Try each tile length from 1 to the length of the barcode. Attempt to place
	// the known colours into their corresponding locations on the tile, moving up
	// a size whenever a clash occurs.
nextLength:
	for length := 1; length < len(barcode); length++ {
		pattern := make([]byte, length)
		for i, b := range barcode {
			if b == '?' {
				continue
			}
			if pattern[i%length] != 0 && pattern[i%length] != b {
				continue nextLength
			}
			pattern[i%length] = b
		}
		return length
	}
	return len(barcode)
}

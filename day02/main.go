// Command day02 solves Advent of Code 2026, day 2.
// https://adventofcode.com/2026/day/2
//
// Usage: go run ./day02 < day02/input.txt
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

const sequence = "roygbv"

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Part 1:", part1(string(input)))
	fmt.Println("Part 2:", part2(string(input)))
}

func part1(input string) int {
	return distance(validateInput(input))
}

func part2(input string) int {
	sorted := validateInput(input)

	// The longest step possible is six, between two stops of the same colour.
	// After that, the next best option is one colour backwards in the sequence.
	// Therefore we can use a greedy solution, taking all the red steps first,
	// then switching to violet, and so on.
	const greedyOrder = "rvbgyo"

	slices.SortFunc(sorted, func(a, b byte) int {
		return strings.IndexByte(greedyOrder, a) - strings.IndexByte(greedyOrder, b)
	})
	return distance(sorted)
}

// validateInput converts the program to a byte slice, and ensures that each
// byte is a valid command.
func validateInput(input string) []byte {
	bs := []byte(strings.TrimSpace(input))
	for _, c := range bs {
		if strings.IndexByte(sequence, c) < 0 {
			panic(fmt.Sprintf("unknown instruction %q", c))
		}
	}
	return bs
}

// distance returns the distance the robot travels for the given program.
func distance(program []byte) int {
	d, p := 0, 0
	const seqLen = len(sequence)
	for _, c := range program {
		// Calculate the distance to the new position, accounting for wrapping.
		newP := strings.IndexByte(sequence, c)
		d += (newP-p+seqLen-1)%seqLen + 1
		p = newP
	}
	return d
}

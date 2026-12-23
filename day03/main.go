// Command day03 solves Advent of Code 2026, day 3.
// https://adventofcode.com/2026/day/3
//
// Usage: go run ./day03 < day03/input.txt
package main

import (
	"fmt"
	"io"
	"log"
	"os"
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
	return countSquares(parseMap(input), false)
}

func part2(input string) int {
	return countSquares(parseMap(input), true)
}

// parseMap checks that the input map is valid and returns a 2D bool slice,
// with true indicating trees.
func parseMap(input string) [][]bool {
	var grid [][]bool
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			break
		}

		var row []bool
		for _, r := range line {
			if r != '#' && r != '.' {
				panic(fmt.Sprintf("unexpected character %q in map", r))
			}
			row = append(row, r == '#')
		}
		grid = append(grid, row)
	}

	// Check that the map is complete
	if len(grid) == 0 {
		panic("empty map")
	}
	for _, row := range grid {
		if len(row) != len(grid[0]) {
			panic(fmt.Sprintf("map rows must all be the same length, %d != %d",
				len(row), len(grid[0])))
		}
	}

	return grid
}

// countSquares counts the number of squares formed by groupings of four trees.
// If allowRotation is true, non grid-aligned squares are also counted.
func countSquares(grid [][]bool, allowRotation bool) int {
	h, w := len(grid), len(grid[0])
	squares := 0
	for s := 2; s <= min(h, w); s++ {
		offsets := 1
		if allowRotation {
			offsets = s - 1
		}

		// Every square whose corners sit on grid points fits exactly inside an
		// axis-aligned bounding square. If that bounding square has sides spanning
		// s cells, each corner of the tilted square sits offset cells along one
		// edge of the bounding square, going clockwise, with 0 ≤ offset ≤ s-2.
		// When offset = 0 you get the axis-aligned square.
		for y := range h - s + 1 {
			for x := range w - s + 1 {
				for offset := range offsets {
					if grid[y][x+offset] && grid[y+offset][x+s-1] &&
						grid[y+s-1-offset][x] && grid[y+s-1][x+s-1-offset] {
						squares++
					}
				}
			}
		}
	}
	return squares
}

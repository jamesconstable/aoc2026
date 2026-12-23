// Command day01 solves Advent of Code 2026, day 1.
// https://adventofcode.com/2026/day/1
//
// Usage: go run ./day01 < day01/input.txt
package main

import (
	"cmp"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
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
	nums := parseInput(input)
	counts := count(nums)
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(b, a))
	})
	return product(keys[:3])
}

func part2(input string) int {
	nums := parseInput(input)
	counts := count(nums)
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[a], counts[b]), cmp.Compare(a, b))
	})
	return product(keys[:3])
}

// parseInput parses a newline-separated string of numbers into a slice of ints.
func parseInput(input string) []int {
	lines := strings.Fields(input)
	nums := make([]int, 0, len(lines))

	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		nums = append(nums, n)
	}
	return nums
}

// count takes a slice of items, and returns an item->count mapping.
func count[T comparable](ns []T) map[T]int {
	counts := make(map[T]int)
	for _, n := range ns {
		counts[n]++
	}
	return counts
}

// product takes a slice of ints and returns their product
func product(nums []int) int {
	p := 1
	for _, n := range nums {
		p *= n
	}
	return p
}

// Command day05 solves Advent of Code 2026, day 5.
// https://adventofcode.com/2026/day/5
//
// Usage: go run ./day05 < day05/input.txt
package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"os"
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
	return sumKeys(reachable(parseInput(input), 3, math.MaxInt))
}

func part2(input string) int {
	return sumKeys(reachable(parseInput(input), math.MaxInt, 9999))
}

type button func(int) int

// parseInput takes a puzzle input and returns a slice of the available buttons.
func parseInput(input string) []button {
	var buttons []button
	for field := range strings.FieldsSeq(input) {
		l := len(field)
		if l < 3 || field[0] != '[' || field[l-1] != ']' {
			panic(fmt.Sprintf("malformed button %q", field))
		}
		buttons = append(buttons, parseButton(field[1:l-1]))
	}
	return buttons
}

// parseButton reads a button label and returns a function that implements the
// button's behaviour.
func parseButton(label string) button {
	switch {
	case strings.HasPrefix(label, "*"):
		a := atoi(label[1:])
		return func(n int) int { return n * a }
	case strings.HasPrefix(label, "/"):
		a := atoi(label[1:])
		return func(n int) int { return n / a }
	case strings.Contains(label, "->"):
		from, to, _ := strings.Cut(label, "->")
		_, _ = atoi(from), atoi(to) // Check that from and to are valid ints
		return func(n int) int {
			return atoi(strings.ReplaceAll(strconv.Itoa(n), from, to))
		}
	case label == "oct":
		return func(n int) int { return atoi(strconv.FormatInt(int64(n), 8)) }
	case label == "bksp":
		return func(n int) int { return n / 10 }
	default:
		_ = atoi(label) // Check that label is a valid int
		return func(n int) int { return atoi(strconv.Itoa(n) + label) }
	}
}

// state holds reachable results with the number of presses required.
type state struct {
	result  int
	presses int
}

// reachable runs a breadth-first search on button operations, to a depth of
// maxPresses, with no step's result exceeding maxValue.
func reachable(buttons []button, maxPresses int, maxValue int) map[int]struct{} {
	queue := []state{{result: 0, presses: 0}}
	seen := make(map[int]struct{})
	for len(queue) > 0 {
		st := queue[0]
		queue = queue[1:]

		if st.presses == maxPresses {
			continue
		}
		for _, b := range buttons {
			r := state{result: b(st.result), presses: st.presses + 1}
			if _, ok := seen[r.result]; ok || r.result > maxValue {
				continue
			}
			seen[r.result] = struct{}{}
			queue = append(queue, r)
		}
	}
	return seen
}

// atoi parses a string into an int, panicking if it isn't a valid number.
func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

// sumKeys sums over the int keys of a map.
func sumKeys[T any](m map[int]T) int {
	sum := 0
	for v := range m {
		sum += v
	}
	return sum
}

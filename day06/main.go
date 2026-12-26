// Command day06 solves Advent of Code 2026, day 6.
// https://adventofcode.com/2026/day/6
//
// Usage: go run ./day06 < day06/input.txt
package main

import (
	"fmt"
	"io"
	"log"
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
	return findCentre(parseManual(input))
}

func part2(input string) int {
	fixed1 := coord{11, 20} // coord{47, 30}
	fixed2 := coord{10, 22} // coord{29, 59}
	fixed3 := coord{12, 20} // coord{56, 35}
	graph := parseManual(input)
	coordMap := assignCoordinates(graph)
	c1, c2, c3, c2026 := coordMap[1], coordMap[2], coordMap[3], coordMap[7] // coordMap[2026]

	// There are only 8 different orientations for the grid to be in, so we can
	// just try them all
	for _, fn1 := range []coordFn{id, swapAxes} {
		for _, fn2 := range []coordFn{id, flipX} {
			for _, fn3 := range []coordFn{id, flipY} {
				t1, t2, t3 := fn1(fn2(fn3(c1))), fn1(fn2(fn3(c2))), fn1(fn2(fn3(c3)))
				shift := coord{fixed1.x - t1.x, fixed1.y - t1.y}
				if (coord{t2.x + shift.x, t2.y + shift.y} == fixed2) &&
					(coord{t3.x + shift.x, t3.y + shift.y} == fixed3) {
					t2026 := fn1(fn2(fn3(c2026)))
					fmt.Println(coord{t2026.x + shift.x, t2026.y + shift.y})
				}
			}
		}
	}
	return 0
}

type coordFn func(coord) coord

var id = func(c coord) coord { return c }
var swapAxes = func(c coord) coord { return coord{c.y, c.x} }
var flipX = func(c coord) coord { return coord{-c.x, c.y} }
var flipY = func(c coord) coord { return coord{c.x, -c.y} }

func parseManual(input string) map[int][]int {
	graph := make(map[int][]int)
	for line := range strings.Lines(input) {
		fromStr, tail, _ := strings.Cut(strings.TrimSpace(line), "-")
		toStrs := strings.Split(tail, ",")
		from := atoi(fromStr)
		for _, toStr := range toStrs {
			to := atoi(toStr)
			graph[from] = append(graph[from], to)
			graph[to] = append(graph[to], from)
		}
	}
	return graph
}

func findCentre(graph map[int][]int) int {
	border := make(map[int]struct{})
	for start, ends := range graph {
		if len(ends) < 4 {
			border[start] = struct{}{}
		}
	}
	for len(border) > 1 {
		nextBorder := make(map[int]struct{})
		for node := range border {
			for _, neighbour := range graph[node] {
				graph[neighbour] = slices.DeleteFunc(graph[neighbour],
					func(n int) bool { return n == node },
				)
				if _, ok := border[neighbour]; !ok {
					nextBorder[neighbour] = struct{}{}
				}
			}
			graph[node] = []int{}
		}
		border = nextBorder
	}
	for light := range border {
		return light
	}
	panic("can't happen")
}

type coord struct {
	x, y int
}

func assignCoordinates(graph map[int][]int) map[int]coord {
	// Find a corner to start indexing from
	var origin int
	for start, ends := range graph {
		if len(ends) == 2 {
			origin = start
			break
		}
	}

	// Conduct a breadth-first search outwards from the corner, recording
	// coordinates for each node in coordMap.
	coordMap := map[int]coord{origin: {0, 0}}
	seen := map[int]struct{}{origin: {}}
	frontier := map[int][]coord{
		graph[origin][0]: {{0, 0}},
		graph[origin][1]: {{0, 0}},
	}
	selectedAxis := false
	for len(frontier) > 0 {
		nextFrontier := make(map[int][]coord)
		for node, incoming := range frontier {
			seen[node] = struct{}{}
			var c coord
			if len(incoming) == 1 {
				// This is a border node on the x- or y-axis
				c = coord{incoming[0].x, incoming[0].y}
				switch {
				case c.x == 0 && c.y == 0 && !selectedAxis:
					// Arbitrarily make the first edge we encounter the x-axis
					c.x = 1
					selectedAxis = true
				case c.x == 0 && c.y == 0:
					c.y = 1
				case c.x != 0:
					c.x++ // Continue in the x direction
				default:
					c.y++ // Continue in the y direction
				}
			} else {
				c = coord{
					max(incoming[0].x, incoming[1].x),
					max(incoming[0].y, incoming[1].y),
				}
			}
			coordMap[node] = c

			// Add our neighbours to the frontier
			for _, neighbour := range graph[node] {
				if _, ok := seen[neighbour]; !ok {
					nextFrontier[neighbour] = append(nextFrontier[neighbour], c)
				}
			}
		}
		frontier = nextFrontier
	}
	return coordMap
}

func atoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return v
}

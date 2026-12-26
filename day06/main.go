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
	fmt.Println("Part 2:", part2(string(input), puzzleAlignment))
}

func part1(input string) int {
	return findCentre(parseManual(input))
}

// alignment describes where to pin lights 1, 2 and 3, and which light to locate
// for output. The puzzle uses different values for the example and the
// user-specific input.
type alignment struct {
	anchors [3]coord // Positions of lights 1, 2 and 3
	target  int
}

var puzzleAlignment = alignment{
	anchors: [3]coord{{47, 30}, {29, 59}, {56, 35}},
	target:  2026,
}

func part2(input string, a alignment) coord {
	coordMap := assignCoordinates(parseManual(input))
	c1, c2, c3, ct := coordMap[1], coordMap[2], coordMap[3], coordMap[a.target]

	// There are only 8 different orientations for the grid to be in, so we can
	// just try them all.
	for _, fn1 := range []coordFn{identity, swapAxes} {
		for _, fn2 := range []coordFn{identity, flipX} {
			for _, fn3 := range []coordFn{identity, flipY} {
				orient := func(c coord) coord { return fn1(fn2(fn3(c))) }
				t1, t2, t3 := orient(c1), orient(c2), orient(c3)
				shift := coord{a.anchors[0].x - t1.x, a.anchors[0].y - t1.y}
				if t2.add(shift) == a.anchors[1] && t3.add(shift) == a.anchors[2] {
					tt := orient(ct)
					return coord{tt.x + shift.x, tt.y + shift.y}
				}
			}
		}
	}
	panic("no orientation fits the anchors")
}

type coordFn func(coord) coord

func identity(c coord) coord { return c }
func swapAxes(c coord) coord { return coord{c.y, c.x} }
func flipX(c coord) coord    { return coord{-c.x, c.y} }
func flipY(c coord) coord    { return coord{c.x, -c.y} }

// parseManual reads the airfield lighting instruction manual and returns a
// bidirectional adjacency list representing the grid connections.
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

// findCentre returns the ID of the centremost light in the square grid
// represented by graph. Works by eroding the grid layer by layer, until just a
// single light remains. The input graph is consumed in the process.
func findCentre(graph map[int][]int) int {
	border := make(map[int]struct{})
	for start, ends := range graph {
		if len(ends) < 4 {
			// This is an edge or corner piece
			border[start] = struct{}{}
		}
	}
	for len(border) > 1 {
		nextBorder := make(map[int]struct{})
		for node := range border {
			// Unlink neighbours, recording them as part of the next layer's border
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
	panic("findCentre called on grid with no single centre")
}

// coord represents a single (x, y) coordinate.
type coord struct {
	x, y int
}

// add adds two coordinates.
func (c coord) add(other coord) coord {
	return coord{c.x + other.x, c.y + other.y}
}

// String formats c in the puzzle's expected output format, e.g. "12,22".
func (c coord) String() string {
	return fmt.Sprintf("%d,%d", c.x, c.y)
}

// assignCoordinates traverses graph, producing a complete mapping from node IDs
// to (x, y) coordinates. Origin and orientation are chosen arbitrarily.
func assignCoordinates(graph map[int][]int) map[int]coord {
	// Find a corner to start indexing from
	var origin int
	for start, ends := range graph {
		if len(ends) == 2 {
			origin = start
			break
		}
	}

	// Pin the corner and its two neighbours, fixing the x- and y-axes
	// arbitrarily.
	x, y := graph[origin][0], graph[origin][1]
	coordMap := map[int]coord{origin: {0, 0}, x: {1, 0}, y: {0, 1}}
	frontier := []int{x, y}

	// Conduct a breadth-first search outwards, recording coordinates for each
	// node in coordMap.
	for len(frontier) > 0 {
		incoming := make(map[int][]coord)
		for _, node := range frontier {
			for _, neighbour := range graph[node] {
				if _, ok := coordMap[neighbour]; !ok {
					incoming[neighbour] = append(incoming[neighbour], coordMap[node])
				}
			}
		}
		frontier = frontier[:0]
		for node, from := range incoming {
			c := from[0]
			switch {
			case len(from) == 2:
				// Interior light: reached from (x-1, y) and (x, y-1)
				c = coord{max(from[0].x, from[1].x), max(from[0].y, from[1].y)}
			case c.y == 0:
				c.x++ // Continue along the x-axis
			default:
				c.y++ // Continue along the y-axis
			}
			coordMap[node] = c
			frontier = append(frontier, node)
		}
	}
	return coordMap
}

// atoi parses a string into an int, panicking if it isn't a valid number.
func atoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return v
}

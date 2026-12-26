package main

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name string
		file string
		want int
	}{
		{"example", "testdata/example.txt", 6},
		{"input", "input.txt", 246},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(readInput(t, tt.file)); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	example := alignment{
		anchors: [3]coord{{11, 20}, {10, 22}, {12, 20}},
		target:  7,
	}
	tests := []struct {
		name  string
		file  string
		align alignment
		want  coord
	}{
		{"example", "testdata/example.txt", example, coord{12, 22}},
		{"input", "input.txt", puzzleAlignment, coord{46, 38}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(readInput(t, tt.file), tt.align); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Run with: go test -bench=. ./day06
func BenchmarkPart1(b *testing.B) {
	input := readInput(b, "input.txt")
	for b.Loop() {
		part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	input := readInput(b, "input.txt")
	for b.Loop() {
		part2(input, puzzleAlignment)
	}
}

// readInput returns the contents of path, skipping the test if it doesn't
// exist (puzzle inputs aren't committed, so CI won't have them).
func readInput(tb testing.TB, path string) string {
	tb.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		tb.Skipf("%s not found", path)
	}
	if err != nil {
		tb.Fatal(err)
	}
	return string(data)
}

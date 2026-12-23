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
		{"example1", "testdata/example1.txt", 1},
		{"example2", "testdata/example2.txt", 1},
		{"example3", "testdata/example3.txt", 1},
		{"example4", "testdata/example4.txt", 1},
		{"example5", "testdata/example5.txt", 2},
		{"example6", "testdata/example6.txt", 2},
		{"example7", "testdata/example7.txt", 2},
		{"example8", "testdata/example8.txt", 2},
		{"example9", "testdata/example9.txt", 5},
		{"example10", "testdata/example10.txt", 30},
		{"input", "input.txt", 285},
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
	tests := []struct {
		name string
		file string
		want int
	}{
		{"example1", "testdata/example1.txt", 1},
		{"example11", "testdata/example11.txt", 1},
		{"example12", "testdata/example12.txt", 1},
		{"example13", "testdata/example13.txt", 1},
		{"example14", "testdata/example14.txt", 6},
		{"example15", "testdata/example15.txt", 6},
		{"example16", "testdata/example16.txt", 5},
		{"example17", "testdata/example17.txt", 196},
		{"input", "input.txt", 912},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(readInput(t, tt.file)); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Run with: go test -bench=. ./day03
func BenchmarkPart1(b *testing.B) {
	input := readInput(b, "input.txt")
	for b.Loop() {
		part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	input := readInput(b, "input.txt")
	for b.Loop() {
		part2(input)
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

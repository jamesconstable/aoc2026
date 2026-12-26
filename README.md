# Advent of Code 2026

A set of Go solvers for the [2026 Advent of Code](https://adventofcode.com/2026).
This was an educational activity, after I'd spent a year ~~writing~~ vibe coding
Go professionally, and realised that I didn't even know basic syntax.

## Layout

```
cmd/newday/       scaffolds a new day and downloads its input
dayNN/
  main.go         part1 and part2, plus a main that reads the input from stdin
  main_test.go    table-driven tests against the examples and benchmarks
  testdata/       example inputs from the puzzle text (committed)
  input.txt       puzzle input (git-ignored, as requested by the AoC author)
```

Each day is a standalone `main` package.

## Workflow

```sh
export AOC_SESSION=...           # optional: "session" cookie from adventofcode.com
go run ./cmd/newday -day 1       # create day01/ and download its input

# Paste the puzzle's example input into day01/testdata/example.txt and set its
# expected answer in main_test.go, then:
go test ./day01                  # run the tests
go run ./day01 < day01/input.txt # solve for user input
go test -bench=. ./day01         # time the solution against user input
```

To get the session cookie, sign in to adventofcode.com, open developer tools and
copy the value of the `session` cookie. It lasts about a month.

### When a puzzle doesn't fit the template

(Looking at you, Day 6 Part 2 👀)

The template assumes an `int` answer and single input, but day packages are
independent so a day's files can be adjusted as needed:

- **Non-numeric answers:** return whatever comparable type works. Structs can
  define a `String()` method to manage how `main` and failure messages print it.
- **Additional settings beyond the input** (e.g. values that differ between
  the example and the real puzzle): add an extra argument to `part1`/`part2`,
  keep the real values in a package-level `var` for `main` and the benchmarks,
  and add a field to the test table so each case supplies its own.

## Checks

```sh
gofmt -l .         # list badly formatted files
gofmt -w .         # fix badly formatted files
go vet ./...
golangci-lint run  # configured in .golangci.yml; add --fix to apply autofixes
```

CI runs `go vet`, `go test -race` and golangci-lint on every push.

# aoc2026

My Go solutions to [Advent of Code 2026](https://adventofcode.com/2026).

## Layout

```
cmd/newday/       scaffolds a new day (and downloads its input)
dayNN/
  main.go         part1 and part2, plus a main that reads the input from stdin
  main_test.go    table-driven tests against the examples and benchmarks
  testdata/       example inputs from the puzzle text (committed)
  input.txt       your puzzle input (git-ignored, as the AoC author asks)
```

Each day is a standalone `main` package, so days don't depend on each other.

## Workflow

```sh
export AOC_SESSION=...           # optional: the "session" cookie from adventofcode.com
go run ./cmd/newday -day 1       # create day01/ and download its input

# paste the puzzle's example into day01/testdata/example.txt and set its
# expected answer in main_test.go, then:
go test ./day01                  # run the tests
go run ./day01 < day01/input.txt # solve for your input
go test -bench=. ./day01         # time the solution against your input
```

To get the session cookie, sign in to adventofcode.com, open your browser's
developer tools and copy the value of the `session` cookie. It lasts about a
month.

## Checks

```sh
gofmt -l .            # list badly formatted files (your editor should run gopls/gofmt on save)
go vet ./...
golangci-lint run     # configured in .golangci.yml; add --fix to apply autofixes
```

CI runs `go vet`, `go test -race` and golangci-lint on every push.

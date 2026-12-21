// Command newday scaffolds a solution package for one Advent of Code day and,
// if AOC_SESSION is set, downloads that day's puzzle input.
//
// Usage (from the repository root):
//
//	go run ./cmd/newday          # today's puzzle, during December
//	go run ./cmd/newday -day 7
//
// Existing files are never overwritten, so it's safe to re-run, e.g. to fetch
// an input after setting AOC_SESSION.
package main

import (
	"bytes"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

const (
	year = 2026
	// Since 2025, Advent of Code runs for 12 days rather than 25.
	lastDay = 12
	// Identifies this tool to the AoC server, per its automation guidelines.
	userAgent = "github.com/jamesconstable/aoc2026/cmd/newday"
)

// Puzzles unlock at midnight US Eastern time.
var unlockZone = time.FixedZone("UTC-5", -5*60*60)

//go:embed template/*.tmpl
var templates embed.FS

func main() {
	log.SetFlags(0)
	log.SetPrefix("newday: ")

	day := flag.Int("day", defaultDay(), "puzzle day to scaffold")
	flag.Parse()
	if *day == 0 {
		log.Fatal("no puzzle today; pass -day N")
	}
	if *day < 1 || *day > lastDay {
		log.Fatalf("-day must be between 1 and %d (got %d)", lastDay, *day)
	}
	if _, err := os.Stat("go.mod"); err != nil {
		log.Fatal("run this from the repository root")
	}

	dir := fmt.Sprintf("day%02d", *day)
	if err := scaffold(dir, *day); err != nil {
		log.Fatal(err)
	}
	if err := fetchInput(filepath.Join(dir, "input.txt"), *day); err != nil {
		log.Fatal(err)
	}
}

// defaultDay returns today's puzzle day while the event is running, otherwise 0.
func defaultDay() int {
	now := time.Now().In(unlockZone)
	if now.Year() == year && now.Month() == time.December && now.Day() <= lastDay {
		return now.Day()
	}
	return 0
}

func scaffold(dir string, day int) error {
	data := struct {
		Year, Day int
		Pad       string
	}{year, day, fmt.Sprintf("%02d", day)}

	files := map[string]string{
		"main.go.tmpl":      "main.go",
		"main_test.go.tmpl": "main_test.go",
	}
	for tmplName, outName := range files {
		tmpl, err := template.ParseFS(templates, "template/"+tmplName)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return err
		}
		if err := writeNew(filepath.Join(dir, outName), buf.Bytes()); err != nil {
			return err
		}
	}
	return writeNew(filepath.Join(dir, "testdata", "example.txt"), nil)
}

// writeNew creates path with the given contents, leaving any existing file alone.
func writeNew(path string, contents []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		log.Printf("%s exists, skipping", path)
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := f.Write(contents); err != nil {
		f.Close()
		return err
	}
	log.Printf("created %s", path)
	return f.Close()
}

func fetchInput(path string, day int) error {
	if _, err := os.Stat(path); err == nil {
		log.Printf("%s exists, skipping download", path)
		return nil
	}
	session := strings.TrimSpace(os.Getenv("AOC_SESSION"))
	if session == "" {
		log.Print("AOC_SESSION not set, skipping input download")
		return nil
	}
	unlock := time.Date(year, time.December, day, 0, 0, 0, 0, unlockZone)
	if wait := time.Until(unlock); wait > 0 {
		log.Printf("day %d unlocks in %s, skipping input download", day, wait.Round(time.Second))
		return nil
	}

	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	req, err := http.NewRequest(http.MethodGet, url, http.NoBody)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.AddCookie(&http.Cookie{Name: "session", Value: session})

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// AoC answers an invalid or expired session with a 400 or 500.
		return fmt.Errorf("fetching %s: %s (is AOC_SESSION current?)", url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return err
	}
	log.Printf("downloaded %s", path)
	return nil
}

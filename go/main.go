package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"aoc2026/internal/day01"
	"aoc2026/internal/day02"
	"aoc2026/internal/day03"
	"aoc2026/internal/day04"
)

type solver func(string) (string, error)

var solvers = map[string]solver{
	"1-1": day01.Part1,
	"1-2": day01.Part2,
	"2-1": day02.Part1,
	"2-2": day02.Part2,
	"3-1": day03.Part1,
	"3-2": day03.Part2,
	"4-1": day04.Part1,
	"4-2": day04.Part2,
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 3 {
		return errors.New("usage: aoc2026 <day> <part> <input-file>")
	}

	day, part, path := args[0], args[1], args[2]

	solve, ok := solvers[day+"-"+part]
	if !ok {
		return fmt.Errorf("could not find solver for day %s part %s", day, part)
	}

	rawInput, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	input := strings.TrimRight(strings.ReplaceAll(string(rawInput), "\r\n", "\n"), "\n")
	result, err := solve(input)
	if err != nil {
		return fmt.Errorf("run day %s part %s: %w", day, part, err)
	}

	fmt.Println(result)
	return nil
}

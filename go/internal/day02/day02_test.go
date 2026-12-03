package day02_test

import (
	"testing"

	"aoc2026/internal/day02"
)

func TestPart1(t *testing.T) {
	input := "obbvb"

	got, err := day02.Part1(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := "16"
	if got != want {
		t.Fatalf("got: %q; want: %q", got, want)
	}
}

func TestPart2(t *testing.T) {
	input := "rybryb"

	got, err := day02.Part2(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := "32"
	if got != want {
		t.Fatalf("got: %q; want: %q", got, want)
	}
}

package day01_test

import (
	"testing"

	"aoc2026/internal/day01"
)

func TestPart1(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	got, err := day01.Part1(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := "186276"
	if got != want {
		t.Fatalf("got: %q; want: %q", got, want)
	}
}

func TestPart2(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	got, err := day01.Part2(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := "193050"
	if got != want {
		t.Fatalf("got: %q; want: %q", got, want)
	}
}

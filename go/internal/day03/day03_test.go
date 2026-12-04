package day03_test

import (
	"fmt"
	"testing"

	"aoc2026/internal/day03"
)

func TestPart1(t *testing.T) {
	testCases := []struct {
		input string
		want  string
	}{
		{
			input: `#...#
.....
.....
.....
#...#`,
			want: "1",
		},
		{
			input: `.#..#
.....
.....
.#..#
.....`,
			want: "1",
		},
		{
			input: `.....
.....
.##..
.##..
.....`,
			want: "1",
		},
		{
			input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			want: "1",
		},
		{
			input: `#.#.#
.....
#.#.#
.....
#.#.#`,
			want: "5",
		},
		{
			input: `#####
#####
#####
#####
#####`,
			want: "30",
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("day03 part 1 input should return %s (#%d)", tc.want, i), func(t *testing.T) {
			got, err := day03.Part1(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tc.want {
				t.Fatalf("got: %q; want: %q", got, tc.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	testCases := []struct {
		input string
		want  string
	}{
		{
			input: `#...#
.....
.....
.....
#...#`,
			want: "1",
		},
		{
			input: `.#...
....#
.....
#....
...#.`,
			want: "1",
		},
		{
			input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			want: "6",
		},
		{
			input: `#######
#######
#######
#######
#######
#######
#######`,
			want: "196",
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("day03 part 2 input should return %s (#%d)", tc.want, i), func(t *testing.T) {
			got, err := day03.Part2(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tc.want {
				t.Fatalf("got: %q; want: %q", got, tc.want)
			}
		})
	}
}

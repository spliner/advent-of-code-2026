package day02

import (
	"strconv"
	"unicode/utf8"
)

var waypoints = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func Part1(input string) (string, error) {
	from := 'r'
	sum := 0
	for _, to := range input {
		d := distance(from, to)
		sum += d

		from = to
	}

	return strconv.Itoa(sum), nil
}

func distance(from, to rune) int {
	if from == to {
		return len(waypoints)
	}

	fromIdx := waypoints[from]
	toIdx := waypoints[to]

	if fromIdx < toIdx {
		return toIdx - fromIdx
	}

	return len(waypoints) - fromIdx + toIdx
}

func Part2(input string) (string, error) {
	instructions := make(map[rune]int)
	for _, r := range input {
		instructions[r]++
	}

	from := 'r'
	sum := 0
	for range utf8.RuneCountInString(input) {
		maxD := 0
		dest := '\x00'
		for to := range instructions {
			d := distance(from, to)
			if d > maxD {
				maxD = d
				dest = to
			}
		}

		instructions[dest]--
		if instructions[dest] == 0 {
			delete(instructions, dest)
		}

		from = dest
		sum += maxD
	}

	return strconv.Itoa(sum), nil
}

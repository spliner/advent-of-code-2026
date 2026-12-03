package day01

import (
	"strconv"
	"strings"
)

type predicate func(int, int) bool

func Part1(input string) (string, error) {
	p := func(a, b int) bool {
		return a > b
	}
	return run(input, p), nil
}

func run(input string, p predicate) string {
	freqs := make(map[string]int)
	for line := range strings.FieldsSeq(input) {
		freqs[line]++
	}

	mostFreq := make([]string, 3)

	for k, v := range freqs {
		for i, id := range mostFreq {
			f, ok := freqs[id]
			if !ok || p(v, f) {
				j := len(mostFreq) - 1
				for j > i {
					mostFreq[j] = mostFreq[j-1]
					j--
				}
				mostFreq[i] = k
				break
			}
		}
	}

	result := 1
	for _, v := range mostFreq {
		i, _ := strconv.Atoi(v)
		result *= i
	}

	return strconv.Itoa(result)
}

func Part2(input string) (string, error) {
	p := func(a, b int) bool {
		return a < b
	}
	return run(input, p), nil
}

package day03

import (
	"strconv"
	"strings"
)

type Point struct {
	X int
	Y int
}

func Part1(input string) (string, error) {
	trees := make(map[Point]struct{})
	lines := strings.Split(input, "\n")
	for y, line := range lines {
		for x, r := range line {
			if r == '#' {
				curr := Point{X: x, Y: y}
				trees[curr] = struct{}{}
			}
		}
	}

	count := 0
	height := len(lines)
	width := len(lines[0])
	for pos := range trees {
		size := 0
		for {
			size++

			topRight := Point{X: pos.X + size, Y: pos.Y}
			if topRight.X > width-1 {
				break
			}
			if _, ok := trees[topRight]; !ok {
				continue
			}

			bottomLeft := Point{X: pos.X, Y: pos.Y + size}
			if bottomLeft.Y > height-1 {
				break
			}
			if _, ok := trees[bottomLeft]; !ok {
				continue
			}

			bottomRight := Point{X: pos.X + size, Y: pos.Y + size}
			if _, ok := trees[bottomRight]; !ok {
				continue
			}

			count++
		}
	}

	return strconv.Itoa(count), nil
}

func Part2(input string) (string, error) {
	trees := make(map[Point]struct{})
	for y, line := range strings.Split(input, "\n") {
		for x, r := range line {
			if r == '#' {
				p := Point{X: x, Y: y}
				trees[p] = struct{}{}
			}
		}
	}

	count := 0
	for a := range trees {
		for b := range trees {
			if a == b {
				continue
			}
			dx, dy := b.X-a.X, b.Y-a.Y
			c := Point{X: b.X - dy, Y: b.Y + dx}
			if _, ok := trees[c]; !ok {
				continue
			}

			d := Point{X: a.X - dy, Y: a.Y + dx}
			if _, ok := trees[d]; !ok {
				continue
			}
			count++
		}
	}

	return strconv.Itoa(count / 4), nil
}

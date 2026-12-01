package year_2026

import (
	"bytes"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[1] = Day1{}
}

type Day1 struct{}

func (d Day1) Part1(input []byte) string {
	return d.solve(input, func(a [1000]int) (top3 [3]int) {
		for i, v := range a {
			if a[top3[0]] < v {
				top3[0], top3[1], top3[2] = i, top3[0], top3[1]
			} else if a[top3[1]] < v {
				top3[1], top3[2] = i, top3[1]
			} else if a[top3[2]] < v {
				top3[2] = i
			}
		}
		return
	})
}

func (d Day1) Part2(input []byte) string {
	return d.solve(input, func(a [1000]int) (bot3 [3]int) {
		bot3 = [3]int{-1, -1, -1}

		for i, v := range a {
			if v == 0 {
				continue
			}

			if bot3[0] == -1 || a[bot3[0]] > v {
				bot3[0], bot3[1], bot3[2] = i, bot3[0], bot3[1]
			} else if bot3[1] == -1 || a[bot3[1]] > v {
				bot3[1], bot3[2] = i, bot3[1]
			} else if bot3[2] == -1 || a[bot3[2]] > v {
				bot3[2] = i
			}
		}
		return
	})
}

func (d Day1) solve(input []byte, f func([1000]int) [3]int) string {
	var a [1000]int

	for len(input) > 0 {
		lineEnd := bytes.IndexByte(input, '\n')
		if lineEnd == -1 {
			lineEnd = len(input)
		}

		x := optimistic.AtoiBFast(input[:lineEnd])
		a[x]++

		if lineEnd < len(input) {
			input = input[lineEnd+1:]
		} else {
			input = input[lineEnd:]
		}
	}

	selected3 := f(a)

	return strconv.Itoa(selected3[0] * selected3[1] * selected3[2])
}

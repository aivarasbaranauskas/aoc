package year_2016

import (
	"bytes"
	"math"
)

func init() {
	Solutions[6] = Day6{}
}

type Day6 struct{}

func (day Day6) Part1(input []byte) string {
	return day.solve(input, 0, func(a, b int) bool {
		return a > b
	})
}

func (day Day6) Part2(input []byte) string {
	return day.solve(input, math.MaxInt, func(a, b int) bool {
		return a < b
	})
}

func (day Day6) solve(input []byte, initN int, cmpF func(a, b int) bool) string {
	messageLength := bytes.IndexByte(input, '\n')

	freqs := make([]['z' - 'a' + 1]int, messageLength)

	for line := range bytes.Lines(input) {
		for i := range messageLength {
			freqs[i][line[i]-'a']++
		}
	}

	message := make([]byte, messageLength)

	for i := range messageLength {
		n := initN
		for c := byte('a'); c <= 'z'; c++ {
			if cmpF(freqs[i][c-'a'], n) {
				n = freqs[i][c-'a']
				message[i] = c
			}
		}
	}

	return string(message)
}

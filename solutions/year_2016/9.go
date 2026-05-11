package year_2016

import (
	"bytes"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[9] = Day9{}
}

type Day9 struct{}

func (Day9) Part1(input []byte) string {
	decompressedLen := 0
	for len(input) > 0 {
		idx := bytes.IndexByte(input, '(')
		if idx < 0 {
			decompressedLen += len(input)
			break
		}
		decompressedLen += idx
		input = input[idx+1:]

		idx = bytes.IndexByte(input, 'x')
		l := optimistic.AtoiBFast(input[:idx])
		input = input[idx+1:]

		idx = bytes.IndexByte(input, ')')
		n := optimistic.AtoiBFast(input[:idx])
		input = input[idx+1:]

		l = min(l, len(input))
		decompressedLen += l * n
		input = input[l:]
	}

	return strconv.Itoa(decompressedLen)
}

func (day Day9) Part2(input []byte) string {
	return strconv.Itoa(day.decompressedLenV2(input))
}

func (day Day9) decompressedLenV2(input []byte) int {
	decompressedLen := 0
	for len(input) > 0 {
		idx := bytes.IndexByte(input, '(')
		if idx < 0 {
			decompressedLen += len(input)
			break
		}
		decompressedLen += idx
		input = input[idx+1:]

		idx = bytes.IndexByte(input, 'x')
		l := optimistic.AtoiBFast(input[:idx])
		input = input[idx+1:]

		idx = bytes.IndexByte(input, ')')
		n := optimistic.AtoiBFast(input[:idx])
		input = input[idx+1:]

		l = min(l, len(input))
		decSectionLen := day.decompressedLenV2(input[:l])

		decompressedLen += decSectionLen * n
		input = input[l:]
	}

	return decompressedLen
}

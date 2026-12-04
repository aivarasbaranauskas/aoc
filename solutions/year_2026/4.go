package year_2026

import (
	"bytes"
	"slices"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_bytes"
)

func init() {
	Solutions[4] = &Day4{}
}

type Day4 struct {
	patternBuf []byte
}

func (d *Day4) Part1(input []byte) string {
	d.patternBuf = nil
	ct := 0

	for {
		i := bytes.IndexByte(input, '\n')
		if i == -1 {
			ct += d.findShortestPattern(input)
			break
		}
		ct += d.findShortestPattern(input[:i])
		input = input[i+1:]
	}

	return strconv.Itoa(ct)
}

func (d *Day4) Part2(input []byte) string {
	d.patternBuf = nil
	input = _bytes.RemoveInPlace(input, []byte("\n"))

	return strconv.Itoa(d.findShortestPattern(input))
}

func (d *Day4) findShortestPattern(input []byte) int {
	if len(d.patternBuf) < len(input) {
		d.patternBuf = make([]byte, len(input))
	}

PatternSizeLoop:
	for n := 1; n <= len(input); n++ {
		copy(d.patternBuf, input[:n])
		pattern := d.patternBuf[:n]

		for chunk := range slices.Chunk(input, n) {
			for i, b := range chunk {
				if b == '?' {
					continue
				}
				if pattern[i] == '?' {
					pattern[i] = b
					continue
				}
				if pattern[i] != b {
					continue PatternSizeLoop
				}
			}
		}

		return n
	}
	panic("not found")
}

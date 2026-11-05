package year_2016

import (
	"bytes"
	"slices"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[15] = Day15{}
}

type Day15 struct{}

func (d Day15) Part1(input []byte) string {
	return d.solve(d.parse(input))
}

func (d Day15) Part2(input []byte) string {
	sizes, positions := d.parse(input)

	sizes = append(sizes, 11)
	positions = append(positions, 0)

	return d.solve(sizes, positions)
}

func (d Day15) parse(input []byte) ([]int, []int) {
	n := bytes.Count(input, []byte{'\n'}) + 1

	sizes := make([]int, n)
	positions := make([]int, n)

	for i, v := range bytes.Split(input, []byte{'\n'}) {
		sizes[i] = optimistic.AtoiBFast(v[12 : 12+bytes.IndexByte(v[12:], ' ')])
		positions[i] = optimistic.AtoiBFast(v[bytes.LastIndexByte(v, ' ')+1 : len(v)-1])
	}
	return sizes, positions
}

func (Day15) solve(sizes []int, positions []int) string {
	target := make([]int, len(sizes))
	for i, v := range sizes {
		target[i] = v - 1 - (i % v)
	}

	for t := 0; ; t++ {
		if slices.Equal(target, positions) {
			return strconv.Itoa(t)
		}
		for i := range positions {
			positions[i] = (positions[i] + 1) % sizes[i]
		}
	}
}

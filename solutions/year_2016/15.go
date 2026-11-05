package year_2016

import (
	"bytes"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_a"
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

func (d Day15) solve(sizes []int, positions []int) string {
	target := make([]int, len(sizes))
	for i, v := range sizes {
		target[i] = v - 1 - (i % v)
	}

	return strconv.Itoa(d.distance(sizes, target) - d.distance(sizes, positions))
}

func (Day15) distance(sizes []int, target []int) int {
	t, m := 0, 1
	for i := range len(sizes) {
		s := sizes[i]
		t += m * (((target[i] - t) * _a.Inverse(m, s)) % s)
		m *= s
		t = t % m
	}

	return t
}

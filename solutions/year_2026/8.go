package year_2026

import (
	"bytes"
	"math"

	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[8] = Day8{}
}

type Day8 struct{}

func (d Day8) Part1(input []byte) string {
	return d.solve(d.parse(input))
}

func (d Day8) Part2(input []byte) string {
	seed, passStart, passLength := d.parse(input)
	passStart += 100000000000000

	return d.solve(seed, passStart, passLength)
}

func (d Day8) solve(seed []byte, passStart, passLength int) string {
	pass := make([]byte, passLength)
	for i := range passLength {
		pass[i] = d.solveLetter(seed, passStart+i-1)
	}

	return string(pass)
}

func (d Day8) solveLetter(seed []byte, x int) byte {
	for x > 0 {
		xF := float64(x - len(seed))
		n := max(d.quadraticSolve(0.5, 0.5, -1*xF))
		frameSize := int(math.Floor(n)) + 1
		frameStart := len(seed) + frameSize*(frameSize-1)/2

		x = frameSize - 2 + frameSize - (x - frameStart)
		if x < len(seed) {
			return seed[x]
		}
	}

	panic("not found")
}

func (Day8) quadraticSolve(a, b, c float64) (float64, float64) {
	d := math.Sqrt(b*b - 4*a*c)
	return -b - d, -b + d
}

func (d Day8) parse(input []byte) ([]byte, int, int) {
	newline1 := bytes.IndexByte(input, '\n')
	newline2 := newline1 + 1 + bytes.IndexByte(input[newline1+1:], '\n')

	seed := input[6:newline1]
	passStart := optimistic.AtoiBFast(input[newline1+17 : newline2])
	passLength := optimistic.AtoiBFast(input[newline2+18:])

	return seed, passStart, passLength
}

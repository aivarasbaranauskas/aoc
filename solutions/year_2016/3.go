package year_2016

import (
	"bytes"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_num"
	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[3] = Day3{}
}

type Day3 struct{}

func (day Day3) Part1(input []byte) string {
	ct := 0

	for line := range bytes.Lines(input) {
		m := [3]int{
			optimistic.AtoiBFast(bytes.TrimSpace(line[:5])),
			optimistic.AtoiBFast(bytes.TrimSpace(line[5:10])),
			optimistic.AtoiBFast(bytes.TrimSpace(line[10:])),
		}
		if day.isTriangle(m) {
			ct++
		}
	}

	return strconv.Itoa(ct)
}

func (day Day3) Part2(input []byte) string {
	ct := 0

	var buf [3][3]int
	i := 0

	for line := range bytes.Lines(input) {
		buf[i] = [3]int{
			optimistic.AtoiBFast(bytes.TrimSpace(line[:5])),
			optimistic.AtoiBFast(bytes.TrimSpace(line[5:10])),
			optimistic.AtoiBFast(bytes.TrimSpace(line[10:])),
		}
		i++

		if i == 3 {
			for j := 0; j < 3; j++ {
				m := [3]int{
					buf[i-3][j],
					buf[i-2][j],
					buf[i-1][j],
				}
				if day.isTriangle(m) {
					ct++
				}
			}

			i = 0
		}
	}

	return strconv.Itoa(ct)
}

func (day Day3) isTriangle(sides [3]int) bool {
	biggest := max(sides[0], sides[1], sides[2])
	lesserTwoSum := _num.Sum(sides[:]...) - biggest
	return lesserTwoSum > biggest
}

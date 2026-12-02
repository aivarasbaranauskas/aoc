package year_2026

import (
	"fmt"
	"strconv"
)

func init() {
	Solutions[2] = Day2{}
}

type Day2 struct{}

func (d Day2) Part1(input []byte) string {
	currentI, distance := 0, 0

	for _, c := range input {
		i := d.colorByteToIndex(c)
		if currentI < i {
			distance += i - currentI
		} else {
			distance += 6 - currentI + i
		}
		currentI = i
	}

	return strconv.Itoa(distance)
}

func (d Day2) Part2(input []byte) string {
	var counts [6]int

	for _, c := range input {
		counts[d.colorByteToIndex(c)]++
	}

	currentI, distance := 0, counts[0]*6
	for i := 5; i > 0; i-- {
		if counts[i] == 0 {
			continue
		}

		distance += (counts[i] - 1) * 6

		if currentI < i {
			distance += i - currentI
		} else {
			distance += 6 - currentI + i
		}
		currentI = i
	}

	return strconv.Itoa(distance)
}

func (d Day2) colorByteToIndex(c byte) int {
	switch c {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		panic(fmt.Errorf("invalid color char %c", c))
	}
}

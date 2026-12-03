package year_2026

import (
	"bytes"
	"strconv"
)

func init() {
	Solutions[3] = Day3{}
}

type Day3 struct{}

func (d Day3) Part1(input []byte) string {
	width := bytes.IndexByte(input, '\n')
	height := bytes.Count(input, []byte{'\n'}) + 1

	ct := 0

	for i, v := range input {
		if v != '#' {
			continue
		}

		iRow := i / (width + 1)
		iCol := i % (width + 1)
		n := min(width-iRow, height-iCol)

		for s := 1; s < n; s++ {
			if input[i+s] == '#' && input[i+s*(width+1)] == '#' && input[i+s*(width+2)] == '#' {
				ct++
			}
		}
	}

	return strconv.Itoa(ct)
}

func (d Day3) Part2(input []byte) string {
	width := bytes.IndexByte(input, '\n')
	height := bytes.Count(input, []byte{'\n'}) + 1

	ct := 0

	for i, v := range input {
		if v != '#' {
			continue
		}

		iRow := i / (width + 1)
		iCol := i % (width + 1)
		nC := min(width-iRow, height-iCol)

		for sC := 1; sC < nC; sC++ {
			nR := min(height-iRow-sC, iCol+1)
			for sR := range nR {
				if input[i+sC+sR*(width+1)] == '#' && input[i+(sC+sR)*(width+1)+sC-sR] == '#' && input[i+sC*(width+1)-sR] == '#' {
					ct++
				}
			}
		}
	}

	return strconv.Itoa(ct)
}

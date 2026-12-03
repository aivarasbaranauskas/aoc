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
	m := d.parse(input)
	ct := 0

	for iRow := range len(m) - 1 {
		for iCol := range len(m[iRow]) - 1 {
			if !m[iRow][iCol] {
				continue
			}

			n := min(len(m)-iRow, len(m[iRow])-iCol)

			for s := 1; s <= n-1; s++ {
				if m[iRow][iCol+s] && m[iRow+s][iCol] && m[iRow+s][iCol+s] {
					ct++
				}
			}
		}
	}

	return strconv.Itoa(ct)
}

func (d Day3) parse(input []byte) [][]bool {
	width := bytes.IndexByte(input, '\n')
	height := bytes.Count(input, []byte{'\n'}) + 1

	m := make([][]bool, height)
	for i, line := range bytes.Split(input, []byte{'\n'}) {
		m[i] = make([]bool, width)
		for j, b := range line {
			m[i][j] = b == '#'
		}
	}
	return m
}

func (d Day3) Part2(input []byte) string {
	m := d.parse(input)
	ct := 0

	for iRow := range len(m) - 1 {
		for iCol := range len(m[iRow]) - 1 {
			if !m[iRow][iCol] {
				continue
			}

			nC := min(len(m)-iRow, len(m[iRow])-iCol)
			for sC := 1; sC < nC; sC++ {
				nR := min(len(m)-iRow-sC, iCol+1)
				for sR := range nR {
					if m[iRow+sR][iCol+sC] && m[iRow+sR+sC][iCol+sC-sR] && m[iRow+sC][iCol-sR] {
						ct++
					}
				}
			}
		}
	}

	return strconv.Itoa(ct)
}

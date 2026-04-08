package year_2016

import (
	"bytes"
)

func init() {
	Solutions[2] = Day2{}
}

type Day2 struct{}

func (Day2) Part1(input []byte) string {
	p := [2]int{1, 1}
	code := make([]byte, 0, bytes.Count(input, []byte{'\n'}))
	for line := range bytes.Lines(input) {
		for _, c := range line {
			switch c {
			case 'U':
				if p[1] > 0 {
					p[1]--
				}
			case 'D':
				if p[1] < 2 {
					p[1]++
				}
			case 'L':
				if p[0] > 0 {
					p[0]--
				}
			case 'R':
				if p[0] < 2 {
					p[0]++
				}
			}
		}

		code = append(code, '1'+uint8(p[1]*3+p[0]))
	}
	return string(code)
}

func (Day2) Part2(input []byte) string {
	kp := [5][5]byte{
		{' ', ' ', '1', ' ', ' '},
		{' ', '2', '3', '4', ' '},
		{'5', '6', '7', '8', '9'},
		{' ', 'A', 'B', 'C', ' '},
		{' ', ' ', 'D', ' ', ' '},
	}
	p := [2]int{1, 1}
	code := make([]byte, 0, bytes.Count(input, []byte{'\n'}))
	for line := range bytes.Lines(input) {
		for _, c := range line {
			switch c {
			case 'U':
				if p[1] > 0 && kp[p[1]-1][p[0]] != ' ' {
					p[1]--
				}
			case 'D':
				if p[1] < 4 && kp[p[1]+1][p[0]] != ' ' {
					p[1]++
				}
			case 'L':
				if p[0] > 0 && kp[p[1]][p[0]-1] != ' ' {
					p[0]--
				}
			case 'R':
				if p[0] < 4 && kp[p[1]][p[0]+1] != ' ' {
					p[0]++
				}
			}
		}

		code = append(code, kp[p[1]][p[0]])
	}
	return string(code)
}

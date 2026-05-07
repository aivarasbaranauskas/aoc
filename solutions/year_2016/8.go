package year_2016

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[8] = Day8{}
}

type Day8 struct{}

const (
	Day8H = 6
	Day8W = 50
)

func (day Day8) Part1(input []byte) string {
	screen := day.run(input)

	ct := 0
	for _, row := range screen {
		for _, cell := range row {
			if cell {
				ct++
			}
		}
	}

	return strconv.Itoa(ct)
}

func (day Day8) run(input []byte) [Day8H][Day8W]bool {
	var (
		screen [Day8H][Day8W]bool
		vBuf   [Day8H]bool
		hBuf   [Day8W]bool
	)

	for line := range bytes.Lines(input) {
		line = bytes.TrimSpace(line)

		if line[1] == 'e' {
			// rect AxB
			line = line[5:]
			idx := bytes.IndexByte(line, 'x')
			a := optimistic.AtoiBFast(line[:idx])
			b := optimistic.AtoiBFast(line[idx+1:])
			for i := 0; i < b; i++ {
				for j := 0; j < a; j++ {
					screen[i][j] = true
				}
			}
		} else {
			if line[7] == 'r' {
				// rotate row y=A by B
				line = line[13:]
				idx := bytes.IndexByte(line, ' ')
				a := optimistic.AtoiBFast(line[:idx])
				b := optimistic.AtoiBFast(line[idx+4:])
				copy(hBuf[:], screen[a][Day8W-b:])
				copy(hBuf[b:], screen[a][:])
				screen[a], hBuf = hBuf, screen[a]
			} else {
				// rotate column x=A by B
				line = line[16:]
				idx := bytes.IndexByte(line, ' ')
				a := optimistic.AtoiBFast(line[:idx])
				b := optimistic.AtoiBFast(line[idx+4:])

				for i := range Day8H {
					vBuf[(i+b)%Day8H] = screen[i][a]
				}
				for i := range Day8H {
					screen[i][a] = vBuf[i]
				}
			}
		}
	}

	return screen
}

func (day Day8) Part2(input []byte) string {
	screen := day.run(input)

	h := len(screen)
	w := len(screen[0])
	b := strings.Builder{}
	b.Grow(h * (w + (w / 5) + 1))

	for _, row := range screen {
		b.WriteByte('\n')
		for i, cell := range row {
			if i%5 == 0 {
				b.WriteByte(' ')
			}
			if cell {
				b.WriteByte('#')
			} else {
				b.WriteByte(' ')
			}
		}
	}

	return b.String()
}

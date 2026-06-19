package year_2016

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[12] = Day12{}
}

type Day12 struct{}

func (day Day12) Part1(input []byte) string {
	return day.run(input, [4]int{})
}

func (day Day12) Part2(input []byte) string {
	return day.run(input, [4]int{2: 1})
}

func (day Day12) run(input []byte, reg [4]int) string {
	ops := day.parse(input)
	var i int
	for ; i < len(ops); i++ {
		op := ops[i]

		switch op.op {
		case day12opCpy:
			if op.xReg {
				reg[op.y] = reg[op.x]
			} else {
				reg[op.y] = op.x
			}
		case day12opInc:
			reg[op.x]++
		case day12opDec:
			reg[op.x]--
		case day12opJn:
			i += op.x - 1
		case day12opJnz:
			if reg[op.x] != 0 {
				i += op.y - 1
			}
		case day12opNoop:
			continue
		default:
			panic(fmt.Sprintf("invalid op %q", op.op))
		}
	}

	return strconv.Itoa(reg[0])
}

type day12op int

const (
	day12opNoop day12op = iota
	day12opCpy
	day12opInc
	day12opDec
	day12opJn
	day12opJnz
)

type day12instruction struct {
	op   day12op
	x, y int
	xReg bool
}

func (day Day12) parse(input []byte) []day12instruction {
	ops := make([]day12instruction, 0, bytes.Count(input, []byte{'\n'}))

	for line := range bytes.Lines(input) {
		line = bytes.TrimSpace(line)
		switch line[0] {
		case 'c':
			spl := bytes.Split(line, []byte{' '})
			var (
				x    int
				xReg bool
			)
			if spl[1][0] >= 'a' && spl[1][0] <= 'd' {
				x = int(spl[1][0] - 'a')
				xReg = true
			} else {
				x = optimistic.AtoiBFast(spl[1])
			}
			ops = append(ops, day12instruction{
				op:   day12opCpy,
				x:    x,
				xReg: xReg,
				y:    int(spl[2][0] - 'a'),
			})
		case 'i':
			ops = append(ops, day12instruction{
				op: day12opInc,
				x:  int(line[4] - 'a'),
			})
		case 'd':
			ops = append(ops, day12instruction{
				op: day12opDec,
				x:  int(line[4] - 'a'),
			})
		case 'j':
			if line[4] < 'a' || line[4] > 'd' {
				if line[4] == '0' {
					ops = append(ops, day12instruction{
						op: day12opNoop,
					})
				} else {
					ops = append(ops, day12instruction{
						op: day12opJn,
						x:  optimistic.AtoiB(line[bytes.LastIndex(line, []byte{' '})+1:]),
					})
				}
			} else {
				ops = append(ops, day12instruction{
					op: day12opJnz,
					x:  int(line[4] - 'a'),
					y:  optimistic.AtoiB(line[6:]),
				})
			}
		default:
			panic(fmt.Sprintf("bad op: %s", string(line)))
		}
	}

	return ops
}

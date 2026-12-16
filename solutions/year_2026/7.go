package year_2026

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/aivarasbaranauskas/aoc/internal/_a"
	"github.com/aivarasbaranauskas/aoc/internal/_matrix"
	"github.com/aivarasbaranauskas/aoc/internal/_num"
	"github.com/aivarasbaranauskas/aoc/internal/_set"
	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[7] = Day7{}
}

type Day7 struct{}

func (Day7) Part1(input []byte) string {
	type dot struct {
		c         [2]int
		ref, refB string
	}

	m := map[string]dot{}

	for line := range bytes.Lines(input) {
		spl := bytes.Split(bytes.TrimSpace(line), []byte{' '})

		if string(spl[2]) == "at" {
			commaI := bytes.IndexByte(spl[3], ',')
			m[string(spl[0])] = dot{
				c: [2]int{
					optimistic.AtoiB(spl[3][:commaI]),
					optimistic.AtoiB(spl[3][commaI+1:]),
				},
			}
			continue
		}

		if string(spl[2]) == "between" {
			m[string(spl[0])] = dot{
				ref:  string(spl[3]),
				refB: string(spl[5]),
			}
			continue
		}

		commaI := bytes.IndexByte(spl[2], ',')
		c := [2]int{
			optimistic.AtoiB(spl[2][1:commaI]),
			optimistic.AtoiB(spl[2][commaI+2:]),
		}
		if spl[2][0] == '-' {
			c[0] *= -1
		}
		if spl[2][commaI+1] == '-' {
			c[1] *= -1
		}
		m[string(spl[0])] = dot{
			c:   c,
			ref: string(spl[4]),
		}
	}

	if m["SHOVEL"].ref == "" && m["SHOVEL"].refB == "" {
		return fmt.Sprintf("%v,%v", m["SHOVEL"].c[0], m["SHOVEL"].c[1])
	}

	var s _a.Stack[string]
	s.Push("SHOVEL")

	for !s.Empty() {
		pName := s.Pop()
		p := m[pName]

		if p.refB == "" {
			// offset from other point
			pRef := m[p.ref]
			if pRef.ref == "" && pRef.refB == "" {
				m[pName] = dot{
					c: [2]int{
						pRef.c[0] + p.c[0],
						pRef.c[1] + p.c[1],
					},
				}
			} else {
				s.Push(pName)
				s.Push(p.ref)
			}
		} else {
			// between 2 points
			p1 := m[p.ref]
			p2 := m[p.refB]
			if p1.ref == "" && p1.refB == "" && p2.ref == "" && p2.refB == "" {
				// both points are known
				m[pName] = dot{
					c: [2]int{
						min(p1.c[0], p2.c[0]) + (_num.Abs(p1.c[0]-p2.c[0]) / 2),
						min(p1.c[1], p2.c[1]) + (_num.Abs(p1.c[1]-p2.c[1]) / 2),
					},
				}
			} else {
				s.Push(pName)
				if p1.ref != "" || p1.refB != "" {
					s.Push(p.ref)
				}
				if p2.ref != "" || p2.refB != "" {
					s.Push(p.refB)
				}
			}
		}
	}

	return fmt.Sprintf("%v,%v", m["SHOVEL"].c[0], m["SHOVEL"].c[1])
}

func (Day7) Part2(input []byte) string {
	type instruction struct {
		coords                 [2]int
		name, ref1, ref2, mode string
	}

	var instructions []instruction
	idsSet := _set.New[string]()

	for line := range bytes.Lines(input) {
		spl := bytes.Split(bytes.TrimSpace(line), []byte{' '})

		if string(spl[2]) == "at" {
			commaI := bytes.IndexByte(spl[3], ',')
			instructions = append(instructions, instruction{
				name: string(spl[0]),
				mode: "at",
				coords: [2]int{
					optimistic.AtoiB(spl[3][:commaI]),
					optimistic.AtoiB(spl[3][commaI+1:]),
				},
			})
			idsSet.Add(string(spl[0]))
			continue
		}

		if string(spl[2]) == "between" {
			instructions = append(instructions, instruction{
				name: string(spl[0]),
				mode: "between",
				ref1: string(spl[3]),
				ref2: string(spl[5]),
			})
			idsSet.Add(string(spl[0]))
			idsSet.Add(string(spl[3]))
			idsSet.Add(string(spl[5]))
			continue
		}

		commaI := bytes.IndexByte(spl[2], ',')
		offset := [2]int{
			optimistic.AtoiB(spl[2][1:commaI]),
			optimistic.AtoiB(spl[2][commaI+2:]),
		}
		if spl[2][0] == '-' {
			offset[0] *= -1
		}
		if spl[2][commaI+1] == '-' {
			offset[1] *= -1
		}

		instructions = append(instructions, instruction{
			name:   string(spl[0]),
			mode:   "from",
			coords: offset,
			ref1:   string(spl[4]),
		})
		idsSet.Add(string(spl[0]))
		idsSet.Add(string(spl[4]))
	}

	ids := idsSet.ToSlice()
	slices.Sort(ids)

	idDict := make(map[string]int, len(ids))
	for i, name := range ids {
		idDict[name] = i
	}

	numInstr := len(instructions)
	numIds := len(ids)

	mX := _matrix.Zeros[float64](numInstr, numIds+1)
	mY := _matrix.Zeros[float64](numInstr, numIds+1)

	for i, instr := range instructions {
		idIdx := idDict[instr.name]
		switch instr.mode {
		case "at":
			mX[i][idIdx] = 1
			mX[i][numIds] = float64(instr.coords[0])
			mY[i][idIdx] = 1
			mY[i][numIds] = float64(instr.coords[1])
		case "from":
			refIdx := idDict[instr.ref1]
			mX[i][idIdx] = 1
			mX[i][refIdx] = -1
			mX[i][numIds] = float64(instr.coords[0])
			mY[i][idIdx] = 1
			mY[i][refIdx] = -1
			mY[i][numIds] = float64(instr.coords[1])
		case "between":
			ref1Idx := idDict[instr.ref1]
			ref2Idx := idDict[instr.ref2]
			mX[i][idIdx] = 2
			mX[i][ref1Idx] = -1
			mX[i][ref2Idx] = -1
			mY[i][idIdx] = 2
			mY[i][ref1Idx] = -1
			mY[i][ref2Idx] = -1
		default:
			panic("wtf")
		}
	}

	mX, pivotX := _matrix.Rref(mX)
	mY, pivotY := _matrix.Rref(mY)

	if !slices.Equal(pivotX, pivotY) {
		panic("wtf2")
	}
	pivot := pivotX
	pivotIdx := slices.Index(pivot, idDict["X"])
	x := mX[pivotIdx][numIds]
	y := mY[pivotIdx][numIds]

	return fmt.Sprintf("%v,%v", x, y)
}

package year_2026

import (
	"bytes"
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_a"
	"github.com/aivarasbaranauskas/aoc/internal/_set"
	"github.com/aivarasbaranauskas/aoc/internal/_slice"
	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[6] = Day6{}
}

type Day6 struct{}

func (d Day6) Part1(input []byte) string {
	m := d.parse(input)

	// Find any corner for start
	var k int
	for kk, vs := range m {
		if len(vs) == 2 {
			k = kk
			break
		}
	}

	downCt := len(m) / 2
	var q _a.Queue[int]
	q.Enqueue(k)
	seen := _set.Init(k)

	for !q.Empty() {
		v := q.Dequeue()

		if downCt == 0 {
			return strconv.Itoa(v)
		}

		unseen := _slice.Filter(m[v], seen.HasNot)
		slices.SortFunc(unseen, func(a, b int) int {
			return cmp.Compare(len(m[a]), len(m[b]))
		})

		for _, x := range unseen {
			q.Enqueue(x)
			seen.Add(x)
		}

		downCt--
	}

	return "somehow not found"
}

func (d Day6) Part2(input []byte) string {
	target1 := [2]int{47, 30}
	target2 := [2]int{29, 59}
	target3 := [2]int{56, 35}
	question := 2026

	m := d.parse(input)
	a := int(math.Sqrt(float64(len(m))))
	m2 := make([][]int, a)
	for i := range a {
		m2[i] = make([]int, a)
	}

	// Find any corner for start
	var k int
	for kk, vs := range m {
		if len(vs) == 2 {
			k = kk
			break
		}
	}

	var q _a.Queue[int]
	q.Enqueue(k)
	seen := _set.Init(k)
	r, c := 0, 0

	for !q.Empty() {
		v := q.Dequeue()

		m2[r][c] = v
		r++
		c--
		if c == -1 || r == a {
			r, c = max(0, r+c+1-(a-1)), min(a-1, r+c+1)
		}

		unseen := _slice.Filter(m[v], seen.HasNot)
		slices.SortFunc(unseen, func(a, b int) int {
			return cmp.Compare(len(m[a]), len(m[b]))
		})

		for _, x := range unseen {
			q.Enqueue(x)
			seen.Add(x)
		}
	}

	var coord1, coord2, coord3, coordQ [2]int
	for r := range a {
		for c := range a {
			if m2[r][c] == 1 {
				coord1[0], coord1[1] = r, c
			}
			if m2[r][c] == 2 {
				coord2[0], coord2[1] = r, c
			}
			if m2[r][c] == 3 {
				coord3[0], coord3[1] = r, c
			}
			if m2[r][c] == question {
				coordQ[0], coordQ[1] = r, c
			}
		}
	}

	actions := []byte{'r', 'r', 'r', 'f', 'r', 'r', 'r'}
	for _, action := range actions {
		d1 := [2]int{
			coord1[0] - target1[0],
			coord1[1] - target1[1],
		}
		d2 := [2]int{
			coord2[0] - target2[0],
			coord2[1] - target2[1],
		}
		d3 := [2]int{
			coord3[0] - target3[0],
			coord3[1] - target3[1],
		}

		if d1 == d2 && d1 == d3 {
			d := [2]int{
				coordQ[0] - d1[0],
				coordQ[1] - d1[1],
			}

			return fmt.Sprintf("%v,%v", d[0], d[1])
		}

		switch action {
		case 'r':
			coord1[0], coord1[1] = coord1[1], a-1-coord1[0]
			coord2[0], coord2[1] = coord2[1], a-1-coord2[0]
			coord3[0], coord3[1] = coord3[1], a-1-coord3[0]
			coordQ[0], coordQ[1] = coordQ[1], a-1-coordQ[0]
		case 'f':
			coord1[0] = a - 1 - coord1[0]
			coord2[0] = a - 1 - coord2[0]
			coord3[0] = a - 1 - coord3[0]
			coordQ[0] = a - 1 - coordQ[0]
		default:
			panic("bad action")
		}
	}

	return "somehow not found"
}

func (Day6) parse(input []byte) map[int][]int {
	m := map[int][]int{}

	for line := range bytes.Lines(input) {
		dashI := bytes.IndexByte(line, '-')
		a := optimistic.AtoiBFast(line[:dashI])
		for bb := range bytes.SplitSeq(bytes.TrimSpace(line[dashI+1:]), []byte{','}) {
			b := optimistic.AtoiBFast(bb)

			if _, ok := m[a]; !ok {
				m[a] = make([]int, 0, 4)
			}
			m[a] = append(m[a], b)

			if _, ok := m[b]; !ok {
				m[b] = make([]int, 0, 4)
			}
			m[b] = append(m[b], a)
		}
	}

	return m
}

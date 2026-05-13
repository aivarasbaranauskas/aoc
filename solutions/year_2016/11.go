package year_2016

import (
	"iter"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_a"
	"github.com/aivarasbaranauskas/aoc/internal/_set"
)

func init() {
	Solutions[11] = Day11{}
}

type Day11 struct{}

const day11floors = 4

type day11state struct {
	steps, floor int
	parts        [day11floors][]bool
}

func (s day11state) repr() [3]int {
	var parts int
	for i := 0; i < day11floors; i++ {
		for _, v := range s.parts[i] {
			parts = parts << 1
			if v {
				parts++
			}
		}
	}

	return [3]int{s.steps, s.floor, parts}
}

func (day Day11) isValid(parts [day11floors][]bool) bool {
	for i := 0; i < day11floors; i++ {
		// even - gen
		hasGen := false
		hasChipWithoutGen := false
		for j := 0; j < len(parts[i]); j += 2 {
			hasGen = hasGen || parts[i][j]
			hasChipWithoutGen = hasChipWithoutGen || (!parts[i][j] && parts[i][j+1])
		}

		if hasGen && hasChipWithoutGen {
			return false
		}
	}
	return true
}

func (day Day11) deepCopyParts(parts [day11floors][]bool) [day11floors][]bool {
	var newParts [day11floors][]bool
	for i := 0; i < day11floors; i++ {
		newParts[i] = make([]bool, len(parts[i]))
		copy(newParts[i], parts[i])
	}
	return newParts
}

func (day Day11) getNextStates(s day11state) iter.Seq[day11state] {
	iterTake := func(start int) iter.Seq[int] {
		return func(yield func(int) bool) {
			for i := start; i < len(s.parts[s.floor]); i++ {
				if s.parts[s.floor][i] && !yield(i) {
					return
				}
			}
		}
	}

	return func(yield func(day11state) bool) {
		for i1 := range iterTake(0) {
			if s.floor < day11floors-1 {
				// up
				nextParts := day.deepCopyParts(s.parts)
				nextParts[s.floor][i1] = false
				nextParts[s.floor+1][i1] = true
				if day.isValid(nextParts) {
					nextS := day11state{
						floor: s.floor + 1,
						steps: s.steps + 1,
						parts: nextParts,
					}
					if !yield(nextS) {
						return
					}
				}
			}
			if s.floor > 0 {
				// down
				nextParts := day.deepCopyParts(s.parts)
				nextParts[s.floor][i1] = false
				nextParts[s.floor-1][i1] = true
				if day.isValid(nextParts) {
					nextS := day11state{
						floor: s.floor - 1,
						steps: s.steps + 1,
						parts: nextParts,
					}
					if !yield(nextS) {
						return
					}
				}
			}

			for i2 := range iterTake(i1 + 1) {
				if s.floor < day11floors-1 {
					// up
					nextParts := day.deepCopyParts(s.parts)
					nextParts[s.floor][i1] = false
					nextParts[s.floor][i2] = false
					nextParts[s.floor+1][i1] = true
					nextParts[s.floor+1][i2] = true
					if day.isValid(nextParts) {
						nextS := day11state{
							floor: s.floor + 1,
							steps: s.steps + 1,
							parts: nextParts,
						}
						if !yield(nextS) {
							return
						}
					}
				}
				if s.floor > 0 {
					// down
					nextParts := day.deepCopyParts(s.parts)
					nextParts[s.floor][i1] = false
					nextParts[s.floor][i2] = false
					nextParts[s.floor-1][i1] = true
					nextParts[s.floor-1][i2] = true
					if day.isValid(nextParts) {
						nextS := day11state{
							floor: s.floor - 1,
							steps: s.steps + 1,
							parts: nextParts,
						}
						if !yield(nextS) {
							return
						}
					}
				}
			}
		}
	}
}

func (day Day11) solve(root day11state) string {
	var q _a.Queue[day11state]
	q.Enqueue(root)
	seen := _set.Init(root.repr())

	for !q.Empty() {
		s := q.Dequeue()
		allTop := true
		for _, v := range s.parts[day11floors-1] {
			allTop = allTop && v
		}
		if allTop {
			return strconv.Itoa(s.steps)
		}

		for newS := range day.getNextStates(s) {
			r := newS.repr()
			if seen.Has(r) {
				continue
			}
			seen.Add(r)
			q.Enqueue(newS)
		}
	}

	return "not found"
}

func (day Day11) Part1(_ []byte) string {
	return day.solve(day11state{
		steps: 0,
		floor: 0,
		parts: [day11floors][]bool{
			3: {9: false},
			2: {3: true, 5: true, 7: true, 9: true},
			1: {2: true, 4: true, 6: true, 8: true, 9: false},
			0: {0: true, 1: true, 9: false},
		},
	})
}

func (day Day11) Part2(_ []byte) string {
	// BFS. Slow. A* may be faster.
	return day.solve(day11state{
		steps: 0,
		floor: 0,
		parts: [day11floors][]bool{
			3: {13: false},
			2: {3: true, 5: true, 7: true, 9: true, 13: false},
			1: {2: true, 4: true, 6: true, 8: true, 13: false},
			0: {0: true, 1: true, 10: true, 11: true, 12: true, 13: true},
		},
	})
}

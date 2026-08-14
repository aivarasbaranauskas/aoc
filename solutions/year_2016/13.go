package year_2016

import (
	"math"
	"math/bits"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_a"
	"github.com/aivarasbaranauskas/aoc/internal/_set"
	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[13] = Day13{
		endPos:   [2]uint{31, 39},
		startPos: [2]uint{1, 1},
	}
}

type Day13 struct {
	designersFavoriteNumber uint
	startPos, endPos        [2]uint
}

func (d Day13) Part1(input []byte) string {
	d.designersFavoriteNumber = uint(optimistic.AtoiB(input))

	return strconv.Itoa(d.aStar())
}

func (d Day13) Part2(input []byte) string {
	d.designersFavoriteNumber = uint(optimistic.AtoiB(input))

	var queue _a.Queue[[3]uint]
	queue.Enqueue([3]uint{d.startPos[0], d.startPos[1], 0})
	visited := _set.New[[2]uint]()

	for !queue.Empty() {
		current := queue.Dequeue()
		currentP := [2]uint{current[0], current[1]}
		if current[2] > 50 || visited.Has(currentP) {
			continue
		}
		visited.Add(currentP)

		for _, nextState := range d.genNextStates(currentP) {
			if visited.Has(nextState) {
				continue
			}
			queue.Enqueue([3]uint{nextState[0], nextState[1], current[2] + 1})
		}
	}

	return strconv.Itoa(visited.Len())
}

func (d Day13) isWall(pos [2]uint) bool {
	x, y := pos[0], pos[1]
	a := x*x + 3*x + 2*x*y + y + y*y + d.designersFavoriteNumber
	ct := bits.OnesCount(a)
	return ct%2 == 1
}

func (d Day13) genNextStates(pos [2]uint) [][2]uint {
	states := make([][2]uint, 0, 4)

	state := pos
	state[0]++
	if !d.isWall(state) {
		states = append(states, state)
	}

	state = pos
	if state[0] > 0 {
		state[0]--
		if !d.isWall(state) {
			states = append(states, state)
		}
	}

	state = pos
	state[1]++
	if !d.isWall(state) {
		states = append(states, state)
	}

	state = pos
	if state[1] > 0 {
		state[1]--
		if !d.isWall(state) {
			states = append(states, state)
		}
	}
	return states
}

func (d Day13) aStar() int {
	heuristic := func(pos [2]uint) int {
		var x, y uint
		if pos[0] > d.endPos[0] {
			x = pos[0] - d.endPos[0]
		} else {
			x = d.endPos[0] - pos[0]
		}
		if pos[1] > d.endPos[1] {
			y = pos[1] - d.endPos[1]
		} else {
			y = d.endPos[1] - pos[1]
		}
		return int(x + y)
	}

	openSet := _set.FromSlice([][2]uint{d.startPos})
	cameFrom := make(map[[2]uint][2]uint)
	gScore := map[[2]uint]int{d.startPos: 0}
	fScore := map[[2]uint]int{d.startPos: heuristic(d.startPos)}

	for !openSet.IsEmpty() {
		current := openSet.MinBy(func(m [2]uint) int {
			if x, ok := fScore[m]; ok {
				return x
			}
			return math.MaxInt
		})
		if current == d.endPos {
			return gScore[current]
		}

		openSet.Remove(current)

		for _, nextState := range d.genNextStates(current) {
			// d(current,neighbor) is the weight of the edge from current to neighbor
			// tentative_gScore is the distance from start to the neighbor through current
			tentativeGScore := gScore[current] + 1
			if nextGScore, ok := gScore[nextState]; !ok || tentativeGScore < nextGScore {
				// This path to neighbor is better than any previous one. Record it!
				cameFrom[nextState] = current
				gScore[nextState] = tentativeGScore
				fScore[nextState] = tentativeGScore + heuristic(nextState)
				if !openSet.Has(nextState) {
					openSet.Add(nextState)
				}
			}
		}
	}

	panic("NOT FOUND")
}

package year_2026

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_a"
	"github.com/aivarasbaranauskas/aoc/internal/_set"
)

func init() {
	Solutions[10] = Day10{}
}

type Day10 struct{}

func (d Day10) Part1(input []byte) string {
	result := 1
	for region := range bytes.SplitSeq(input, []byte("\n\n")) {
		regionScore := 0

		for {
			i := bytes.IndexByte(region, '@')
			if i < 0 {
				break
			}

			pathLength, endPos := d.dfs(region, i, -1)
			region[i] = '.'
			region[endPos] = '.'
			regionScore += pathLength
		}
		result *= regionScore
	}

	return strconv.Itoa(result)
}

func (d Day10) Part2(input []byte) string {
	// Slow, but does the job eventually
	result := 1
	for region := range bytes.SplitSeq(input, []byte("\n\n")) {
		pathLength := d.bfs(region)
		result *= pathLength
	}

	return strconv.Itoa(result)
}

func (d Day10) bfs(m []byte) int {
	lineLength := bytes.IndexByte(m, '\n') + 1

	var bots []int
	for {
		i := bytes.IndexByte(m, '@')
		if i < 0 {
			break
		}

		bots = append(bots, i)
		m[i] = '.'
	}

	type stateS struct {
		bots []int
		l    int
	}

	visited := _set.New[string]()
	var queue _a.Queue[stateS]
	queue.Enqueue(stateS{bots, 0})

	for !queue.Empty() {
		state := queue.Dequeue()

		s := fmt.Sprint(state.bots)
		if visited.Has(s) {
			continue
		}

		allS := true
		for _, bot := range state.bots {
			allS = allS && m[bot] == 'S'
		}
		if allS {
			return state.l
		}

		visited.Add(s)

		for move := range 4 {
			// Moves:
			// 0 - right
			// 1 - down
			// 2 - left
			// 3 - up

			var mutator func(int) int
			switch move {
			case 0:
				mutator = func(x int) int { return x + 1 }
			case 1:
				mutator = func(x int) int { return x + lineLength }
			case 2:
				mutator = func(x int) int { return x - 1 }
			case 3:
				mutator = func(x int) int { return x - lineLength }
			}

			nextBotsState := slices.Clone(state.bots)
			for i, bot := range nextBotsState {
				nextBotState := mutator(bot)
				if nextBotState >= 0 && nextBotState < len(m) && nextBotState%lineLength != 0 && (m[nextBotState] == '.' || m[nextBotState] == 'S') {
					nextBotsState[i] = nextBotState
				}
			}

			queue.Enqueue(stateS{nextBotsState, state.l + 1})
		}
	}

	panic("no path found")
}

func (d Day10) dfs(m []byte, i, previousMove int) (int, int) {
	if m[i] == 'S' {
		return 0, i
	}
	// Moves:
	// 0 - right
	// 1 - down
	// 2 - left
	// 3 - up

	lineLength := bytes.IndexByte(m, '\n') + 1
	for move := range 4 {
		if (move+2)%4 == previousMove {
			continue
		}

		var nextI int
		switch move {
		case 0:
			nextI = i + 1
		case 1:
			nextI = i + lineLength
		case 2:
			nextI = i - 1
		case 3:
			nextI = i - lineLength
		}

		if nextI < 0 || nextI >= len(m) || nextI%lineLength == 0 || (m[nextI] != '.' && m[nextI] != 'S') {
			// out of bounds
			continue
		}

		pathLength, endPos := d.dfs(m, nextI, move)
		if endPos >= 0 {
			return pathLength + 1, endPos
		}
	}

	return 0, -1
}

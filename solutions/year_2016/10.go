package year_2016

import (
	"bytes"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_set"
	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[10] = Day10{}
}

type Day10 struct{}

/*
Part 1:
  Result: 161
  Bench:    10974           106607 ns/op           56500 B/op       2339 allocs/op
Part 2:
  Result: 133163
  Bench:     2373           504118 ns/op          171033 B/op      12659 allocs/op
*/

type day10BotOp struct {
	lowDest, highDest int
	lowBot, highBot   bool
}

func (day Day10) sendChipToDest(values map[int]_set.Set[int], bot, chip int) bool {
	if bc, ok := values[bot]; ok {
		if bc.Has(chip) {
			return false
		}
		bc.Add(chip)
	} else {
		values[bot] = _set.Init(chip)
	}
	return true
}

func (day Day10) parse(input []byte) (map[int]day10BotOp, map[int]_set.Set[int]) {
	values := make(map[int]_set.Set[int])
	botOps := make(map[int]day10BotOp)

	for line := range bytes.Lines(input) {
		line = bytes.TrimSpace(line)
		if line[0] == 'v' {
			// value X goes to bot Y
			line = line[6:]
			idx := bytes.IndexByte(line, ' ')
			v := optimistic.AtoiBFast(line[:idx])
			b := optimistic.AtoiBFast(line[idx+13:])
			_ = day.sendChipToDest(values, b, v)
			continue
		}

		// bot X gives low to [bot/output] Y and high to [bot/output] Z
		line = line[4:]
		idx := bytes.IndexByte(line, ' ')
		bOut := optimistic.AtoiBFast(line[:idx])

		var lBot, hBot bool

		line = line[idx+14:]
		if line[0] == 'b' {
			// low to bot
			lBot = true
			line = line[4:]
		} else {
			// low to output
			line = line[7:]
		}
		idx = bytes.IndexByte(line, ' ')
		bInLow := optimistic.AtoiBFast(line[:idx])
		line = line[idx+13:]
		if line[0] == 'b' {
			// high to bot
			hBot = true
			line = line[4:]
		} else {
			// high to output
			line = line[7:]
		}
		bInHigh := optimistic.AtoiBFast(line)

		botOps[bOut] = day10BotOp{
			lowDest:  bInLow,
			highDest: bInHigh,
			lowBot:   lBot,
			highBot:  hBot,
		}
	}

	return botOps, values
}

func (day Day10) Part1(input []byte) string {
	botOps, values := day.parse(input)

	var sent bool
	sendChips := func(bo day10BotOp, highChip, lowChip int) {
		if bo.highBot {
			sent = sent || day.sendChipToDest(values, bo.highDest, highChip)
		}
		if bo.lowBot {
			sent = sent || day.sendChipToDest(values, bo.lowDest, lowChip)
		}
	}

Loop:
	for bot, chips := range values {
		if len(chips) < 2 {
			continue
		}

		if chips.Has(61) && chips.Has(17) {
			return strconv.Itoa(bot)
		}

		bo := botOps[bot]
		var l, h *int
		sent = false
		for v := range chips {
			if l == nil || h == nil {
				// first v - set to both and continue without sending
				l = &v
				h = &v
				continue
			}

			if v < *l {
				sendChips(bo, *l, v)
				l = &v
				continue
			}

			if v > *h {
				sendChips(bo, v, *h)
				h = &v
				continue
			}

			sendChips(bo, v, v)
		}

		if sent {
			goto Loop
		}
	}

	panic("not found")
}

func (day Day10) Part2(input []byte) string {
	botOps, values := day.parse(input)
	outputs := make(map[int]_set.Set[int])

	var sent bool
	sendChips := func(bo day10BotOp, highChip, lowChip int) {
		var successHigh, successLow bool
		if bo.highBot {
			successHigh = day.sendChipToDest(values, bo.highDest, highChip)
		} else {
			successHigh = day.sendChipToDest(outputs, bo.highDest, highChip)
		}

		if bo.lowBot {
			successLow = day.sendChipToDest(values, bo.lowDest, lowChip)
		} else {
			successLow = day.sendChipToDest(outputs, bo.lowDest, lowChip)
		}

		sent = sent || successHigh || successLow
	}

Loop:
	for bot, chips := range values {
		if len(chips) < 2 {
			continue
		}

		bo := botOps[bot]
		var l, h *int
		sent = false
		for v := range chips {
			if l == nil || h == nil {
				// first v - set to both and continue without sending
				l = &v
				h = &v
				continue
			}

			if v < *l {
				sendChips(bo, *l, v)
				l = &v
				continue
			}

			if v > *h {
				sendChips(bo, v, *h)
				h = &v
				continue
			}

			sendChips(bo, v, v)
		}

		if sent {
			goto Loop
		}
	}

	firstKey := func(m map[int]struct{}) int {
		for k := range m {
			return k
		}
		panic("empty map")
	}

	return strconv.Itoa(firstKey(outputs[0]) * firstKey(outputs[1]) * firstKey(outputs[2]))
}

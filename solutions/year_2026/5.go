package year_2026

import (
	"bytes"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_a"
	"github.com/aivarasbaranauskas/aoc/internal/_num"
	"github.com/aivarasbaranauskas/aoc/internal/_set"
	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[5] = Day5{}
}

type Day5 struct{}

func (d Day5) Part1(input []byte) string {
	buttons := bytes.Split(input, []byte{' '})

	s := _set.Init(0)
	for _, a := range buttons {
		for _, b := range buttons {
			for _, c := range buttons {
				s.Add(d.calculate(a, b, c))
			}
		}
	}

	sum := 0
	for num := range s.Iter() {
		sum += num
	}

	return strconv.Itoa(sum)
}

func (d Day5) Part2(input []byte) string {
	buttons := bytes.Split(input, []byte{' '})

	seen := _set.Init(0)
	var stack _a.Stack[int]
	stack.Push(0)

	for !stack.Empty() {
		startNum := stack.Pop()
		for _, b := range buttons {
			num := d.applyButton(startNum, b)
			if num >= 10000 {
				continue
			}
			if seen.Has(num) {
				continue
			}
			seen.Add(num)
			stack.Push(num)
		}
	}

	sum := 0
	for num := range seen.Iter() {
		sum += num
	}

	return strconv.Itoa(sum)
}

func (d Day5) applyButton(num int, b []byte) int {
	if b[1] == '*' {
		m := optimistic.CharToInt(b[2])
		return num * m
	}

	if b[1] == '/' {
		m := optimistic.CharToInt(b[2])
		return num / m
	}

	if b[2] == '-' {
		from := optimistic.CharToInt(b[1])
		to := optimistic.CharToInt(b[4])
		if from == 0 && num == 0 {
			return to
		}

		tmp := 0
		for i := 0; num > 0; i++ {
			d := num % 10
			if d == from {
				d = to
			}
			tmp += d * _num.IntPow(10, i)
			num /= 10
		}
		return tmp
	}

	if bytes.Equal(b, []byte("[oct]")) {
		tmp := 0
		for i := 0; num > 0; i++ {
			p := num & 0b111
			tmp += p * _num.IntPow(10, i)
			num = num >> 3
		}
		return tmp
	}

	if bytes.Equal(b, []byte("[bksp]")) {
		return num / 10
	}

	m := optimistic.CharToInt(b[1])
	return num*10 + m
}

func (d Day5) calculate(buttons ...[]byte) int {
	num := 0

	for _, b := range buttons {
		num = d.applyButton(num, b)
	}

	return num
}

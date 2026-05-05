package year_2016

import (
	"bytes"
	"iter"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_set"
)

func init() {
	Solutions[7] = Day7{}
}

type Day7 struct{}

func (day Day7) Part1(input []byte) string {
	return day.countSupport(input, day.doesSupportTLS)
}

func (day Day7) Part2(input []byte) string {
	return day.countSupport(input, day.doesSupportSSL)
}

func (day Day7) countSupport(input []byte, supportF func([]byte) bool) string {
	ct := 0

	for line := range bytes.Lines(input) {
		if supportF(bytes.TrimSpace(line)) {
			ct++
		}
	}

	return strconv.Itoa(ct)
}

func (day Day7) doesSupportSSL(address []byte) bool {
	abas, babs := _set.New[string](), _set.New[string]()

	for len(address) > 0 {
		bracketStart := bytes.IndexByte(address, '[')
		if bracketStart == -1 {
			for aba := range day.getABAs(address) {
				bab := string([]byte{aba[1], aba[0], aba[1]})
				if babs.Has(bab) {
					return true
				}
			}
			break
		}

		for aba := range day.getABAs(address[:bracketStart]) {
			bab := string([]byte{aba[1], aba[0], aba[1]})
			if babs.Has(bab) {
				return true
			}
			abas.Add(string(aba))
		}
		address = address[bracketStart+1:]

		bracketEnd := bytes.IndexByte(address, ']')
		for bab := range day.getABAs(address[:bracketEnd]) {
			aba := string([]byte{bab[1], bab[0], bab[1]})
			if abas.Has(aba) {
				return true
			}
			babs.Add(string(bab))
		}
		address = address[bracketEnd+1:]
	}

	return false
}

func (day Day7) getABAs(part []byte) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for i := 0; i < len(part)-2; i++ {
			a := part[i]
			b := part[i+1]
			c := part[i+2]

			if a != c || a == b {
				continue
			}

			if !yield(part[i : i+3]) {
				return
			}
		}
	}
}

func (day Day7) doesSupportTLS(address []byte) bool {
	var hasAbbaInside, hasAbbaOutside bool

	for len(address) > 0 {
		bracketStart := bytes.IndexByte(address, '[')
		if bracketStart == -1 {
			hasAbbaOutside = hasAbbaOutside || day.doesHaveAbba(address)
			break
		}
		hasAbbaOutside = hasAbbaOutside || day.doesHaveAbba(address[:bracketStart])
		address = address[bracketStart+1:]

		bracketEnd := bytes.IndexByte(address, ']')
		hasAbbaInside = hasAbbaInside || day.doesHaveAbba(address[:bracketEnd])
		address = address[bracketEnd+1:]
	}

	return hasAbbaOutside && !hasAbbaInside
}

func (day Day7) doesHaveAbba(part []byte) bool {
	for i := 0; i < len(part)-3; i++ {
		a := part[i]
		b := part[i+1]
		c := part[i+2]
		d := part[i+3]

		if a != b && a == d && b == c {
			return true
		}
	}

	return false
}

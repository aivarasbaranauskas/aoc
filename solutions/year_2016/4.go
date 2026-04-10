package year_2016

import (
	"bytes"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/optimistic"
)

func init() {
	Solutions[4] = Day4{}
}

type Day4 struct{}

func (day Day4) Part1(input []byte) string {
	s := 0

	for line := range bytes.Lines(input) {
		line = bytes.TrimSpace(line)
		l := len(line)
		checksum := line[l-6 : l-1]
		encryptedName := line[:l-11]
		if day.isRealRoom(encryptedName, checksum) {
			sectorID := line[l-10 : l-7]
			s += optimistic.AtoiBFast(sectorID)
		}
	}

	return strconv.Itoa(s)
}

func (day Day4) Part2(input []byte) string {
	needle := []byte("northpole object storage")

	for line := range bytes.Lines(input) {
		line = bytes.TrimSpace(line)
		l := len(line)
		checksum := line[l-6 : l-1]
		encryptedName := line[:l-11]
		if !day.isRealRoom(encryptedName, checksum) {
			continue
		}

		sectorID := line[l-10 : l-7]
		day.decrypt(encryptedName, sectorID)

		if bytes.Equal(encryptedName, needle) {
			return string(sectorID)
		}
	}

	panic("needle not found")
}

func (day Day4) decrypt(encryptedName, sectorID []byte) {
	sid := optimistic.AtoiBFast(sectorID)

	for i, c := range encryptedName {
		if c == '-' {
			encryptedName[i] = ' '
			continue
		}

		encryptedName[i] = byte(((int(c-'a') + sid) % ('z' - 'a' + 1)) + 'a')
	}
}

func (day Day4) isRealRoom(encryptedName, checksum []byte) bool {
	if len(checksum) != 5 {
		panic("bad checksum")
	}

	var freq ['z' - 'a' + 1]int
	for _, c := range encryptedName {
		if c == '-' {
			continue
		}
		freq[c-'a']++
	}

	var buf [5]byte
	var bufN [5]int
	for i, n := range freq {
		c := byte('a' + i)
		for j := 0; j < 5; j++ {
			if bufN[j] > n {
				continue
			}

			if bufN[j] < n || buf[j] > c {
				copy(bufN[j+1:], bufN[j:])
				copy(buf[j+1:], buf[j:])
				bufN[j] = n
				buf[j] = c
				break
			}
		}
	}

	return bytes.Equal(checksum, buf[:])
}

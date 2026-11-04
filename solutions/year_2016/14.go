package year_2016

import (
	"crypto/md5"
	"encoding/hex"
	"strconv"
)

func init() {
	Solutions[14] = Day14{}
}

type Day14 struct{}

func (d Day14) Part1(input []byte) string {
	salt := input

	m := md5.New()
	inputBuf := make([]byte, len(salt), len(salt)+12)
	copy(inputBuf, salt)
	fnCalculateHash := func(x int, b []byte) []byte {
		inputBuf = strconv.AppendInt(inputBuf, int64(x), 10)
		m.Reset()
		m.Write(inputBuf)
		inputBuf = inputBuf[:len(salt)]
		return m.Sum(b[:0])
	}

	return d.solve(fnCalculateHash)
}

func (d Day14) Part2(input []byte) string {
	salt := input

	m := md5.New()
	inputBuf := make([]byte, len(salt), len(salt)+12)
	hexBuf := make([]byte, 32)
	copy(inputBuf, salt)
	fnCalculateHash := func(x int, b []byte) []byte {
		inputBuf = strconv.AppendInt(inputBuf, int64(x), 10)
		m.Reset()
		m.Write(inputBuf)
		inputBuf = inputBuf[:len(salt)]
		b = m.Sum(b[:0])

		for range 2016 {
			hex.Encode(hexBuf, b)
			m.Reset()
			m.Write(hexBuf)
			b = m.Sum(b[:0])
		}

		return b
	}

	return d.solve(fnCalculateHash)
}

func (d Day14) solve(fnCalculateHash func(x int, b []byte) []byte) string {
	i, lastGenerated, n := 0, -1, 0
	var (
		ring                [1000][]byte
		hexCharsCheckedFor5 uint16
	)

Loop:
	for ; n < 64; i++ {
		if i > lastGenerated {
			ring[i%1000] = fnCalculateHash(i, ring[i%1000])
			lastGenerated = i
		}

		hexCharsCheckedFor5 = 0
		current := ring[i%1000]
		for j := range 16 {
			v := current[j] & 0x0f

			if v != current[j]>>4 ||
				hexCharsCheckedFor5&1<<v != 0 ||
				((j == 0 || current[j-1]&0x0f != v) &&
					(j == 15 || current[j+1]>>4 != v)) {
				continue
			}

			hexCharsCheckedFor5 |= 1 << v
			// Bingo! Now check 1k in front for same

			for k := i + 1; k < i+1001; k++ {
				if k > lastGenerated {
					ring[k%1000] = fnCalculateHash(k, ring[k%1000])
					lastGenerated = k
				}

				innerCurrent := ring[k%1000]

				for l := range 15 {
					if innerCurrent[l]>>4 == innerCurrent[l]&0x0f &&
						v == innerCurrent[l]>>4 &&
						innerCurrent[l] == innerCurrent[l+1] &&
						((l > 0 && innerCurrent[l-1]&0x0f == v) ||
							(l < 14 && innerCurrent[l+2]>>4 == v)) {
						n++
						continue Loop
					}
				}
			}
			continue Loop
		}
	}

	return strconv.Itoa(i - 1)
}

package year_2016

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"strconv"
)

func init() {
	Solutions[5] = Day5{}
}

type Day5 struct{}

func (Day5) Part1(input []byte) string {
	var password [8]byte
	buf := make([]byte, 0, len(input)+10)
	buf = append(buf, input...)

	j := 0
	for i := 0; i < 8; i++ {
		var hashX [32]byte
		for ; ; j++ {
			buf2 := strconv.AppendInt(buf, int64(j), 10)
			hash := md5.Sum(buf2)
			_ = hex.Encode(hashX[:], hash[:])
			if bytes.HasPrefix(hashX[:], []byte("00000")) {
				j++
				break
			}
		}
		password[i] = hashX[5]
	}

	return string(password[:])
}

func (Day5) Part2(input []byte) string {
	var password [8]byte
	buf := make([]byte, 0, len(input)+10)
	buf = append(buf, input...)

	j := 0
	for bytes.IndexByte(password[:], 0) != -1 {
		var hashX [32]byte
		for ; ; j++ {
			buf2 := strconv.AppendInt(buf, int64(j), 10)
			hash := md5.Sum(buf2)
			_ = hex.Encode(hashX[:], hash[:])
			if bytes.HasPrefix(hashX[:], []byte("00000")) {
				j++
				break
			}
		}

		if hashX[5] < '0' || hashX[5] > '7' {
			continue
		}

		idx := hashX[5] - '0'
		if password[idx] == 0 {
			password[idx] = hashX[6]
		}
	}

	return string(password[:])
}

package _bytes

import "bytes"

func RemoveInPlace(input, sep []byte) []byte {
	if len(sep) == 0 {
		return input
	}

	i := bytes.Index(input, sep)
	if i == -1 {
		return input
	}

	copyEnd := i

	for i != len(input) {
		i2 := bytes.Index(input[i+len(sep):], sep)
		if i2 == -1 {
			i2 = len(input)
		} else {
			i2 += i + len(sep)
		}

		copyEnd += copy(input[copyEnd:], input[i+len(sep):i2])
		i = i2
	}

	return input[:copyEnd]
}

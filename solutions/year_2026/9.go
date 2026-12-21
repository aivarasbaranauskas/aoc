package year_2026

import (
	"bytes"
	"strconv"

	"github.com/aivarasbaranauskas/aoc/internal/_matrix"
)

func init() {
	Solutions[9] = &Day9{}
}

type Day9 struct {
	m2tmp [][]byte
}

type day9Connectivity struct {
	left, right, top, bottom int
}

func (d *Day9) Part1(input []byte) string {
	m := bytes.Split(input, []byte{'\n'})

	d.deduce(m)
	cost := d.calcCost(m)

	return strconv.Itoa(cost)
}

func (d *Day9) Part2(input []byte) string {
	m := bytes.Split(input, []byte{'\n'})

	d.fill(m)
	cost := d.calcCost(m)

	return strconv.Itoa(cost)
}

func (d *Day9) calcCost(m [][]byte) int {
	cost := 0

	for rowI, row := range m {
		for colI, c := range row {
			cellCost := 0
			switch c {
			case '|':
				cellCost = 2
			case '-':
				cellCost = 3
			case 'F':
				cellCost = 5
			case '7':
				cellCost = 7
			case 'L':
				cellCost = 11
			case 'J':
				cellCost = 13
			}
			factor := 1 + rowI + colI*1000
			cost += factor * cellCost
		}
	}

	return cost
}

func (d *Day9) deduce(m [][]byte) {
	success := true
	for success {
		success = false

		for i, row := range m {
			for j, c := range row {
				if c != '.' {
					continue
				}

				conn := d.checkConnectivity(m, i, j, row)

				if (conn.top == 1 && conn.bottom == 1) || (conn.left == -1 && conn.right == -1) {
					m[i][j] = '|'
					success = true
					continue
				}

				if (conn.top == -1 && conn.bottom == -1) || (conn.left == 1 && conn.right == 1) {
					m[i][j] = '-'
					success = true
					continue
				}

				if (conn.top == 1 && conn.left == 1) || (conn.bottom == -1 && conn.right == -1) {
					m[i][j] = 'J'
					success = true
					continue
				}

				if (conn.top == -1 && conn.left == -1) || (conn.bottom == 1 && conn.right == 1) {
					m[i][j] = 'F'
					success = true
					continue
				}

				if (conn.top == 1 && conn.right == 1) || (conn.bottom == -1 && conn.left == -1) {
					m[i][j] = 'L'
					success = true
					continue
				}

				if (conn.top == -1 && conn.right == -1) || (conn.bottom == 1 && conn.left == 1) {
					m[i][j] = '7'
					success = true
				}
			}
		}
	}
}

func (d *Day9) fill(m [][]byte) {
	d.deduce(m)

	success := true
	for success {
		success = false

		for i, row := range m {
			for j, c := range row {
				if c != '.' {
					continue
				}

				conn := d.checkConnectivity(m, i, j, row)

				if conn.top != 1 && conn.right != 1 && conn.bottom != 1 && conn.left != 1 {
					// No forced connection
					continue
				}

				var _J, _L, _F, _7, _v, _h bool
				if conn.top != -1 && conn.bottom != -1 && conn.left != 1 && conn.right != 1 {
					_v = d.canBePlaced(m, i, j, '|')
				}
				if conn.left != -1 && conn.right != -1 && conn.top != 1 && conn.bottom != 1 {
					_h = d.canBePlaced(m, i, j, '-')
				}
				if conn.left != -1 && conn.top != -1 && conn.right != 1 && conn.bottom != 1 {
					_J = d.canBePlaced(m, i, j, 'J')
				}
				if conn.right != -1 && conn.top != -1 && conn.left != 1 && conn.bottom != 1 {
					_L = d.canBePlaced(m, i, j, 'L')
				}
				if conn.right != -1 && conn.bottom != -1 && conn.left != 1 && conn.top != 1 {
					_F = d.canBePlaced(m, i, j, 'F')
				}
				if conn.left != -1 && conn.bottom != -1 && conn.right != 1 && conn.top != 1 {
					_7 = d.canBePlaced(m, i, j, '7')
				}

				if _J && !_L && !_F && !_7 && !_v && !_h {
					m[i][j] = 'J'
				}
				if !_J && _L && !_F && !_7 && !_v && !_h {
					m[i][j] = 'L'
				}
				if !_J && !_L && _F && !_7 && !_v && !_h {
					m[i][j] = 'F'
				}
				if !_J && !_L && !_F && _7 && !_v && !_h {
					m[i][j] = '7'
				}
				if !_J && !_L && !_F && !_7 && _v && !_h {
					m[i][j] = '|'
				}
				if !_J && !_L && !_F && !_7 && !_v && _h {
					m[i][j] = '-'
				}

				if m[i][j] != '.' {
					success = true
					d.deduce(m)
				}
			}
		}
	}
}

func (d *Day9) canBePlaced(m [][]byte, i, j int, c byte) bool {
	if d.m2tmp == nil {
		d.m2tmp = _matrix.New[byte](len(m), len(m[0]))
	}

	// reuse!
	for x := range m {
		copy(d.m2tmp[x], m[x])
	}
	m = d.m2tmp

	m[i][j] = c
	loopCount, hasErrors := d.deduceWithLoopCheck(m)
	if hasErrors {
		return false
	}

	full := true
Loop:
	for _, row := range m {
		for _, c := range row {
			if c == '.' {
				full = false
				break Loop
			}
		}
	}

	return (full && loopCount == 1) || (!full && loopCount == 0)
}

func (d *Day9) deduceWithLoopCheck(m [][]byte) (loopCount int, hasErrors bool) {
	success := true

	for success {
		success = false

		for i, row := range m {
			for j, c := range row {
				if c != '.' {
					continue
				}

				conn := d.checkConnectivity(m, i, j, row)
				var ctNeg int
				var ctPos int
				if conn.top == -1 {
					ctNeg++
				} else if conn.top == 1 {
					ctPos++
				}
				if conn.bottom == -1 {
					ctNeg++
				} else if conn.bottom == 1 {
					ctPos++
				}
				if conn.left == -1 {
					ctNeg++
				} else if conn.left == 1 {
					ctPos++
				}
				if conn.right == -1 {
					ctNeg++
				} else if conn.right == 1 {
					ctPos++
				}

				if ctNeg > 2 || ctPos > 2 {
					// Can not place anything
					hasErrors = true
					return
				}

				if (conn.top == 1 && conn.bottom == 1) || (conn.left == -1 && conn.right == -1) {
					m[i][j] = '|'
					success = true
					if d.checkIfLoops(m, i, j, '|') {
						loopCount++
					}
					continue
				}

				if (conn.top == -1 && conn.bottom == -1) || (conn.left == 1 && conn.right == 1) {
					m[i][j] = '-'
					success = true
					if d.checkIfLoops(m, i, j, '-') {
						loopCount++
					}
					continue
				}

				if (conn.top == 1 && conn.left == 1) || (conn.bottom == -1 && conn.right == -1) {
					m[i][j] = 'J'
					success = true
					if d.checkIfLoops(m, i, j, 'J') {
						loopCount++
					}
					continue
				}

				if (conn.top == -1 && conn.left == -1) || (conn.bottom == 1 && conn.right == 1) {
					m[i][j] = 'F'
					success = true
					if d.checkIfLoops(m, i, j, 'F') {
						loopCount++
					}
					continue
				}

				if (conn.top == 1 && conn.right == 1) || (conn.bottom == -1 && conn.left == -1) {
					m[i][j] = 'L'
					if d.checkIfLoops(m, i, j, 'L') {
						loopCount++
					}
					success = true
					continue
				}

				if (conn.top == -1 && conn.right == -1) || (conn.bottom == 1 && conn.left == 1) {
					m[i][j] = '7'
					if d.checkIfLoops(m, i, j, '7') {
						loopCount++
					}
					success = true
				}
			}
		}
	}

	return
}

func (d *Day9) checkIfLoops(m [][]byte, i, j int, c byte) bool {
	var curr, prew [2]int
	prew[0] = i
	prew[1] = j
	// go clockwise
	switch c {
	case 'F', '-':
		curr[0] = i
		curr[1] = j + 1
	case '7':
		curr[0] = i + 1
		curr[1] = j
	case 'J':
		curr[0] = i
		curr[1] = j - 1
	case 'L', '|':
		curr[0] = i - 1
		curr[1] = j
	}

	for {
		if m[curr[0]][curr[1]] == '.' {
			return false
		}
		if curr[0] == i && curr[1] == j {
			return true
		}

		switch m[curr[0]][curr[1]] {
		case 'F':
			if curr[0] == prew[0] {
				// down next
				prew, curr = curr, [2]int{
					curr[0] + 1,
					curr[1],
				}
			} else {
				// right next
				prew, curr = curr, [2]int{
					curr[0],
					curr[1] + 1,
				}
			}
		case '7':
			if curr[0] == prew[0] {
				// down next
				prew, curr = curr, [2]int{
					curr[0] + 1,
					curr[1],
				}
			} else {
				// left next
				prew, curr = curr, [2]int{
					curr[0],
					curr[1] - 1,
				}
			}
		case 'J':
			if curr[0] == prew[0] {
				// up next
				prew, curr = curr, [2]int{
					curr[0] - 1,
					curr[1],
				}
			} else {
				// left next
				prew, curr = curr, [2]int{
					curr[0],
					curr[1] - 1,
				}
			}
		case 'L':
			if curr[0] == prew[0] {
				// up next
				prew, curr = curr, [2]int{
					curr[0] - 1,
					curr[1],
				}
			} else {
				// right next
				prew, curr = curr, [2]int{
					curr[0],
					curr[1] + 1,
				}
			}
		case '-':
			prew, curr = curr, [2]int{
				curr[0],
				2*curr[1] - prew[1],
			}
		case '|':
			prew, curr = curr, [2]int{
				2*curr[0] - prew[0],
				curr[1],
			}
		}
	}
}

func (d *Day9) checkConnectivity(m [][]byte, i, j int, row []byte) (conn day9Connectivity) {
	if i == 0 || m[i-1][j] == '#' || m[i-1][j] == 'L' || m[i-1][j] == 'J' || m[i-1][j] == '-' {
		conn.top = -1
	} else if m[i-1][j] == 'F' || m[i-1][j] == '7' || m[i-1][j] == '|' {
		conn.top = 1
	}

	if i == len(m)-1 || m[i+1][j] == '#' || m[i+1][j] == 'F' || m[i+1][j] == '7' || m[i+1][j] == '-' {
		conn.bottom = -1
	} else if m[i+1][j] == 'L' || m[i+1][j] == 'J' || m[i+1][j] == '|' {
		conn.bottom = 1
	}

	if j == 0 || m[i][j-1] == '#' || m[i][j-1] == '7' || m[i][j-1] == 'J' || m[i][j-1] == '|' {
		conn.left = -1
	} else if m[i][j-1] == 'L' || m[i][j-1] == 'F' || m[i][j-1] == '-' {
		conn.left = 1
	}

	if j == len(row)-1 || m[i][j+1] == '#' || m[i][j+1] == 'L' || m[i][j+1] == 'F' || m[i][j+1] == '|' {
		conn.right = -1
	} else if m[i][j+1] == '7' || m[i][j+1] == 'J' || m[i][j+1] == '-' {
		conn.right = 1
	}

	return
}

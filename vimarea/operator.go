package vimarea

import (
	"strings"
	"unicode"
)

type register struct {
	text     string
	linewise bool
}

func (r register) isEmpty() bool {
	if r.linewise {
		return false
	}
	return r.text == ""
}

func comparePos(a, b pos) int {
	if a.row != b.row {
		if a.row < b.row {
			return -1
		}
		return 1
	}
	if a.col < b.col {
		return -1
	}
	if a.col > b.col {
		return 1
	}
	return 0
}

func orderPositions(a, b pos) (pos, pos) {
	if comparePos(a, b) <= 0 {
		return a, b
	}
	return b, a
}

func trimLeadingSpaces(line []rune) []rune {
	idx := 0
	for idx < len(line) {
		if !unicode.IsSpace(line[idx]) {
			break
		}
		idx++
	}
	return line[idx:]
}

func needsJoinSpace(cur, next []rune) bool {
	if len(cur) == 0 {
		return false
	}
	if len(next) == 0 {
		return false
	}
	return !unicode.IsSpace(cur[len(cur)-1])
}

func splitRunes(s string) [][]rune {
	var lines [][]rune
	for part := range strings.SplitSeq(s, "\n") {
		lines = append(lines, []rune(part))
	}
	if len(lines) == 0 {
		return [][]rune{{}}
	}
	return lines
}

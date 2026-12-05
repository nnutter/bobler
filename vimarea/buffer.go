package vimarea

import (
	"slices"
	"strings"
)

type pos struct {
	row int
	col int
}

type buffer struct {
	lines      [][]rune
	cursor     pos
	desiredCol int
}

func (b *buffer) backspace() bool {
	b.clampCursor(true)
	if b.cursor.col > 0 {
		line := b.lines[b.cursor.row]
		b.lines[b.cursor.row] = slices.Delete(line, b.cursor.col-1, b.cursor.col)
		b.cursor.col--
		b.desiredCol = b.cursor.col
		return true
	}
	if b.cursor.row == 0 {
		return false
	}
	prevRow := b.cursor.row - 1
	joinCol := len(b.lines[prevRow])
	b.lines[prevRow] = append(b.lines[prevRow], b.lines[b.cursor.row]...)
	b.lines = slices.Delete(b.lines, b.cursor.row, b.cursor.row+1)
	b.cursor = pos{row: prevRow, col: joinCol}
	b.desiredCol = joinCol
	return true
}

func (b *buffer) clampCursor(insert bool) {
	if len(b.lines) == 0 {
		b.lines = [][]rune{{}}
	}
	b.cursor.row = clampInt(b.cursor.row, 0, len(b.lines)-1)
	maxCol := maxColForLine(b.lines[b.cursor.row], insert)
	b.cursor.col = clampInt(b.cursor.col, 0, maxCol)
}

func (b *buffer) deleteAtCursor() bool {
	b.clampCursor(true)
	line := b.lines[b.cursor.row]
	if b.cursor.col < len(line) {
		b.lines[b.cursor.row] = slices.Delete(line, b.cursor.col, b.cursor.col+1)
		b.desiredCol = b.cursor.col
		return true
	}
	if b.cursor.row+1 >= len(b.lines) {
		return false
	}
	b.lines[b.cursor.row] = append(line, b.lines[b.cursor.row+1]...)
	b.lines = slices.Delete(b.lines, b.cursor.row+1, b.cursor.row+2)
	b.desiredCol = b.cursor.col
	return true
}

func (b *buffer) hasRow(row int) bool {
	if row < 0 {
		return false
	}
	return row < len(b.lines)
}

func (b *buffer) insertNewline() {
	b.clampCursor(true)
	line := b.lines[b.cursor.row]
	before := slices.Clone(line[:b.cursor.col])
	after := slices.Clone(line[b.cursor.col:])
	b.lines[b.cursor.row] = before
	b.lines = slices.Insert(b.lines, b.cursor.row+1, after)
	b.cursor = pos{row: b.cursor.row + 1, col: 0}
	b.desiredCol = 0
}

func (b *buffer) insertRunes(runes []rune) {
	if len(runes) == 0 {
		return
	}
	b.clampCursor(true)
	line := b.lines[b.cursor.row]
	b.lines[b.cursor.row] = slices.Insert(line, b.cursor.col, runes...)
	b.cursor.col += len(runes)
	b.desiredCol = b.cursor.col
}

func (b *buffer) insertString(s string) {
	if s == "" {
		return
	}
	normalized := normalizeNewlines(s)
	first := true
	for part := range strings.SplitSeq(normalized, "\n") {
		if !first {
			b.insertNewline()
		}
		first = false
		b.insertRunes([]rune(part))
	}
}

func (b *buffer) isEmpty() bool {
	if len(b.lines) != 1 {
		return false
	}
	return len(b.lines[0]) == 0
}

func (b *buffer) lineCount() int {
	return len(b.lines)
}

func (b *buffer) lineLen(row int) int {
	if !b.hasRow(row) {
		return 0
	}
	return len(b.lines[row])
}

func (b *buffer) moveDown(insert bool) {
	if b.cursor.row+1 >= len(b.lines) {
		return
	}
	b.cursor.row++
	maxCol := maxColForLine(b.lines[b.cursor.row], insert)
	b.cursor.col = clampInt(b.desiredCol, 0, maxCol)
}

func (b *buffer) moveLeft() {
	if b.cursor.col > 0 {
		b.cursor.col--
		b.desiredCol = b.cursor.col
	}
}

func (b *buffer) moveRight(insert bool) {
	maxCol := maxColForLine(b.lines[b.cursor.row], insert)
	if b.cursor.col < maxCol {
		b.cursor.col++
		b.desiredCol = b.cursor.col
	}
}

func (b *buffer) moveUp(insert bool) {
	if b.cursor.row == 0 {
		return
	}
	b.cursor.row--
	maxCol := maxColForLine(b.lines[b.cursor.row], insert)
	b.cursor.col = clampInt(b.desiredCol, 0, maxCol)
}

func (b *buffer) setCursor(row, col int, insert bool) {
	b.cursor = pos{row: row, col: col}
	b.clampCursor(insert)
	b.desiredCol = b.cursor.col
}

func (b *buffer) setText(s string) {
	normalized := normalizeNewlines(s)
	var lines [][]rune
	for part := range strings.SplitSeq(normalized, "\n") {
		lines = append(lines, []rune(part))
	}
	if len(lines) == 0 {
		lines = [][]rune{{}}
	}
	b.lines = lines
	b.cursor = pos{}
	b.desiredCol = 0
}

func (b *buffer) text() string {
	var sb strings.Builder
	for i, line := range b.lines {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(string(line))
	}
	return sb.String()
}

func newBuffer() buffer {
	return buffer{
		lines: [][]rune{{}},
	}
}

func maxColForLine(line []rune, insert bool) int {
	if insert {
		return len(line)
	}
	return max(0, len(line)-1)
}

func clampInt(v, lo, hi int) int {
	return min(max(v, lo), hi)
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

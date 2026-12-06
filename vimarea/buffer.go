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

func (b *buffer) cloneLines() [][]rune {
	out := make([][]rune, len(b.lines))
	for i, line := range b.lines {
		out[i] = slices.Clone(line)
	}
	return out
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

func (b *buffer) deleteCharRange(start, end pos, insert bool) string {
	yanked := b.extractCharRange(start, end)
	if start.row == end.row {
		line := b.lines[start.row]
		s := clampInt(start.col, 0, len(line))
		e := clampInt(end.col, s, len(line))
		b.lines[start.row] = slices.Delete(line, s, e)
		b.setCursor(start.row, s, insert)
		return yanked
	}

	head := slices.Clone(b.lines[start.row][:clampInt(start.col, 0, len(b.lines[start.row]))])
	tail := b.lines[end.row][clampInt(end.col, 0, len(b.lines[end.row])):]
	merged := append(head, tail...)
	b.lines = slices.Replace(b.lines, start.row, end.row+1, merged)
	b.setCursor(start.row, len(head), insert)
	return yanked
}

func (b *buffer) deleteLines(startRow, endRow int) string {
	yanked := b.extractLines(startRow, endRow)
	b.lines = slices.Delete(b.lines, startRow, endRow+1)
	if len(b.lines) == 0 {
		b.lines = [][]rune{{}}
	}
	row := clampInt(startRow, 0, len(b.lines)-1)
	b.setCursor(row, firstNonBlankCol(b.lines[row]), false)
	return yanked
}

func (b *buffer) extractCharRange(start, end pos) string {
	if start.row == end.row {
		line := b.lines[start.row]
		s := clampInt(start.col, 0, len(line))
		e := clampInt(end.col, s, len(line))
		return string(line[s:e])
	}

	var sb strings.Builder
	first := b.lines[start.row]
	sb.WriteString(string(first[clampInt(start.col, 0, len(first)):]))
	for r := start.row + 1; r < end.row; r++ {
		sb.WriteByte('\n')
		sb.WriteString(string(b.lines[r]))
	}
	sb.WriteByte('\n')
	last := b.lines[end.row]
	sb.WriteString(string(last[:clampInt(end.col, 0, len(last))]))
	return sb.String()
}

func (b *buffer) extractLines(startRow, endRow int) string {
	var sb strings.Builder
	for r := startRow; r <= endRow; r++ {
		if r > startRow {
			sb.WriteByte('\n')
		}
		sb.WriteString(string(b.lines[r]))
	}
	return sb.String()
}

func (b *buffer) findBackward(ch rune, till bool, count int) motionResult {
	line := b.lines[b.cursor.row]
	found := -1
	remaining := count
	for i := b.cursor.col - 1; i >= 0; i-- {
		if line[i] != ch {
			continue
		}
		remaining--
		if remaining == 0 {
			found = i
			break
		}
	}
	if found < 0 {
		return motionResult{}
	}
	if till {
		found++
	}
	return motionResult{
		target: pos{row: b.cursor.row, col: found},
		kind:   motionCharExclusive,
		ok:     true,
	}
}

func (b *buffer) findForward(ch rune, till bool, count int) motionResult {
	line := b.lines[b.cursor.row]
	col := b.cursor.col
	found := -1
	remaining := count
	for i := col + 1; i < len(line); i++ {
		if line[i] != ch {
			continue
		}
		remaining--
		if remaining == 0 {
			found = i
			break
		}
	}
	if found < 0 {
		return motionResult{}
	}
	if till {
		found--
	}
	return motionResult{
		target: pos{row: b.cursor.row, col: found},
		kind:   motionCharInclusive,
		ok:     true,
	}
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

func (b *buffer) joinLines(count int) bool {
	joins := max(1, count-1)
	if count == 1 {
		joins = 1
	}
	if b.cursor.row+1 >= len(b.lines) {
		return false
	}

	var joinCol int
	for range joins {
		if b.cursor.row+1 >= len(b.lines) {
			break
		}
		joinCol = b.joinWithNextLine()
	}
	b.setCursor(b.cursor.row, joinCol, false)
	return true
}

func (b *buffer) joinWithNextLine() int {
	cur := b.lines[b.cursor.row]
	next := trimLeadingSpaces(b.lines[b.cursor.row+1])

	joinCol := len(cur)
	if needsJoinSpace(cur, next) {
		cur = append(cur, ' ')
	}
	cur = append(cur, next...)
	b.lines[b.cursor.row] = cur
	b.lines = slices.Delete(b.lines, b.cursor.row+1, b.cursor.row+2)
	return joinCol
}

func (b *buffer) lastPos() pos {
	lastRow := len(b.lines) - 1
	return pos{row: lastRow, col: maxColForLine(b.lines[lastRow], false)}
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

func (b *buffer) motionDown(count int) motionResult {
	row := min(len(b.lines)-1, b.cursor.row+count)
	col := clampInt(b.desiredCol, 0, maxColForLine(b.lines[row], false))
	return motionResult{
		target:          pos{row: row, col: col},
		kind:            motionLinewise,
		ok:              true,
		preserveDesired: true,
	}
}

func (b *buffer) motionFindChar(spec findSpec, count int) motionResult {
	if !spec.isSet() {
		return motionResult{}
	}
	if spec.isForward() {
		return b.findForward(spec.ch, spec.kind == 't', count)
	}
	return b.findBackward(spec.ch, spec.kind == 'T', count)
}

func (b *buffer) motionFirstNonBlank() motionResult {
	col := firstNonBlankCol(b.lines[b.cursor.row])
	return motionResult{
		target: pos{row: b.cursor.row, col: col},
		kind:   motionCharExclusive,
		ok:     true,
	}
}

func (b *buffer) motionGotoLine(lineNum int) motionResult {
	row := clampInt(lineNum-1, 0, len(b.lines)-1)
	col := firstNonBlankCol(b.lines[row])
	return motionResult{
		target: pos{row: row, col: col},
		kind:   motionLinewise,
		ok:     true,
	}
}

func (b *buffer) motionLeft(count int) motionResult {
	col := max(0, b.cursor.col-count)
	return motionResult{
		target: pos{row: b.cursor.row, col: col},
		kind:   motionCharExclusive,
		ok:     true,
	}
}

func (b *buffer) motionLineEnd(count int) motionResult {
	row := min(len(b.lines)-1, b.cursor.row+max(0, count-1))
	col := maxColForLine(b.lines[row], false)
	return motionResult{
		target: pos{row: row, col: col},
		kind:   motionCharInclusive,
		ok:     true,
	}
}

func (b *buffer) motionLineStart() motionResult {
	return motionResult{
		target: pos{row: b.cursor.row, col: 0},
		kind:   motionCharExclusive,
		ok:     true,
	}
}

func (b *buffer) motionRight(count int) motionResult {
	maxCol := maxColForLine(b.lines[b.cursor.row], false)
	col := min(maxCol, b.cursor.col+count)
	return motionResult{
		target: pos{row: b.cursor.row, col: col},
		kind:   motionCharExclusive,
		ok:     true,
	}
}

func (b *buffer) motionUp(count int) motionResult {
	row := max(0, b.cursor.row-count)
	col := clampInt(b.desiredCol, 0, maxColForLine(b.lines[row], false))
	return motionResult{
		target:          pos{row: row, col: col},
		kind:            motionLinewise,
		ok:              true,
		preserveDesired: true,
	}
}

func (b *buffer) motionWordBackward(count int, bigWord bool) motionResult {
	cur := b.cursor
	for range count {
		cur = b.stepWordBackward(cur, bigWord)
	}
	return motionResult{
		target: cur,
		kind:   motionCharExclusive,
		ok:     true,
	}
}

func (b *buffer) motionWordEnd(count int, bigWord bool) motionResult {
	cur := b.cursor
	for range count {
		cur = b.stepWordEnd(cur, bigWord)
	}
	return motionResult{
		target: cur,
		kind:   motionCharInclusive,
		ok:     true,
	}
}

func (b *buffer) motionWordForward(count int, bigWord bool) motionResult {
	cur := b.cursor
	for range count {
		cur = b.stepWordForward(cur, bigWord)
	}
	return motionResult{
		target: cur,
		kind:   motionCharExclusive,
		ok:     true,
	}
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

func (b *buffer) nextCharPos(p pos) (int, int, bool) {
	line := b.lines[p.row]
	if p.col+1 < len(line) {
		return p.row, p.col + 1, true
	}
	if p.row+1 >= len(b.lines) {
		return 0, 0, false
	}
	return p.row + 1, 0, true
}

func (b *buffer) nextLineWordStart(row int, bigWord bool) pos {
	for next := row + 1; next < len(b.lines); next++ {
		line := b.lines[next]
		if len(line) == 0 {
			return pos{row: next, col: 0}
		}
		for col, r := range line {
			if classifyRune(r, bigWord) != classSpace {
				return pos{row: next, col: col}
			}
		}
	}
	lastRow := len(b.lines) - 1
	return pos{row: lastRow, col: maxColForLine(b.lines[lastRow], false)}
}

func (b *buffer) openLineAbove() {
	b.lines = slices.Insert(b.lines, b.cursor.row, []rune{})
	b.cursor.col = 0
	b.desiredCol = 0
}

func (b *buffer) openLineBelow() {
	b.lines = slices.Insert(b.lines, b.cursor.row+1, []rune{})
	b.cursor = pos{row: b.cursor.row + 1, col: 0}
	b.desiredCol = 0
}

func (b *buffer) prevCharPos(p pos) (int, int, bool) {
	if p.col > 0 {
		return p.row, p.col - 1, true
	}
	if p.row == 0 {
		return 0, 0, false
	}
	prevRow := p.row - 1
	return prevRow, maxColForLine(b.lines[prevRow], false), true
}

func (b *buffer) putCharwise(text string, count int, after bool) {
	repeated := strings.Repeat(text, count)
	if repeated == "" {
		return
	}

	insertCol := b.cursor.col
	if after {
		if b.lineLen(b.cursor.row) > 0 {
			insertCol++
		}
	}
	b.cursor.col = insertCol
	b.insertString(repeated)
	if b.cursor.col > 0 {
		b.cursor.col--
	}
	b.clampCursor(false)
	b.desiredCol = b.cursor.col
}

func (b *buffer) putLinewise(text string, count int, after bool) {
	srcLines := splitRunes(text)
	inserted := make([][]rune, 0, len(srcLines)*count)
	for range count {
		for _, line := range srcLines {
			inserted = append(inserted, slices.Clone(line))
		}
	}

	insertRow := b.cursor.row
	if after {
		insertRow++
	}
	b.lines = slices.Insert(b.lines, insertRow, inserted...)
	b.setCursor(insertRow, firstNonBlankCol(b.lines[insertRow]), false)
}

func (b *buffer) replaceChars(ch rune, count int) bool {
	line := b.lines[b.cursor.row]
	endCol := b.cursor.col + count
	if endCol > len(line) {
		return false
	}
	for i := b.cursor.col; i < endCol; i++ {
		line[i] = ch
	}
	b.setCursor(b.cursor.row, endCol-1, false)
	return true
}

func (b *buffer) replaceLinesWithEmpty(startRow, endRow int) string {
	yanked := b.extractLines(startRow, endRow)
	b.lines = slices.Replace(b.lines, startRow, endRow+1, []rune{})
	b.setCursor(startRow, 0, true)
	return yanked
}

func (b *buffer) restore(snap snapshot) {
	lines := make([][]rune, len(snap.lines))
	for i, line := range snap.lines {
		lines[i] = slices.Clone(line)
	}
	if len(lines) == 0 {
		lines = [][]rune{{}}
	}
	b.lines = lines
	b.cursor = snap.cursor
	b.clampCursor(false)
	b.desiredCol = b.cursor.col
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

func (b *buffer) snapshot() snapshot {
	return snapshot{
		lines:  b.cloneLines(),
		cursor: b.cursor,
	}
}

func (b *buffer) stepWordBackward(p pos, bigWord bool) pos {
	row, col, ok := b.prevCharPos(p)
	if !ok {
		return pos{row: 0, col: 0}
	}

	for {
		line := b.lines[row]
		if len(line) == 0 {
			return pos{row: row, col: 0}
		}
		if classifyRune(line[col], bigWord) != classSpace {
			break
		}
		nextRow, nextCol, hasPrev := b.prevCharPos(pos{row: row, col: col})
		if !hasPrev {
			return pos{row: 0, col: 0}
		}
		row, col = nextRow, nextCol
	}

	line := b.lines[row]
	targetClass := classifyRune(line[col], bigWord)
	for hasClassAt(line, col-1, targetClass, bigWord) {
		col--
	}
	return pos{row: row, col: col}
}

func (b *buffer) stepWordEnd(p pos, bigWord bool) pos {
	row, col, ok := b.nextCharPos(p)
	if !ok {
		return b.lastPos()
	}

	for {
		line := b.lines[row]
		if isNonSpaceAt(line, col, bigWord) {
			break
		}
		nextRow, nextCol, hasNext := b.nextCharPos(pos{row: row, col: col})
		if !hasNext {
			return b.lastPos()
		}
		row, col = nextRow, nextCol
	}

	line := b.lines[row]
	targetClass := classifyRune(line[col], bigWord)
	for hasClassAt(line, col+1, targetClass, bigWord) {
		col++
	}
	return pos{row: row, col: col}
}

func (b *buffer) stepWordForward(p pos, bigWord bool) pos {
	line := b.lines[p.row]
	col := p.col

	if col < len(line) {
		startClass := classifyRune(line[col], bigWord)
		if startClass != classSpace {
			for hasClassAt(line, col, startClass, bigWord) {
				col++
			}
		}
		for hasClassAt(line, col, classSpace, bigWord) {
			col++
		}
		if col < len(line) {
			return pos{row: p.row, col: col}
		}
	}

	return b.nextLineWordStart(p.row, bigWord)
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

func hasClassAt(line []rune, col int, want charClass, bigWord bool) bool {
	if col < 0 {
		return false
	}
	if col >= len(line) {
		return false
	}
	return classifyRune(line[col], bigWord) == want
}

func isNonSpaceAt(line []rune, col int, bigWord bool) bool {
	if col < 0 {
		return false
	}
	if col >= len(line) {
		return false
	}
	return classifyRune(line[col], bigWord) != classSpace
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

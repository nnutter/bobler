package vimarea

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	defaultWidth  = 40
	defaultHeight = 6
	tabWidth      = 4
)

// Mode represents the active Vim editing mode.
type Mode int

const (
	// ModeNormal interprets keys as Vim motions, operators, and commands.
	ModeNormal Mode = iota
	// ModeInsert inserts typed characters directly into the buffer.
	ModeInsert
)

// String returns the uppercase name of the mode.
func (m Mode) String() string {
	switch m {
	case ModeNormal:
		return "NORMAL"
	case ModeInsert:
		return "INSERT"
	default:
		return "UNKNOWN"
	}
}

// Option configures a [Model] during construction with [New].
type Option func(*Model)

// WithMode sets the initial editing mode (defaults to [ModeNormal]).
func WithMode(mode Mode) Option {
	return func(m *Model) {
		m.mode = mode
	}
}

// WithWidth sets the initial viewport width in terminal cells.
func WithWidth(width int) Option {
	return func(m *Model) {
		m.width = max(1, width)
	}
}

// WithHeight sets the initial viewport height in display rows.
func WithHeight(height int) Option {
	return func(m *Model) {
		m.height = max(1, height)
	}
}

// WithPlaceholder sets the placeholder text displayed when the buffer is empty.
func WithPlaceholder(placeholder string) Option {
	return func(m *Model) {
		m.placeholder = placeholder
	}
}

// WithLineNumbers enables or disables the line-number gutter.
func WithLineNumbers(show bool) Option {
	return func(m *Model) {
		m.showLineNumbers = show
	}
}

// WithStyles sets the focused, blurred, and cursor styles.
func WithStyles(styles Styles) Option {
	return func(m *Model) {
		m.styles = styles
	}
}

// Model is a Bubble Tea v2 multi-line text entry component with Vim modal editing.
type Model struct {
	buf             buffer
	mode            Mode
	focused         bool
	width           int
	height          int
	yOffset         int
	placeholder     string
	showLineNumbers bool
	styles          Styles
}

// Blur removes input focus from the text area.
func (m *Model) Blur() {
	m.focused = false
}

// Column returns the zero-based rune column of the cursor.
func (m Model) Column() int {
	return m.buf.cursor.col
}

// Cursor returns the terminal cursor position and mode-aware shape relative to
// the top-left corner of the rendered view, or nil when blurred.
func (m Model) Cursor() *tea.Cursor {
	if !m.focused {
		return nil
	}

	contentWidth := m.contentWidth()
	rows := m.wrapLines(contentWidth)
	curRow, curX := m.cursorDisplayPos(rows, contentWidth)

	base := m.activeStyle().Base
	x := curX + m.gutterWidth() + base.GetMarginLeft() + base.GetBorderLeftSize() + base.GetPaddingLeft()
	y := (curRow - m.yOffset) + base.GetMarginTop() + base.GetBorderTopSize() + base.GetPaddingTop()

	c := tea.NewCursor(x, y)
	c.Color = m.styles.Cursor.Color
	c.Blink = m.styles.Cursor.Blink
	c.Shape = m.cursorShape()
	return c
}

// Focus gives input focus to the text area.
func (m *Model) Focus() tea.Cmd {
	m.focused = true
	return nil
}

// Focused reports whether the text area currently has input focus.
func (m Model) Focused() bool {
	return m.focused
}

// Height returns the configured viewport height in display rows.
func (m Model) Height() int {
	return m.height
}

// Line returns the zero-based line index of the cursor.
func (m Model) Line() int {
	return m.buf.cursor.row
}

// LineCount returns the total number of logical lines in the buffer.
func (m Model) LineCount() int {
	return m.buf.lineCount()
}

// Mode returns the current editing mode.
func (m Model) Mode() Mode {
	return m.mode
}

// Placeholder returns the placeholder string shown when the buffer is empty.
func (m Model) Placeholder() string {
	return m.placeholder
}

// Reset clears the buffer contents and resets cursor and scroll state.
func (m *Model) Reset() {
	m.SetValue("")
}

// SetHeight updates the viewport height and adjusts scroll offset.
func (m *Model) SetHeight(height int) {
	m.height = max(1, height)
	m.syncScroll()
}

// SetMode switches the editing mode and clamps the cursor for the target mode.
func (m *Model) SetMode(mode Mode) {
	m.mode = mode
	m.buf.clampCursor(mode == ModeInsert)
	m.syncScroll()
}

// SetPlaceholder sets the placeholder string shown when the buffer is empty.
func (m *Model) SetPlaceholder(placeholder string) {
	m.placeholder = placeholder
}

// SetShowLineNumbers enables or disables the line-number gutter.
func (m *Model) SetShowLineNumbers(show bool) {
	m.showLineNumbers = show
	m.syncScroll()
}

// SetStyles updates the component [Styles].
func (m *Model) SetStyles(styles Styles) {
	m.styles = styles
}

// SetValue replaces the buffer contents and resets the cursor to line 0, column 0.
func (m *Model) SetValue(s string) {
	m.buf.setText(s)
	m.buf.clampCursor(m.mode == ModeInsert)
	m.yOffset = 0
}

// SetWidth updates the viewport width and adjusts scroll offset.
func (m *Model) SetWidth(width int) {
	m.width = max(1, width)
	m.syncScroll()
}

// ShowLineNumbers reports whether the line-number gutter is enabled.
func (m Model) ShowLineNumbers() bool {
	return m.showLineNumbers
}

// Styles returns the current [Styles].
func (m Model) Styles() Styles {
	return m.styles
}

// Update processes Bubble Tea messages when the component is focused.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.PasteMsg:
		if m.mode == ModeInsert {
			m.buf.insertString(msg.Content)
		}
	case tea.KeyPressMsg:
		if m.mode == ModeInsert {
			m.handleInsertKey(msg)
		}
	}

	m.syncScroll()
	return m, nil
}

// Value returns the full buffer contents with lines joined by '\n'.
func (m Model) Value() string {
	return m.buf.text()
}

// View renders the text area as a styled string.
func (m Model) View() string {
	style := m.activeStyle()
	gutterWidth := m.gutterWidth()
	contentWidth := m.contentWidth()
	rows := m.wrapLines(contentWidth)

	var out strings.Builder
	for i := range m.height {
		if i > 0 {
			out.WriteByte('\n')
		}
		displayIdx := m.yOffset + i
		out.WriteString(m.renderDisplayRow(rows, displayIdx, gutterWidth, contentWidth, style))
	}

	return style.Base.Render(out.String())
}

// Width returns the configured viewport width in terminal cells.
func (m Model) Width() int {
	return m.width
}

func (m Model) activeStyle() StyleState {
	if m.focused {
		return m.styles.Focused
	}
	return m.styles.Blurred
}

func (m Model) contentWidth() int {
	base := m.activeStyle().Base
	frame := base.GetHorizontalFrameSize()
	return max(1, m.width-frame-m.gutterWidth())
}

func (m Model) cursorDisplayPos(rows []displayRow, contentWidth int) (int, int) {
	for idx, row := range rows {
		if row.lineIdx != m.buf.cursor.row {
			continue
		}
		if !m.cursorInDisplayRow(rows, idx) {
			continue
		}
		prefixEnd := clampInt(m.buf.cursor.col-row.startCol, 0, len(row.runes))
		x := runesDisplayWidth(row.runes[:prefixEnd])
		if x >= contentWidth {
			x = contentWidth - 1
		}
		return idx, x
	}
	return 0, 0
}

func (m Model) cursorInDisplayRow(rows []displayRow, idx int) bool {
	row := rows[idx]
	if m.buf.cursor.col < row.endCol {
		return true
	}
	if idx+1 >= len(rows) {
		return true
	}
	return rows[idx+1].lineIdx != row.lineIdx
}

func (m Model) cursorShape() tea.CursorShape {
	if m.mode == ModeInsert {
		return m.styles.Cursor.InsertShape
	}
	return m.styles.Cursor.NormalShape
}

func (m *Model) exitInsertMode() {
	m.mode = ModeNormal
	if m.buf.cursor.col > 0 {
		m.buf.cursor.col--
	}
	m.buf.clampCursor(false)
	m.buf.desiredCol = m.buf.cursor.col
}

func (m Model) gutterWidth() int {
	if !m.showLineNumbers {
		return 0
	}
	digits := max(2, len(strconv.Itoa(m.buf.lineCount())))
	return digits + 1
}

func (m *Model) handleInsertKey(msg tea.KeyPressMsg) {
	key := msg.String()
	if m.handleInsertNavKey(key) {
		return
	}
	switch key {
	case "esc", "ctrl+[":
		m.exitInsertMode()
	case "enter":
		m.buf.insertNewline()
	case "backspace", "ctrl+h":
		m.buf.backspace()
	case "delete":
		m.buf.deleteAtCursor()
	case "tab":
		m.buf.insertRunes([]rune{'\t'})
	default:
		if msg.Text != "" {
			m.buf.insertRunes([]rune(msg.Text))
		}
	}
}

func (m *Model) handleInsertNavKey(key string) bool {
	switch key {
	case "left":
		m.buf.moveLeft()
	case "right":
		m.buf.moveRight(true)
	case "up":
		m.buf.moveUp(true)
	case "down":
		m.buf.moveDown(true)
	case "home":
		m.buf.setCursor(m.buf.cursor.row, 0, true)
	case "end":
		m.buf.setCursor(m.buf.cursor.row, m.buf.lineLen(m.buf.cursor.row), true)
	default:
		return false
	}
	return true
}

func (m Model) renderDisplayRow(
	rows []displayRow,
	displayIdx int,
	gutterWidth int,
	contentWidth int,
	style StyleState,
) string {
	if displayIdx >= len(rows) {
		return m.renderEndOfBufferRow(gutterWidth, style)
	}

	row := rows[displayIdx]
	isCursorLine := row.lineIdx == m.buf.cursor.row
	gutter := m.renderGutter(row, gutterWidth, isCursorLine, style)

	if m.shouldRenderPlaceholder(displayIdx) {
		text := truncateToWidth(m.placeholder, contentWidth)
		return gutter + style.Placeholder.Inline(true).Render(text)
	}

	text := expandTabs(row.runes)
	textStyle := style.Text
	if isCursorLine {
		textStyle = textStyle.Inherit(style.CursorLine)
	}
	return gutter + textStyle.Inline(true).Render(text)
}

func (m Model) renderEndOfBufferRow(gutterWidth int, style StyleState) string {
	var prefix string
	if gutterWidth > 0 {
		prefix = strings.Repeat(" ", gutterWidth)
	}
	return prefix + style.EndOfBuffer.Inline(true).Render("~")
}

func (m Model) renderGutter(row displayRow, gutterWidth int, isCursorLine bool, style StyleState) string {
	if gutterWidth == 0 {
		return ""
	}
	if !row.isFirst {
		return strings.Repeat(" ", gutterWidth)
	}
	numStyle := style.LineNumber
	if isCursorLine {
		numStyle = style.CursorLineNumber
	}
	label := fmt.Sprintf("%*d ", gutterWidth-1, row.lineIdx+1)
	return numStyle.Inline(true).Render(label)
}

func (m Model) shouldRenderPlaceholder(displayIdx int) bool {
	if displayIdx != 0 {
		return false
	}
	if m.placeholder == "" {
		return false
	}
	return m.buf.isEmpty()
}

func (m *Model) syncScroll() {
	contentWidth := m.contentWidth()
	rows := m.wrapLines(contentWidth)
	curRow, _ := m.cursorDisplayPos(rows, contentWidth)

	if curRow < m.yOffset {
		m.yOffset = curRow
	}
	if curRow >= m.yOffset+m.height {
		m.yOffset = curRow - m.height + 1
	}
	maxOffset := max(0, len(rows)-m.height)
	m.yOffset = clampInt(m.yOffset, 0, maxOffset)
}

func (m Model) wrapLines(contentWidth int) []displayRow {
	rows := make([]displayRow, 0, len(m.buf.lines))
	for lineIdx, line := range m.buf.lines {
		rows = append(rows, wrapLine(lineIdx, line, contentWidth)...)
	}
	return rows
}

// New creates a new [Model] with default settings and applies any options.
func New(opts ...Option) Model {
	m := Model{
		buf:    newBuffer(),
		mode:   ModeNormal,
		width:  defaultWidth,
		height: defaultHeight,
		styles: DefaultStyles(true),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&m)
		}
	}
	m.buf.clampCursor(m.mode == ModeInsert)
	return m
}

type displayRow struct {
	lineIdx  int
	startCol int
	endCol   int
	isFirst  bool
	runes    []rune
}

func wrapLine(lineIdx int, line []rune, contentWidth int) []displayRow {
	if len(line) == 0 {
		return []displayRow{{lineIdx: lineIdx, isFirst: true}}
	}

	var rows []displayRow
	var start, width int
	for i, r := range line {
		rw := runeDisplayWidth(r)
		if shouldWrapRow(width, rw, contentWidth, i, start) {
			rows = append(rows, displayRow{
				lineIdx:  lineIdx,
				startCol: start,
				endCol:   i,
				isFirst:  start == 0,
				runes:    line[start:i],
			})
			start = i
			width = 0
		}
		width += rw
	}

	rows = append(rows, displayRow{
		lineIdx:  lineIdx,
		startCol: start,
		endCol:   len(line),
		isFirst:  start == 0,
		runes:    line[start:],
	})
	return rows
}

func shouldWrapRow(width, runeWidth, contentWidth, idx, start int) bool {
	if idx <= start {
		return false
	}
	return width+runeWidth > contentWidth
}

func runeDisplayWidth(r rune) int {
	if r == '\t' {
		return tabWidth
	}
	return lipgloss.Width(string(r))
}

func runesDisplayWidth(runes []rune) int {
	var w int
	for _, r := range runes {
		w += runeDisplayWidth(r)
	}
	return w
}

func expandTabs(runes []rune) string {
	var sb strings.Builder
	for _, r := range runes {
		if r == '\t' {
			sb.WriteString(strings.Repeat(" ", tabWidth))
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func truncateToWidth(s string, maxWidth int) string {
	var sb strings.Builder
	var w int
	for _, r := range s {
		rw := runeDisplayWidth(r)
		if w+rw > maxWidth {
			break
		}
		if r == '\t' {
			sb.WriteString(strings.Repeat(" ", tabWidth))
		} else {
			sb.WriteRune(r)
		}
		w += rw
	}
	return sb.String()
}

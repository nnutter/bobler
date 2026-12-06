package vimarea_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nnutter/bobler/vimarea"
)

func keyPress(code rune, text string) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code, Text: text})
}

func specialKey(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code})
}

func typeText(m vimarea.Model, s string) vimarea.Model {
	for _, r := range s {
		if r == '\n' {
			m, _ = m.Update(specialKey(tea.KeyEnter))
			continue
		}
		m, _ = m.Update(keyPress(r, string(r)))
	}
	return m
}

func TestNewDefaultsAndOptions(t *testing.T) {
	t.Parallel()

	m := vimarea.New()
	assert.Equal(t, vimarea.ModeNormal, m.Mode())
	assert.False(t, m.Focused())
	assert.Nil(t, m.Cursor())
	assert.Empty(t, m.Value())
	assert.Equal(t, 1, m.LineCount())
	assert.Equal(t, 0, m.Line())
	assert.Equal(t, 0, m.Column())

	configured := vimarea.New(
		vimarea.WithMode(vimarea.ModeInsert),
		vimarea.WithWidth(60),
		vimarea.WithHeight(10),
		vimarea.WithPlaceholder("Type here..."),
		vimarea.WithLineNumbers(true),
	)
	assert.Equal(t, vimarea.ModeInsert, configured.Mode())
	assert.Equal(t, 60, configured.Width())
	assert.Equal(t, 10, configured.Height())
	assert.Equal(t, "Type here...", configured.Placeholder())
	assert.True(t, configured.ShowLineNumbers())
}

func TestFocusBlurAndCursorShapes(t *testing.T) {
	t.Parallel()

	m := vimarea.New(vimarea.WithMode(vimarea.ModeNormal))
	assert.Nil(t, m.Cursor())

	// Blurred model ignores input.
	m, _ = m.Update(tea.PasteMsg{Content: "ignored"})
	assert.Empty(t, m.Value())

	m.Focus()
	require.True(t, m.Focused())
	cur := m.Cursor()
	require.NotNil(t, cur)
	assert.Equal(t, tea.CursorBlock, cur.Shape)
	assert.Equal(t, 0, cur.X)
	assert.Equal(t, 0, cur.Y)

	m.SetMode(vimarea.ModeInsert)
	cur = m.Cursor()
	require.NotNil(t, cur)
	assert.Equal(t, tea.CursorBar, cur.Shape)

	m.Blur()
	assert.False(t, m.Focused())
	assert.Nil(t, m.Cursor())
}

func TestInsertModeEditingAndEsc(t *testing.T) {
	t.Parallel()

	m := vimarea.New(vimarea.WithMode(vimarea.ModeInsert))
	m.Focus()

	m = typeText(m, "hello\nworld")
	assert.Equal(t, "hello\nworld", m.Value())
	assert.Equal(t, 1, m.Line())
	assert.Equal(t, 5, m.Column())

	// Backspace deletes character before cursor.
	m, _ = m.Update(specialKey(tea.KeyBackspace))
	assert.Equal(t, "hello\nworl", m.Value())
	assert.Equal(t, 4, m.Column())

	// Home + Backspace joins with previous line.
	m, _ = m.Update(specialKey(tea.KeyHome))
	assert.Equal(t, 0, m.Column())
	m, _ = m.Update(specialKey(tea.KeyBackspace))
	assert.Equal(t, "helloworl", m.Value())
	assert.Equal(t, 0, m.Line())
	assert.Equal(t, 5, m.Column())

	// Delete removes character under cursor.
	m, _ = m.Update(specialKey(tea.KeyDelete))
	assert.Equal(t, "helloorl", m.Value())

	// Paste inserts multi-line text verbatim.
	m, _ = m.Update(tea.PasteMsg{Content: "!\r\nline2"})
	assert.Equal(t, "hello!\nline2orl", m.Value())
	assert.Equal(t, 1, m.Line())
	assert.Equal(t, 5, m.Column())

	// Esc exits Insert mode and moves cursor left by 1.
	m, _ = m.Update(specialKey(tea.KeyEscape))
	assert.Equal(t, vimarea.ModeNormal, m.Mode())
	assert.Equal(t, 1, m.Line())
	assert.Equal(t, 4, m.Column())
}

func TestSoftWrapViewportAndCursorPosition(t *testing.T) {
	t.Parallel()

	m := vimarea.New(
		vimarea.WithMode(vimarea.ModeInsert),
		vimarea.WithWidth(5),
		vimarea.WithHeight(2),
	)
	m.Focus()

	// 8 runes in width 5 wraps into 2 display rows: "abcde" and "fgh".
	m = typeText(m, "abcdefgh")
	cur := m.Cursor()
	require.NotNil(t, cur)
	assert.Equal(t, 3, cur.X)
	assert.Equal(t, 1, cur.Y)

	// Adding another line scrolls the 2-row viewport so cursor stays on row 1.
	m = typeText(m, "\nxy")
	cur = m.Cursor()
	require.NotNil(t, cur)
	assert.Equal(t, 2, cur.X)
	assert.Equal(t, 1, cur.Y)

	rendered := m.View()
	lines := strings.Split(rendered, "\n")
	require.Len(t, lines, 2)
	assert.Contains(t, lines[0], "fgh")
	assert.Contains(t, lines[1], "xy")
}

func TestViewPlaceholderLineNumbersAndBorderCursorOffset(t *testing.T) {
	t.Parallel()

	styles := vimarea.DefaultStyles(true)
	styles.Focused.Base = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(0, 1)

	m := vimarea.New(
		vimarea.WithMode(vimarea.ModeInsert),
		vimarea.WithWidth(20),
		vimarea.WithHeight(3),
		vimarea.WithPlaceholder("Enter note"),
		vimarea.WithLineNumbers(true),
		vimarea.WithStyles(styles),
	)
	m.Focus()

	view := m.View()
	assert.Contains(t, view, "Enter note")
	assert.Contains(t, view, "1 ")
	assert.Contains(t, view, "~")

	// Border (1) + PaddingLeft (1) + Gutter (" 1 " = 3) = X 5; BorderTop (1) = Y 1.
	cur := m.Cursor()
	require.NotNil(t, cur)
	assert.Equal(t, 5, cur.X)
	assert.Equal(t, 1, cur.Y)
}

func sendKeys(m vimarea.Model, keys string) vimarea.Model {
	return typeText(m, keys)
}

func TestNormalMotionsAndCounts(t *testing.T) {
	t.Parallel()

	sample := "  alpha, beta-gamma\nshort\n  delta epsilon"

	tests := []struct {
		name    string
		keys    string
		wantRow int
		wantCol int
	}{
		{name: "basic right and down", keys: "5lj", wantRow: 1, wantCol: 4},
		{name: "sticky column across short line", keys: "10ljj", wantRow: 2, wantCol: 10},
		{name: "line start and first non-blank", keys: "$^", wantRow: 0, wantCol: 2},
		{name: "zero moves to col 0", keys: "$0", wantRow: 0, wantCol: 0},
		{name: "word forward w", keys: "w", wantRow: 0, wantCol: 2},
		{name: "word forward across punct", keys: "2w", wantRow: 0, wantCol: 7},
		{name: "WORD forward W", keys: "2W", wantRow: 0, wantCol: 9},
		{name: "word end e", keys: "e", wantRow: 0, wantCol: 6},
		{name: "WORD end E", keys: "E", wantRow: 0, wantCol: 7},
		{name: "word backward b", keys: "$b", wantRow: 0, wantCol: 14},
		{name: "WORD backward B", keys: "$B", wantRow: 0, wantCol: 9},
		{name: "word wraps to next line", keys: "6w", wantRow: 1, wantCol: 0},
		{name: "word backward wraps to prev line", keys: "jb", wantRow: 0, wantCol: 14},
		{name: "G goes to last line first non-blank", keys: "G", wantRow: 2, wantCol: 2},
		{name: "count G goes to 1-based line", keys: "2G", wantRow: 1, wantCol: 0},
		{name: "gg goes to first line first non-blank", keys: "Ggg", wantRow: 0, wantCol: 2},
		{name: "count gg goes to 1-based line", keys: "3gg", wantRow: 2, wantCol: 2},
		{name: "find forward f", keys: "fa", wantRow: 0, wantCol: 2},
		{name: "find forward count 2fa", keys: "2fa", wantRow: 0, wantCol: 6},
		{name: "till forward t", keys: "tb", wantRow: 0, wantCol: 8},
		{name: "find backward F", keys: "$Fa", wantRow: 0, wantCol: 15},
		{name: "till backward T", keys: "$Ta", wantRow: 0, wantCol: 16},
		{name: "repeat find ; and reverse ,", keys: "fa;,", wantRow: 0, wantCol: 2},
		{name: "unmatched find leaves cursor unchanged", keys: "fz", wantRow: 0, wantCol: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := vimarea.New()
			m.Focus()
			m.SetValue(sample)

			m = sendKeys(m, tc.keys)
			assert.Equal(t, tc.wantRow, m.Line())
			assert.Equal(t, tc.wantCol, m.Column())
		})
	}
}

func TestPendingFindCursorShapeAndEscCancel(t *testing.T) {
	t.Parallel()

	m := vimarea.New()
	m.Focus()
	m.SetValue("abcdef")

	m = sendKeys(m, "f")
	cur := m.Cursor()
	require.NotNil(t, cur)
	assert.Equal(t, tea.CursorUnderline, cur.Shape)

	m, _ = m.Update(specialKey(tea.KeyEscape))
	cur = m.Cursor()
	require.NotNil(t, cur)
	assert.Equal(t, tea.CursorBlock, cur.Shape)
}

func TestNormalInsertEntryCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		initial   string
		keys      string
		wantValue string
	}{
		{name: "i before cursor", initial: "abc", keys: "liX", wantValue: "aXbc"},
		{name: "I first non-blank", initial: "  abc", keys: "$IX", wantValue: "  Xabc"},
		{name: "a after cursor", initial: "abc", keys: "aX", wantValue: "aXbc"},
		{name: "A end of line", initial: "abc", keys: "AX", wantValue: "abcX"},
		{name: "o open below", initial: "one\ntwo", keys: "omid", wantValue: "one\nmid\ntwo"},
		{name: "O open above", initial: "one\ntwo", keys: "jOmid", wantValue: "one\nmid\ntwo"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := vimarea.New()
			m.Focus()
			m.SetValue(tc.initial)

			m = sendKeys(m, tc.keys)
			assert.Equal(t, vimarea.ModeInsert, m.Mode())
			assert.Equal(t, tc.wantValue, m.Value())
		})
	}
}

func TestOperatorsAndMotions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		initial   string
		keys      string
		wantValue string
		wantMode  vimarea.Mode
	}{
		{name: "dw deletes word and trailing space", initial: "one two three", keys: "dw", wantValue: "two three", wantMode: vimarea.ModeNormal},
		{name: "dw on last word keeps newline", initial: "one\ntwo", keys: "dw", wantValue: "\ntwo", wantMode: vimarea.ModeNormal},
		{name: "2dw deletes two words", initial: "one two three", keys: "2dw", wantValue: "three", wantMode: vimarea.ModeNormal},
		{name: "d2w deletes two words", initial: "one two three", keys: "d2w", wantValue: "three", wantMode: vimarea.ModeNormal},
		{name: "cw changes word without eating space", initial: "one two", keys: "cwONE", wantValue: "ONE two", wantMode: vimarea.ModeInsert},
		{name: "dfx deletes through char", initial: "hello world", keys: "dfo", wantValue: " world", wantMode: vimarea.ModeNormal},
		{name: "dtx deletes up to char", initial: "hello world", keys: "dtw", wantValue: "world", wantMode: vimarea.ModeNormal},
		{name: "dd deletes line", initial: "one\ntwo\nthree", keys: "jdd", wantValue: "one\nthree", wantMode: vimarea.ModeNormal},
		{name: "2dd deletes two lines", initial: "one\ntwo\nthree", keys: "2dd", wantValue: "three", wantMode: vimarea.ModeNormal},
		{name: "cc replaces line and enters insert", initial: "one\ntwo", keys: "ccNEW", wantValue: "NEW\ntwo", wantMode: vimarea.ModeInsert},
		{name: "dj deletes current and next line", initial: "one\ntwo\nthree", keys: "dj", wantValue: "three", wantMode: vimarea.ModeNormal},
		{name: "dG deletes to end of buffer", initial: "one\ntwo\nthree", keys: "jdG", wantValue: "one", wantMode: vimarea.ModeNormal},
		{name: "dgg deletes to start of buffer", initial: "one\ntwo\nthree", keys: "jdgg", wantValue: "three", wantMode: vimarea.ModeNormal},
		{name: "dl on last char deletes it", initial: "ab", keys: "$dl", wantValue: "a", wantMode: vimarea.ModeNormal},
		{name: "yw and p yanks and puts charwise", initial: "foo bar", keys: "yw$p", wantValue: "foo barfoo ", wantMode: vimarea.ModeNormal},
		{name: "yy and p yanks and puts linewise below", initial: "one\ntwo", keys: "yyp", wantValue: "one\none\ntwo", wantMode: vimarea.ModeNormal},
		{name: "yy and P puts linewise above", initial: "one\ntwo", keys: "yyP", wantValue: "one\none\ntwo", wantMode: vimarea.ModeNormal},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := vimarea.New()
			m.Focus()
			m.SetValue(tc.initial)

			m = sendKeys(m, tc.keys)
			assert.Equal(t, tc.wantValue, m.Value())
			assert.Equal(t, tc.wantMode, m.Mode())
		})
	}
}

func TestNormalShorthandsAndPut(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		initial   string
		keys      string
		wantValue string
		wantMode  vimarea.Mode
	}{
		{name: "x deletes char under cursor", initial: "abcd", keys: "2x", wantValue: "cd", wantMode: vimarea.ModeNormal},
		{name: "X deletes char before cursor", initial: "abcd", keys: "$X", wantValue: "abd", wantMode: vimarea.ModeNormal},
		{name: "D deletes to end of line", initial: "hello world", keys: "wD", wantValue: "hello ", wantMode: vimarea.ModeNormal},
		{name: "C changes to end of line", initial: "hello world", keys: "wCvim", wantValue: "hello vim", wantMode: vimarea.ModeInsert},
		{name: "Y yanks linewise", initial: "one\ntwo", keys: "Yp", wantValue: "one\none\ntwo", wantMode: vimarea.ModeNormal},
		{name: "s substitutes chars", initial: "abcd", keys: "2sXY", wantValue: "XYcd", wantMode: vimarea.ModeInsert},
		{name: "S substitutes line", initial: "one\ntwo", keys: "SNEW", wantValue: "NEW\ntwo", wantMode: vimarea.ModeInsert},
		{name: "r replaces char with count", initial: "abcd", keys: "2rZ", wantValue: "ZZcd", wantMode: vimarea.ModeNormal},
		{name: "J joins lines with single space", initial: "hello\n  world\n  !", keys: "J", wantValue: "hello world\n  !", wantMode: vimarea.ModeNormal},
		{name: "3J joins three lines", initial: "a\n  b\n  c", keys: "3J", wantValue: "a b c", wantMode: vimarea.ModeNormal},
		{name: "x then 2p puts charwise twice", initial: "abc", keys: "x2p", wantValue: "baac", wantMode: vimarea.ModeNormal},
		{name: "x then P puts charwise before cursor", initial: "abc", keys: "$xP", wantValue: "acb", wantMode: vimarea.ModeNormal},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := vimarea.New()
			m.Focus()
			m.SetValue(tc.initial)

			m = sendKeys(m, tc.keys)
			assert.Equal(t, tc.wantValue, m.Value())
			assert.Equal(t, tc.wantMode, m.Mode())
		})
	}
}

func ctrlKey(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: r, Mod: tea.ModCtrl})
}

func TestUndoRedoCoalescingAndCounts(t *testing.T) {
	t.Parallel()

	m := vimarea.New()
	m.Focus()
	m.SetValue("one two three")

	// Normal mutation 1: delete word.
	m = sendKeys(m, "dw")
	assert.Equal(t, "two three", m.Value())

	// Insert session coalesces into one undo step.
	m = sendKeys(m, "iNEW ")
	m, _ = m.Update(specialKey(tea.KeyEscape))
	assert.Equal(t, "NEW two three", m.Value())

	// Empty Insert session should not push a no-op undo entry.
	m = sendKeys(m, "i")
	m, _ = m.Update(specialKey(tea.KeyEscape))

	// Change operator + typing coalesces into one undo step.
	m = sendKeys(m, "0cwALT")
	m, _ = m.Update(specialKey(tea.KeyEscape))
	assert.Equal(t, "ALT two three", m.Value())

	// Undo 1 restores pre-cw state.
	m = sendKeys(m, "u")
	assert.Equal(t, "NEW two three", m.Value())

	// 2u undoes both the Insert session and the earlier dw.
	m = sendKeys(m, "2u")
	assert.Equal(t, "one two three", m.Value())

	// 2ctrl+r redoes two steps.
	m = sendKeys(m, "2")
	m, _ = m.Update(ctrlKey('r'))
	assert.Equal(t, "NEW two three", m.Value())

	// New edit clears the redo stack.
	m = sendKeys(m, "x")
	afterEdit := m.Value()
	m, _ = m.Update(ctrlKey('r'))
	assert.Equal(t, afterEdit, m.Value())
}

func FuzzUpdate(f *testing.F) {
	f.Add([]byte("ihello\nworld\x1bddp2u\x12cwfoo\x1b"))
	f.Add([]byte("3ddyy2pJ2rZfa;,$0^ggG"))

	f.Fuzz(func(t *testing.T, data []byte) {
		m := vimarea.New(vimarea.WithWidth(10), vimarea.WithHeight(4))
		m.Focus()

		for _, b := range data {
			m = feedFuzzByte(m, b)
			assertInvariants(t, m)
		}
	})
}

func feedFuzzByte(m vimarea.Model, b byte) vimarea.Model {
	switch b {
	case 0x1b:
		m, _ = m.Update(specialKey(tea.KeyEscape))
	case '\n':
		m, _ = m.Update(specialKey(tea.KeyEnter))
	case 0x08, 0x7f:
		m, _ = m.Update(specialKey(tea.KeyBackspace))
	case 0x12:
		m, _ = m.Update(ctrlKey('r'))
	default:
		if isPrintableASCII(b) {
			r := rune(b)
			m, _ = m.Update(keyPress(r, string(r)))
		}
	}
	return m
}

func isPrintableASCII(b byte) bool {
	if b < 0x20 {
		return false
	}
	return b <= 0x7e
}

func assertInvariants(t *testing.T, m vimarea.Model) {
	t.Helper()

	require.GreaterOrEqual(t, m.LineCount(), 1)
	require.GreaterOrEqual(t, m.Line(), 0)
	require.Less(t, m.Line(), m.LineCount())
	require.GreaterOrEqual(t, m.Column(), 0)

	lines := strings.Split(m.Value(), "\n")
	require.Len(t, lines, m.LineCount())
	lineRunes := len([]rune(lines[m.Line()]))
	if m.Mode() == vimarea.ModeInsert {
		require.LessOrEqual(t, m.Column(), lineRunes)
	} else {
		require.LessOrEqual(t, m.Column(), max(0, lineRunes-1))
	}

	_ = m.View()
	cur := m.Cursor()
	require.NotNil(t, cur)
	require.GreaterOrEqual(t, cur.X, 0)
	require.GreaterOrEqual(t, cur.Y, 0)
	require.Less(t, cur.Y, m.Height())
}

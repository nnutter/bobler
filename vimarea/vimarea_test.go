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

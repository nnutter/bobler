package vimarea

import (
	"image/color"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// CursorStyle configures the real terminal cursor returned by [Model.Cursor].
type CursorStyle struct {
	Color        color.Color
	Blink        bool
	NormalShape  tea.CursorShape
	InsertShape  tea.CursorShape
	PendingShape tea.CursorShape
}

// StyleState groups the styles applied to a focused or blurred text area.
type StyleState struct {
	Base             lipgloss.Style
	Text             lipgloss.Style
	LineNumber       lipgloss.Style
	CursorLineNumber lipgloss.Style
	CursorLine       lipgloss.Style
	EndOfBuffer      lipgloss.Style
	Placeholder      lipgloss.Style
}

// Styles holds the focused, blurred, and cursor styles for a [Model].
type Styles struct {
	Focused StyleState
	Blurred StyleState
	Cursor  CursorStyle
}

// DefaultStyles returns the default styles for dark or light terminal themes.
func DefaultStyles(isDark bool) Styles {
	lightDark := lipgloss.LightDark(isDark)

	return Styles{
		Focused: StyleState{
			Base:             lipgloss.NewStyle(),
			Text:             lipgloss.NewStyle(),
			LineNumber:       lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("249"), lipgloss.Color("7"))),
			CursorLineNumber: lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("240"), lipgloss.Color("240"))),
			CursorLine:       lipgloss.NewStyle(),
			EndOfBuffer:      lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("254"), lipgloss.Color("240"))),
			Placeholder:      lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		},
		Blurred: StyleState{
			Base:             lipgloss.NewStyle(),
			Text:             lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("245"), lipgloss.Color("7"))),
			LineNumber:       lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("249"), lipgloss.Color("7"))),
			CursorLineNumber: lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("249"), lipgloss.Color("7"))),
			CursorLine:       lipgloss.NewStyle(),
			EndOfBuffer:      lipgloss.NewStyle().Foreground(lightDark(lipgloss.Color("254"), lipgloss.Color("240"))),
			Placeholder:      lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		},
		Cursor: CursorStyle{
			Color:        lipgloss.Color("7"),
			Blink:        false,
			NormalShape:  tea.CursorBlock,
			InsertShape:  tea.CursorBar,
			PendingShape: tea.CursorUnderline,
		},
	}
}

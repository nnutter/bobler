// Package vimarea provides a multi-line modal text entry component for
// Bubble Tea v2 with Vim-style Normal and Insert modes.
//
// vimarea owns its text buffer, cursor state, and soft-wrapping renderer so
// callers get mode-aware terminal cursor shapes via [Model.Cursor] and
// composable modal editing via [Model.Update] and [Model.View].
package vimarea

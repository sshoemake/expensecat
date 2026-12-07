package cli

import (
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
)

// applyTextEdit applies single-line text editing keys to value.
//
// tail is the number of runes between the cursor and the end of the value, so
// a tail of 0 means the cursor is at the end. Tracking the cursor from the end
// keeps programmatically assigned values (and their tests) using end-of-text
// editing by default.
func applyTextEdit(msg tea.KeyMsg, value string, tail int) (string, int, bool) {
	tail = clampTail(value, tail)

	switch msg.Type {
	case tea.KeyLeft:
		if tail < utf8.RuneCountInString(value) {
			tail++
		}
		return value, tail, true
	case tea.KeyRight:
		if tail > 0 {
			tail--
		}
		return value, tail, true
	case tea.KeyHome:
		return value, utf8.RuneCountInString(value), true
	case tea.KeyEnd:
		return value, 0, true
	case tea.KeyBackspace:
		return deleteBeforeCursor(value, tail), tail, true
	case tea.KeyDelete:
		value, tail = deleteAtCursor(value, tail)
		return value, tail, true
	case tea.KeySpace:
		return insertAtCursor(value, tail, " "), tail, true
	case tea.KeyRunes:
		// KeyMsg.String wraps bracketed paste in brackets so pasted text
		// cannot trigger keybindings. Use Runes directly to get the actual
		// pasted content.
		text := sanitizeInputText(string(msg.Runes))
		if text == "" {
			return value, tail, true
		}
		return insertAtCursor(value, tail, text), tail, true
	}

	return value, tail, false
}

func clampTail(value string, tail int) int {
	length := utf8.RuneCountInString(value)
	if tail < 0 {
		return 0
	}
	if tail > length {
		return length
	}
	return tail
}

func insertAtCursor(value string, tail int, text string) string {
	runes := []rune(value)
	index := len(runes) - clampTail(value, tail)
	insert := []rune(text)

	result := make([]rune, 0, len(runes)+len(insert))
	result = append(result, runes[:index]...)
	result = append(result, insert...)
	result = append(result, runes[index:]...)
	return string(result)
}

func deleteBeforeCursor(value string, tail int) string {
	runes := []rune(value)
	index := len(runes) - clampTail(value, tail)
	if index <= 0 {
		return value
	}

	result := make([]rune, 0, len(runes)-1)
	result = append(result, runes[:index-1]...)
	result = append(result, runes[index:]...)
	return string(result)
}

func deleteAtCursor(value string, tail int) (string, int) {
	runes := []rune(value)
	index := len(runes) - clampTail(value, tail)
	if index >= len(runes) {
		return value, tail
	}

	result := make([]rune, 0, len(runes)-1)
	result = append(result, runes[:index]...)
	result = append(result, runes[index+1:]...)
	return string(result), clampTail(string(result), tail-1)
}

func renderInputCursor(value string, tail int) string {
	runes := []rune(value)
	index := len(runes) - clampTail(value, tail)
	return string(runes[:index]) + "|" + string(runes[index:])
}

func sanitizeInputText(text string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\r', '\n', '\t':
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
}

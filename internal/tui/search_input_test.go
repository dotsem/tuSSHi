package tui

import (
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/stretchr/testify/assert"
)

// TestDeleteWordBackwards verifies the remaining text and cursor.
func TestDeleteWordBackwards(t *testing.T) {
	tests := []struct {
		name       string
		value      string
		cursor     int
		want       string
		wantCursor int
	}{
		{"empty input", "", 0, "", 0},
		{"cursor at start", "web prod", 0, "web prod", 0},
		{"only word", "web", 3, "", 0},
		{"last word", "web prod", 8, "web ", 4},
		{"trailing spaces go with the word", "web prod  ", 10, "web ", 4},
		{"text after the cursor stays", "web prod", 3, " prod", 0},
		{"multi-byte text before the cursor", "café prod", 9, "café ", 5},
		{"multi-byte text after the cursor", "é prod café", 6, "é  café", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := textinput.New()
			input.SetValue(tt.value)
			input.SetCursor(tt.cursor)
			deleteWordBackwards(&input)
			assert.Equal(t, tt.want, input.Value())
			assert.Equal(t, tt.wantCursor, input.Position())
		})
	}
}

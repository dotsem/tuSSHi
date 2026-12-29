package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

// TestStatusCell verifies the text per state, and that every cell fills its column exactly.
func TestStatusCell(t *testing.T) {
	tests := []struct {
		name        string
		result      *PingResult
		wide, small string
	}{
		{"not checked", nil, "○ Checking...", "○"},
		{"pending", &PingResult{Pending: true}, "○ Checking...", "○"},
		{"online", &PingResult{Online: true, Latency: 12.4}, "● Online (12ms)", "● 12ms"},
		{"offline", &PingResult{}, "✗ Offline", "✗"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel(t, "")
			if tt.result != nil {
				m.PingResults["web"] = tt.result
			}
			for _, active := range []bool{true, false} {
				assert.Contains(t, stripANSI(m.renderStatusCell("web", active, 20)), tt.wide)
				assert.Contains(t, stripANSI(m.renderStatusCell("web", active, 6)), tt.small)
				for width := 1; width <= 30; width++ {
					assert.Equal(t, width, lipgloss.Width(m.renderStatusCell("web", active, width)))
				}
			}
		})
	}
}

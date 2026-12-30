package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dotsem/tuSSHi/internal/tui/components"
	"github.com/dotsem/tuSSHi/internal/tui/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const viewConfig = `Host web
    # tags: prod
    HostName 10.0.0.1
    User deploy
    Port 2222
Host a-very-long-alias-that-has-to-be-cut-somewhere
    HostName a-very-long-hostname.internal.example.com
`

func resize(m *Model, width, height int) {
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
}

// TestViewFitsTerminal verifies that no frame is wider or taller than the terminal, with and without a dialog.
// Why: the config has no tags, since tabs that do not fit wrap and make the header taller.
func TestViewFitsTerminal(t *testing.T) {
	const height = 30
	overlays := map[string]components.Component{
		"table":  nil,
		"dialog": &components.Alert{Title: "Title", Message: "Message", Theme: theme.Global},
	}

	for name, overlay := range overlays {
		t.Run(name, func(t *testing.T) {
			for width := 40; width <= 130; width++ {
				m := newTestModel(t, "Host web\n    HostName 10.0.0.1\n")
				m.ActiveComponent = overlay
				resize(m, width, height)

				var frame string
				require.NotPanics(t, func() { frame = m.View() }, "width %d", width)
				lines := strings.Split(frame, "\n")
				assert.Len(t, lines, height, "width %d", width)
				for _, line := range lines {
					require.LessOrEqual(t, lipgloss.Width(line), width, "width %d: %q", width, line)
				}
			}
		})
	}
}

func TestViewTooSmall(t *testing.T) {
	m := newTestModel(t, viewConfig)
	for _, size := range [][2]int{{39, 20}, {40, 19}} {
		resize(m, size[0], size[1])
		assert.Equal(t, "Terminal is too small.", m.View())
	}
}

// TestTableColumns verifies which columns each terminal width shows.
func TestTableColumns(t *testing.T) {
	tests := []struct {
		width   int
		shown   []string
		missing []string
	}{
		{120, []string{"ALIAS", "NAME / ADDRESS", "USER", "PORT", "TAGS", "CONFIG", "STATUS", "deploy", "2222", "prod"}, nil},
		{80, []string{"USER", "TAGS", "CONFIG", "STATUS", "deploy"}, []string{"PORT", "2222"}},
		{60, []string{"ALIAS", "NAME / ADDRESS", "STATUS"}, []string{"USER", "TAGS", "deploy"}},
		{44, []string{"ALIAS", "NAME / ADDRESS"}, []string{"STATUS", "USER"}},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("width %d", tt.width), func(t *testing.T) {
			m := newTestModel(t, viewConfig)
			table := stripANSI(m.renderTable(tt.width, 20))
			for _, text := range tt.shown {
				assert.Contains(t, table, text)
			}
			for _, text := range tt.missing {
				assert.NotContains(t, table, text)
			}
		})
	}

	t.Run("empty port shows the default", func(t *testing.T) {
		m := newTestModel(t, "Host web\n")
		assert.Contains(t, stripANSI(m.renderTable(120, 20)), " 22 ")
	})
	t.Run("no hosts shows a hint", func(t *testing.T) {
		assert.Contains(t, newTestModel(t, "").renderTable(120, 20), "No connections found")
	})
	t.Run("no room for rows", func(t *testing.T) {
		assert.Empty(t, newTestModel(t, viewConfig).renderTable(120, 2))
	})
}

// TestTableScrolling verifies that the selected row is always visible and marked.
func TestTableScrolling(t *testing.T) {
	var content strings.Builder
	for i := range 20 {
		fmt.Fprintf(&content, "Host srv-%02d\n", i)
	}
	m := newTestModel(t, content.String())

	for i := range 20 {
		m.SelectedIndex = i
		table := stripANSI(m.renderTable(120, 7))
		assert.Len(t, strings.Split(table, "\n"), 7)
		assert.Contains(t, table, fmt.Sprintf("❯ srv-%02d", i))
	}
}

func TestHeader(t *testing.T) {
	m := newTestModel(t, viewConfig)
	header := stripANSI(m.renderHeader())
	assert.Contains(t, header, "All")
	assert.Contains(t, header, "config")
	assert.Contains(t, header, "#prod")
	assert.Contains(t, header, "type to search")

	m.ActiveTab = "#prod"
	m.SearchInput.SetValue("web")
	assert.Contains(t, stripANSI(m.renderHeader()), "/ web")

	m.Mode = ModeSearch
	assert.Contains(t, stripANSI(m.renderHeader()), "/ web")
}

func TestFooter(t *testing.T) {
	m := newTestModel(t, viewConfig)

	t.Run("shortcuts shrink with the width", func(t *testing.T) {
		for _, mode := range []Mode{ModeNormal, ModeSearch} {
			m.Mode = mode
			previous := 0
			for width := 1; width <= 120; width++ {
				got := lipgloss.Width(m.renderFooter(width))
				assert.GreaterOrEqual(t, got, previous)
				previous = got
			}
		}
	})

	t.Run("command mode shows the input", func(t *testing.T) {
		m.Mode = ModeCommand
		m.CommandInput.SetValue("tag x")
		assert.Contains(t, stripANSI(m.renderFooter(80)), ":tag x")
	})

	t.Run("error wins over alert", func(t *testing.T) {
		m.AlertText = "saved"
		assert.Contains(t, m.renderFooter(80), "SUCCESS: saved")
		m.ErrorText = "broken"
		footer := m.renderFooter(80)
		assert.Contains(t, footer, "ERROR: broken")
		assert.NotContains(t, footer, "saved")
	})
}

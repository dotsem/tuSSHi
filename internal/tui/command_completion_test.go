package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCompletionModel(t *testing.T) *Model {
	t.Helper()
	dir := t.TempDir()

	content := ""
	for _, name := range []string{"work-a.conf", "work-b.conf", "work-c.conf"} {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, nil, 0600))
		content += "Include " + path + "\n"
	}

	m := newTestModel(t, content+"\nHost web\n    HostName 10.0.0.1\n")
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return m
}

func typeText(m *Model, text string) {
	for _, r := range text {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func pressKeys(m *Model, keys ...tea.KeyType) {
	for _, k := range keys {
		m.Update(tea.KeyMsg{Type: k})
	}
}

func TestCommandCompletion(t *testing.T) {
	t.Run("tab completes a command name", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":he")
		pressKeys(m, tea.KeyTab)
		assert.Equal(t, "help", m.CommandInput.Value())
		assert.Equal(t, len("help"), m.CommandInput.Position())
	})

	t.Run("ghost text shows the match before tab and not during a cycle", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":mv wo")
		assert.Contains(t, m.CommandInput.View(), "rk-a.conf")
		pressKeys(m, tea.KeyTab)
		assert.Empty(t, m.CommandInput.MatchedSuggestions())
	})

	t.Run("repeated tab cycles and wraps around", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":mv wo")
		for _, want := range []string{"mv work-a.conf", "mv work-b.conf", "mv work-c.conf", "mv work-a.conf"} {
			pressKeys(m, tea.KeyTab)
			assert.Equal(t, want, m.CommandInput.Value())
		}
	})

	t.Run("shift+tab steps back and wraps around", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":mv wo")
		pressKeys(m, tea.KeyTab, tea.KeyTab, tea.KeyShiftTab)
		assert.Equal(t, "mv work-a.conf", m.CommandInput.Value())
		pressKeys(m, tea.KeyShiftTab)
		assert.Equal(t, "mv work-c.conf", m.CommandInput.Value())
	})

	t.Run("shift+tab without a cycle does nothing", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":mv wo")
		pressKeys(m, tea.KeyShiftTab)
		assert.Equal(t, "mv wo", m.CommandInput.Value())
	})

	t.Run("down and up choose the match that tab inserts", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":mv wo")
		pressKeys(m, tea.KeyDown, tea.KeyDown, tea.KeyUp, tea.KeyTab)
		assert.Equal(t, "mv work-b.conf", m.CommandInput.Value())
		pressKeys(m, tea.KeyTab)
		assert.Equal(t, "mv work-c.conf", m.CommandInput.Value())
	})

	t.Run("tab leaves the input unchanged without matches", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":")
		pressKeys(m, tea.KeyUp, tea.KeyTab)
		assert.Empty(t, m.CommandInput.Value())
		typeText(m, "zzz")
		pressKeys(m, tea.KeyTab)
		assert.Equal(t, "zzz", m.CommandInput.Value())
	})

	t.Run("typing ends the cycle", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":mv wo")
		pressKeys(m, tea.KeyTab)
		typeText(m, "x")
		pressKeys(m, tea.KeyTab)
		assert.Equal(t, "mv work-a.confx", m.CommandInput.Value())
	})

	t.Run("space after a completed name moves on to its arguments", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":rmc")
		pressKeys(m, tea.KeyTab)
		m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
		pressKeys(m, tea.KeyTab)
		assert.Equal(t, "rmconf work-a.conf", m.CommandInput.Value())
	})

	t.Run("enter runs only the typed text", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":hel")
		pressKeys(m, tea.KeyEnter)
		assert.Equal(t, "unknown command: hel", m.ErrorText)
		assert.Nil(t, m.ActiveComponent)
	})

	t.Run("reopening the prompt starts clean", func(t *testing.T) {
		m := newCompletionModel(t)
		typeText(m, ":mv wo")
		pressKeys(m, tea.KeyEsc)
		typeText(m, ":")
		assert.Empty(t, m.CommandInput.MatchedSuggestions())

		typeText(m, "mv wo")
		pressKeys(m, tea.KeyTab, tea.KeyEsc)
		typeText(m, ":")
		pressKeys(m, tea.KeyTab)
		assert.Empty(t, m.CommandInput.Value())
	})

	t.Run("ghost text fits a narrow footer", func(t *testing.T) {
		const width = 16
		m := newCompletionModel(t)
		m.Update(tea.WindowSizeMsg{Width: width + 4, Height: 24})
		typeText(m, ":mv work-")
		footer := m.renderFooter(width)
		assert.LessOrEqual(t, lipgloss.Width(footer), width)
		assert.Equal(t, 1, lipgloss.Height(footer))
		assert.Contains(t, footer, "mv work-")
	})
}

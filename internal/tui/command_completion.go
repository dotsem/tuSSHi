package tui

import (
	"github.com/dotsem/tuSSHi/internal/tui/commands"

	tea "github.com/charmbracelet/bubbletea"
)

// completionCycle holds the matches that repeated completion keys step through.
type completionCycle struct {
	matches []string
	index   int
}

// openCommandPrompt focuses an empty command prompt without leftover completions.
func (m *Model) openCommandPrompt() {
	m.Mode = ModeCommand
	m.completion = nil
	m.CommandInput.SetValue("")
	m.CommandInput.SetSuggestions(nil)
	m.CommandInput.Focus()
}

// cycleCompletion inserts the suggested match, or moves an active cycle by step.
func (m *Model) cycleCompletion(step int) {
	if m.completion == nil {
		matches := m.CommandInput.MatchedSuggestions()
		if step < 0 || len(matches) == 0 {
			return
		}
		m.completion = &completionCycle{matches: matches, index: m.CommandInput.CurrentSuggestionIndex()}
	} else {
		count := len(m.completion.matches)
		m.completion.index = (m.completion.index + step + count) % count
	}

	m.CommandInput.SetValue(m.completion.matches[m.completion.index])
	m.CommandInput.CursorEnd()
	m.CommandInput.SetSuggestions(nil)
}

// updateCommandInput forwards msg to the command prompt and refreshes its suggestions.
// Why: pasted text arrives as a regular message, while cursor blinks must not end a cycle.
func (m *Model) updateCommandInput(msg tea.Msg) tea.Cmd {
	previous := m.CommandInput.Value()

	var cmd tea.Cmd
	m.CommandInput, cmd = m.CommandInput.Update(msg)

	if _, isKey := msg.(tea.KeyMsg); isKey || m.CommandInput.Value() != previous {
		m.completion = nil
		m.CommandInput.SetSuggestions(commands.Complete(m.CommandInput.Value(), &cmdContext{model: m}))
	}
	return cmd
}

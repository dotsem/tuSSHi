package tui

import (
	"testing"

	"github.com/dotsem/tuSSHi/internal/tui/components"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const threeHosts = "Host alpha\n    # tags: prod\nHost beta\nHost gamma\n"

// typeKeys sends each rune as its own key press and returns the last command.
func typeKeys(m *Model, keys string) tea.Cmd {
	var cmd tea.Cmd
	for _, r := range keys {
		_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return cmd
}

func aliases(m *Model) []string {
	var got []string
	for _, h := range m.Filtered {
		got = append(got, h.Alias)
	}
	return got
}

func TestNormalKeys(t *testing.T) {
	t.Run("selection stops at both ends", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, "k")
		assert.Equal(t, 0, m.SelectedIndex)
		typeKeys(m, "jjjjj")
		assert.Equal(t, 2, m.SelectedIndex)
	})

	t.Run("tabs wrap around and reset the selection", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		require.Equal(t, []string{tabAll, m.Manager.PrimaryPath, "#prod"}, m.Tabs)
		typeKeys(m, "jj")
		typeKeys(m, "h")
		assert.Equal(t, "#prod", m.ActiveTab)
		assert.Equal(t, 0, m.SelectedIndex)
		assert.Equal(t, []string{"alpha"}, aliases(m))
		typeKeys(m, "l")
		assert.Equal(t, tabAll, m.ActiveTab)
		typeKeys(m, "l")
		assert.Equal(t, m.Manager.PrimaryPath, m.ActiveTab)
	})

	t.Run("ping marks only the selected host pending", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		assert.NotNil(t, typeKeys(m, "jp"))
		require.Len(t, m.PingResults, 1)
		assert.True(t, m.PingResults["beta"].Pending)
	})

	t.Run("ping all marks every host pending", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		assert.NotNil(t, typeKeys(m, "P"))
		assert.Len(t, m.PingResults, 3)
	})

	t.Run("add and edit open the host form", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, "a")
		assert.IsType(t, &components.Form{}, m.ActiveComponent)
		assert.Equal(t, actionAdd, m.FormAction)

		m = newTestModel(t, threeHosts)
		typeKeys(m, "je")
		assert.IsType(t, &components.Form{}, m.ActiveComponent)
		assert.Equal(t, "beta", m.FormOriginalAlias)
	})

	t.Run("delete asks before removing the selected host", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, "jd")
		assert.Contains(t, readConfig(t, m), "Host beta")
		answer(t, m, true)
		assert.Equal(t, []string{"alpha", "gamma"}, aliases(m))
		assert.NotContains(t, readConfig(t, m), "Host beta")
	})

	t.Run("help opens and closes", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, "?")
		assert.IsType(t, &components.Help{}, m.ActiveComponent)
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		assert.Nil(t, m.ActiveComponent)
	})

	t.Run("enter connects", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		assert.NotNil(t, cmd)
	})

	t.Run("q quits", func(t *testing.T) {
		cmd := typeKeys(newTestModel(t, threeHosts), "q")
		require.NotNil(t, cmd)
		assert.IsType(t, tea.QuitMsg{}, cmd())
	})

	t.Run("host keys do nothing without hosts", func(t *testing.T) {
		m := newTestModel(t, "")
		for _, key := range []string{"j", "k", "h", "l", "p", "P", "e", "d"} {
			assert.Nil(t, typeKeys(m, key), key)
			assert.Nil(t, m.ActiveComponent, key)
		}
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		assert.Nil(t, cmd)
	})
}

func TestSearchKeys(t *testing.T) {
	t.Run("typing filters while letters lose their shortcut", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, "/")
		assert.Equal(t, ModeSearch, m.Mode)
		assert.True(t, m.SearchInput.Focused())
		typeKeys(m, "gam")
		assert.Equal(t, []string{"gamma"}, aliases(m))
	})

	t.Run("arrows move within the results", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, "/")
		m.Update(tea.KeyMsg{Type: tea.KeyUp})
		assert.Equal(t, 0, m.SelectedIndex)
		for range 5 {
			m.Update(tea.KeyMsg{Type: tea.KeyDown})
		}
		assert.Equal(t, 2, m.SelectedIndex)
		m.Update(tea.KeyMsg{Type: tea.KeyUp})
		assert.Equal(t, 1, m.SelectedIndex)
	})

	t.Run("ctrl+w widens the results again", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, "/gamma")
		m.Update(tea.KeyMsg{Type: tea.KeyCtrlW})
		assert.Len(t, m.Filtered, 3)
	})

	t.Run("esc keeps the filter, a new search clears it", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, "/beta")
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		assert.Equal(t, ModeNormal, m.Mode)
		assert.False(t, m.SearchInput.Focused())
		assert.Equal(t, []string{"beta"}, aliases(m))
		typeKeys(m, "/")
		assert.Len(t, m.Filtered, 3)
	})

	t.Run("enter connects and leaves search", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, "/beta")
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		assert.NotNil(t, cmd)
		assert.Equal(t, ModeNormal, m.Mode)
	})
}

func TestCommandKeys(t *testing.T) {
	t.Run("enter runs the command and clears the input", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, ":tag")
		m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
		typeKeys(m, "aws")
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		assert.Equal(t, ModeNormal, m.Mode)
		assert.Empty(t, m.CommandInput.Value())
		assert.Equal(t, []string{"prod", "aws"}, m.Hosts[0].Tags)
	})

	t.Run("esc runs nothing", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, ":q")
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		assert.Nil(t, cmd)
		assert.Equal(t, ModeNormal, m.Mode)
	})

	t.Run("unknown command error goes away on the next key", func(t *testing.T) {
		m := newTestModel(t, threeHosts)
		typeKeys(m, ":nope")
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		assert.Equal(t, "unknown command: nope", m.ErrorText)
		typeKeys(m, "j")
		assert.Empty(t, m.ErrorText)
	})
}

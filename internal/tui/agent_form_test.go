package tui

import (
	"net"
	"testing"

	"github.com/dotsem/tuSSHi/internal/tui/components"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const bitwardenLine = "    IdentityAgent ~/.bitwarden-ssh-agent.sock\n"

// fakeHome points HOME at a temp directory, optionally with a live Bitwarden socket.
func fakeHome(t *testing.T, withSocket bool) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	if !withSocket {
		return
	}
	t.Chdir(home)
	listener, err := net.Listen("unix", ".bitwarden-ssh-agent.sock")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
}

func openPicker(t *testing.T, content string) *Model {
	t.Helper()
	m := newTestModel(t, content)
	_, cmd := m.executeCommand("agent")
	if _, ok := m.ActiveComponent.(*components.Form); ok {
		require.NotNil(t, cmd)
	}
	return m
}

// press sends a key and runs the follow-up commands huh needs to finish the form.
func press(m *Model, key tea.KeyType) {
	component := m.ActiveComponent
	_, cmd := m.Update(tea.KeyMsg{Type: key})
	for i := 0; i < 5 && cmd != nil && m.ActiveComponent == component; i++ {
		_, cmd = m.Update(cmd())
	}
}

func TestAgentPicker(t *testing.T) {
	t.Run("picking an agent saves it", func(t *testing.T) {
		fakeHome(t, true)
		m := openPicker(t, "Host web\n    User a\n")
		require.IsType(t, &components.Form{}, m.ActiveComponent)

		press(m, tea.KeyDown)
		press(m, tea.KeyEnter)

		assert.Nil(t, m.ActiveComponent)
		assert.Equal(t, "Host web\n    User a\nHost *\n"+bitwardenLine, readConfig(t, m))
		assert.Contains(t, m.Toasts.RenderStack(80), "Bitwarden")
	})

	t.Run("active agent is marked and system default removes it", func(t *testing.T) {
		fakeHome(t, true)
		m := openPicker(t, "Host *\n"+bitwardenLine)
		require.IsType(t, &components.Form{}, m.ActiveComponent)
		assert.Contains(t, m.ActiveComponent.View(80), "Bitwarden (active)")

		press(m, tea.KeyUp)
		press(m, tea.KeyEnter)

		assert.Nil(t, m.ActiveComponent)
		assert.Empty(t, readConfig(t, m))
	})

	t.Run("custom value is replaced only after confirming", func(t *testing.T) {
		fakeHome(t, true)
		const custom = "Host *\n    IdentityAgent ~/custom.sock\n"
		m := openPicker(t, custom)
		require.IsType(t, &components.Form{}, m.ActiveComponent)

		press(m, tea.KeyDown)
		press(m, tea.KeyEnter)

		require.IsType(t, &components.Confirm{}, m.ActiveComponent)
		assert.Contains(t, m.ActiveComponent.View(80), "~/custom.sock")
		assert.Equal(t, custom, readConfig(t, m))

		press(m, tea.KeyLeft)
		press(m, tea.KeyEnter)
		assert.Equal(t, "Host *\n"+bitwardenLine, readConfig(t, m))
	})

	t.Run("no agent writes none", func(t *testing.T) {
		fakeHome(t, true)
		m := openPicker(t, "")
		require.IsType(t, &components.Form{}, m.ActiveComponent)

		press(m, tea.KeyDown)
		press(m, tea.KeyDown)
		press(m, tea.KeyEnter)

		assert.Equal(t, "Host *\n    IdentityAgent none\n", readConfig(t, m))
	})

	t.Run("no agent is marked active and replaced without confirming", func(t *testing.T) {
		fakeHome(t, true)
		m := openPicker(t, "Host *\n    IdentityAgent none\n")
		require.IsType(t, &components.Form{}, m.ActiveComponent)
		assert.Contains(t, m.ActiveComponent.View(80), "No agent (key files only) (active)")

		press(m, tea.KeyUp)
		press(m, tea.KeyEnter)

		assert.Nil(t, m.ActiveComponent)
		assert.Equal(t, "Host *\n"+bitwardenLine, readConfig(t, m))
	})

	t.Run("no sockets explains how to enable one", func(t *testing.T) {
		fakeHome(t, false)
		m := openPicker(t, "")
		require.IsType(t, &components.Alert{}, m.ActiveComponent)
		assert.Contains(t, m.ActiveComponent.View(80), "Bitwarden")
	})

	t.Run("set agent without a socket can still be removed", func(t *testing.T) {
		fakeHome(t, false)
		m := openPicker(t, "Host *\n"+bitwardenLine)
		require.IsType(t, &components.Form{}, m.ActiveComponent)

		press(m, tea.KeyEnter)
		assert.Empty(t, readConfig(t, m))
	})
}

func TestWildcardOnlyPrimaryHasNoTab(t *testing.T) {
	m := newTestModel(t, "Host *\n    User a\n")
	assert.Equal(t, []string{tabAll}, m.Tabs)
}

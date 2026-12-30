package commands_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dotsem/tuSSHi/internal/config"
	"github.com/dotsem/tuSSHi/internal/tui/commands"
	"github.com/dotsem/tuSSHi/internal/tui/components"

	"github.com/stretchr/testify/assert"
)

type mockContext struct {
	alertText    string
	errorText    string
	reloaded     bool
	activeTab    string
	calls        []string
	selectedHost *config.Host
	mgr          *config.Manager
}

func (m *mockContext) Quit()                                          { m.record("quit") }
func (m *mockContext) OpenHelp()                                      { m.record("help") }
func (m *mockContext) OpenForm(action string)                         { m.record("form " + action) }
func (m *mockContext) SetAlert(text string)                           { m.alertText = text }
func (m *mockContext) SetError(text string)                           { m.errorText = text }
func (m *mockContext) AddToast(_ components.ToastAction, text string) { m.record("toast " + text) }
func (m *mockContext) Reload()                                        { m.reloaded = true }
func (m *mockContext) SetActiveTab(tab string)                        { m.activeTab = tab }
func (m *mockContext) OpenServiceForm(action string, _ *config.Host) {
	m.record("service form " + action)
}
func (m *mockContext) OpenServiceEdit(alias string)                  { m.record("service edit " + alias) }
func (m *mockContext) DeleteService(alias string)                    { m.record("service delete " + alias) }
func (m *mockContext) OpenServices()                                 { m.record("services") }
func (m *mockContext) OpenAgentPicker()                              { m.record("agent") }
func (m *mockContext) GetSelectedHost() *config.Host                 { return m.selectedHost }
func (m *mockContext) GetManager() *config.Manager                   { return m.mgr }
func (m *mockContext) Confirm(_, _ string, _ bool, onConfirm func()) { onConfirm() }
func (m *mockContext) PingHost(h *config.Host)                       { m.record("ping " + h.Alias) }
func (m *mockContext) PingAll()                                      { m.record("ping all") }

func (m *mockContext) record(call string) { m.calls = append(m.calls, call) }
func (m *mockContext) GetActiveTab() string {
	if m.activeTab == "" {
		return "All"
	}
	return m.activeTab
}

func TestTagCommand(t *testing.T) {
	tmpDir := t.TempDir()
	primaryPath := filepath.Join(tmpDir, "config")

	content := `
Host web-server
    # tags: production
    HostName 10.0.0.1
`
	err := os.WriteFile(primaryPath, []byte(content), 0600)
	assert.NoError(t, err)

	mgr := config.NewManager(primaryPath)
	err = mgr.Load()
	assert.NoError(t, err)

	hosts := mgr.GetHosts()
	assert.Len(t, hosts, 1)

	t.Run("adds new tags to selected host", func(t *testing.T) {
		ctx := &mockContext{mgr: mgr, selectedHost: hosts[0]}
		err := commands.Dispatch(":tag aws k8s", ctx)
		assert.NoError(t, err)

		assert.True(t, ctx.reloaded)
		assert.Contains(t, ctx.alertText, "Tagged")

		updatedHosts := mgr.GetHosts()
		assert.Equal(t, []string{"production", "aws", "k8s"}, updatedHosts[0].Tags)
	})

	t.Run("removes tags from selected host", func(t *testing.T) {
		ctx := &mockContext{mgr: mgr, selectedHost: hosts[0]}
		err := commands.Dispatch(":untag aws", ctx)
		assert.NoError(t, err)

		assert.True(t, ctx.reloaded)
		assert.Contains(t, ctx.alertText, "Removed tags")

		updatedHosts := mgr.GetHosts()
		assert.Equal(t, []string{"production", "k8s"}, updatedHosts[0].Tags)
	})

	t.Run("error on missing arguments", func(t *testing.T) {
		ctx := &mockContext{mgr: mgr, selectedHost: hosts[0]}
		err := commands.Dispatch(":tag", ctx)
		assert.NoError(t, err)

		assert.Contains(t, ctx.errorText, "Usage")
	})
}

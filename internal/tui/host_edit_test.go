package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dotsem/tuSSHi/internal/config"
	"github.com/dotsem/tuSSHi/internal/tui/components"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestModel(t *testing.T, content string) *Model {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	mgr := config.NewManager(path)
	require.NoError(t, mgr.Load())
	return NewModel(mgr)
}

func readConfig(t *testing.T, m *Model) string {
	t.Helper()
	got, err := os.ReadFile(m.Manager.PrimaryPath)
	require.NoError(t, err)
	return string(got)
}

// TestHostFormEdit verifies that submitting the host form changes only the edited fields.
func TestHostFormEdit(t *testing.T) {
	const wildcard = "\nHost *\n    ForwardAgent yes\n    Port 2222\n"

	tests := []struct {
		name  string
		block string
		edit  func(m *Model)
		want  string
	}{
		{
			name:  "unknown, repeated and inherited options survive",
			block: "Host web\n    HostName a\n    IdentityAgent x\n    LocalForward 1 a:1\n    LocalForward 2 b:2\n",
			edit:  func(m *Model) { m.FormHost.Name = "b" },
			want:  "Host web\n    HostName b\n    IdentityAgent x\n    LocalForward 1 a:1\n    LocalForward 2 b:2\n",
		},
		{
			name:  "lowercase proxy jump and forward agent survive",
			block: "Host web\n    HostName a\n    proxyjump j\n    forwardagent no\n",
			edit:  func(m *Model) { m.FormHost.Name = "b" },
			want:  "Host web\n    HostName b\n    proxyjump j\n    forwardagent no\n",
		},
		{
			name:  "forward agent socket path survives",
			block: "Host web\n    HostName a\n    ForwardAgent $MY_SOCK\n",
			edit:  func(m *Model) { m.FormHost.Name = "b" },
			want:  "Host web\n    HostName b\n    ForwardAgent $MY_SOCK\n",
		},
		{
			name:  "clearing proxy jump and forward agent removes them",
			block: "Host web\n    HostName a\n    ProxyJump j\n    ForwardAgent no\n",
			edit:  func(m *Model) { m.FormProxyJump, m.FormForwardAgent = "", "" },
			want:  "Host web\n    HostName a\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel(t, tt.block+wildcard)
			m.FormAction = actionEdit
			m.SelectedIndex = 0
			_ = m.BuildHostForm(m.ActiveTab)
			require.Equal(t, "web", m.FormOriginalAlias)
			tt.edit(m)
			m.executeFormSubmit()
			assert.Equal(t, tt.want+wildcard, readConfig(t, m))
		})
	}
}

// TestServiceFormEdit verifies that a service edit keeps every option its form does not expose.
func TestServiceFormEdit(t *testing.T) {
	m := newTestModel(t, `Host git-work
    # tusshi: service
    # tags: work
    HostName ssh.example.com
    User git
    Port 443
    IdentityFile ~/.ssh/k
    IdentityAgent x
    ProxyJump j
    ForwardAgent yes
`)
	want := readConfig(t, m)

	ctx := &cmdContext{model: m}
	ctx.OpenServiceEdit("git-work")
	form, ok := m.ActiveComponent.(*components.Form)
	require.True(t, ok)
	form.OnSubmit()

	assert.Empty(t, m.ErrorText)
	assert.Equal(t, want, readConfig(t, m))
}

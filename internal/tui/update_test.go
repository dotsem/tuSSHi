package tui

import (
	"errors"
	"os"
	"testing"

	"github.com/dotsem/tuSSHi/internal/config"
	"github.com/dotsem/tuSSHi/internal/ssh"
	"github.com/dotsem/tuSSHi/internal/tui/components"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const twoServices = "Host one\n    # tusshi: service\nHost two\n    # tusshi: service\nHost web\n"

func lastToast(t *testing.T, m *Model) string {
	t.Helper()
	toasts := m.Toasts.Items()
	require.NotEmpty(t, toasts)
	return toasts[len(toasts)-1].Message
}

func TestSSHFinished(t *testing.T) {
	m := newTestModel(t, "Host web\n")
	require.NoError(t, os.WriteFile(m.Manager.PrimaryPath, []byte("Host changed\n"), 0600))

	m.Update(SSHFinishedMsg{})
	assert.Equal(t, "SSH session disconnected", lastToast(t, m))
	assert.Equal(t, []string{"changed"}, aliases(m), "config is reloaded")
	assert.True(t, m.PingResults["changed"].Pending)

	m.Update(SSHFinishedMsg{Err: errors.New("exit status 255")})
	assert.Equal(t, "SSH error: exit status 255", lastToast(t, m))
}

func TestStartupServiceChecks(t *testing.T) {
	failed := ssh.AuthResult{Error: "denied"}

	tests := []struct {
		name     string
		one, two ssh.AuthResult
		want     string
	}{
		{"all connected", ssh.AuthResult{OK: true}, ssh.AuthResult{OK: true}, "All services connected"},
		{"one failed", ssh.AuthResult{OK: true}, failed, "1 service(s) failed connection"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel(t, twoServices)
			assert.NotNil(t, m.Init())
			require.Equal(t, 2, m.PendingServiceChecks)

			m.Update(ServiceCheckResult{Alias: "one", Result: tt.one})
			assert.Empty(t, m.Toasts.Items(), "reports only once every check is done")
			m.Update(ServiceCheckResult{Alias: "two", Result: tt.two})
			assert.Equal(t, tt.want, lastToast(t, m))
			assert.Empty(t, m.FailedServiceNames)
		})
	}
}

func TestToastExpires(t *testing.T) {
	m := newTestModel(t, "")
	m.AddToast(components.ActionInfo, "hi")
	m.Update(components.ToastExpiredMsg{ID: m.Toasts.Items()[0].ID})
	assert.Empty(t, m.Toasts.Items())
}

func TestServiceActions(t *testing.T) {
	service := &config.Host{Alias: "one", IsService: true}

	t.Run("overlay lists services only and shows results", func(t *testing.T) {
		m := newTestModel(t, twoServices)
		_, cmd := m.executeCommand("svc")
		assert.NotNil(t, cmd)
		overlay, ok := m.ActiveComponent.(*components.Services)
		require.True(t, ok)
		assert.Len(t, overlay.Hosts, 2)

		m.Update(ServiceCheckResult{Alias: "one", Result: ssh.AuthResult{OK: true}})
		assert.True(t, overlay.Results["one"].Result.OK)
	})

	t.Run("add and edit open a form", func(t *testing.T) {
		for _, action := range []string{actionAdd, actionEdit} {
			m := newTestModel(t, twoServices)
			m.Update(components.ServiceActionMsg{Action: action, Host: service})
			assert.IsType(t, &components.Form{}, m.ActiveComponent, action)
		}
	})

	t.Run("delete asks first", func(t *testing.T) {
		m := newTestModel(t, twoServices)
		m.Update(components.ServiceActionMsg{Action: "delete", Host: service})
		assert.IsType(t, &components.Confirm{}, m.ActiveComponent)
	})

	t.Run("ping checks return a command", func(t *testing.T) {
		for _, action := range []string{"ping", "pingall"} {
			_, cmd := newTestModel(t, twoServices).Update(components.ServiceActionMsg{Action: action, Host: service})
			assert.NotNil(t, cmd, action)
		}
	})

	t.Run("editing an unknown service is an error", func(t *testing.T) {
		m := newTestModel(t, twoServices)
		m.executeCommand("svc edit web")
		assert.Contains(t, m.ErrorText, "not found")
		assert.Nil(t, m.ActiveComponent)
	})
}

func TestReloadKeepsHostsWhenConfigBreaks(t *testing.T) {
	m := newTestModel(t, "Host web\n")
	require.NoError(t, os.WriteFile(m.Manager.PrimaryPath, []byte("Match exec \"true\"\n"), 0600))
	m.Reload()
	assert.Contains(t, m.ErrorText, "Failed to load configs")
	assert.Equal(t, []string{"web"}, aliases(m))
}

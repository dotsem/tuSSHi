package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dotsem/tuSSHi/internal/tui/components"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const gitService = "Host github.com\n    # tusshi: service\n    HostName github.com\n    IdentityFile ~/.ssh/k\n"

// serviceModel returns a model for content with a fake HOME that holds the key pair ~/.ssh/k.
func serviceModel(t *testing.T, content string) (*Model, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	key := filepath.Join(home, ".ssh", "k")
	require.NoError(t, os.Mkdir(filepath.Dir(key), 0700))
	require.NoError(t, os.WriteFile(key, []byte("private"), 0600))
	require.NoError(t, os.WriteFile(key+".pub", []byte("public"), 0600))
	return newTestModel(t, content), key
}

// answer selects yes or no in the open confirmation dialog.
func answer(t *testing.T, m *Model, yes bool) {
	t.Helper()
	require.IsType(t, &components.Confirm{}, m.ActiveComponent)
	if yes {
		m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
}

// TestDeleteService verifies which files survive each answer.
func TestDeleteService(t *testing.T) {
	t.Run("declining keeps everything", func(t *testing.T) {
		m, key := serviceModel(t, gitService)
		m.executeCommand("svc rm github.com")
		answer(t, m, false)
		assert.Equal(t, gitService, readConfig(t, m))
		assert.FileExists(t, key)
	})

	t.Run("keeping the keys removes only the host", func(t *testing.T) {
		m, key := serviceModel(t, gitService)
		m.executeCommand("svc rm github.com")
		answer(t, m, true)
		answer(t, m, false)
		assert.Empty(t, readConfig(t, m))
		assert.FileExists(t, key)
		assert.FileExists(t, key+".pub")
	})

	t.Run("deleting the keys removes both files", func(t *testing.T) {
		m, key := serviceModel(t, gitService)
		m.executeCommand("svc rm github.com")
		answer(t, m, true)
		answer(t, m, true)
		assert.Empty(t, readConfig(t, m))
		assert.NoFileExists(t, key)
		assert.NoFileExists(t, key+".pub")
		assert.Nil(t, m.ActiveComponent)
	})

	t.Run("missing key file asks only once", func(t *testing.T) {
		m, key := serviceModel(t, gitService)
		require.NoError(t, os.Remove(key))
		m.executeCommand("svc rm github.com")
		answer(t, m, true)
		assert.Nil(t, m.ActiveComponent)
		assert.Empty(t, readConfig(t, m))
	})

	t.Run("failed config edit keeps the keys", func(t *testing.T) {
		m, key := serviceModel(t, gitService)
		m.executeCommand("svc rm github.com")
		answer(t, m, true)
		require.NoError(t, m.Manager.DeleteHost("github.com"))
		answer(t, m, true)
		assert.FileExists(t, key)
	})

	t.Run("key files that cannot be removed are reported", func(t *testing.T) {
		m, key := serviceModel(t, gitService)
		// Why: a directory with content cannot be removed, not even by root.
		require.NoError(t, os.Remove(key))
		require.NoError(t, os.MkdirAll(filepath.Join(key, "child"), 0700))
		m.executeCommand("svc rm github.com")
		answer(t, m, true)
		answer(t, m, true)
		assert.Empty(t, readConfig(t, m))
		assert.Contains(t, lastToast(t, m), "Failed to delete SSH key files")
	})

	t.Run("missing public key is not a failure", func(t *testing.T) {
		m, key := serviceModel(t, gitService)
		require.NoError(t, os.Remove(key+".pub"))
		m.executeCommand("svc rm github.com")
		answer(t, m, true)
		answer(t, m, true)
		assert.NoFileExists(t, key)
		assert.Contains(t, lastToast(t, m), "SSH key files deleted")
	})

	t.Run("unknown service is an error", func(t *testing.T) {
		m, _ := serviceModel(t, gitService)
		m.executeCommand("svc rm nope")
		assert.Nil(t, m.ActiveComponent)
		assert.Contains(t, m.ErrorText, "not found")
	})
}

// TestDeleteServiceKeepsSharedKey verifies that a key another block needs is never offered for deletion.
func TestDeleteServiceKeepsSharedKey(t *testing.T) {
	tests := []struct {
		name  string
		other string
	}{
		{"another host", "Host web\n    IdentityFile ~/.ssh/k\n"},
		{"second key of another host", "Host web\n    IdentityFile ~/.ssh/a\n    IdentityFile ~/.ssh/k\n"},
		{"other spelling of the path", "Host web\n    identityfile \"~/.ssh/../.ssh/k\"\n"},
		{"wildcard block", "Host *\n    IdentityFile ~/.ssh/k\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, key := serviceModel(t, gitService+tt.other)
			m.executeCommand("svc rm github.com")
			answer(t, m, true)
			assert.Nil(t, m.ActiveComponent)
			assert.Equal(t, tt.other, readConfig(t, m))
			assert.FileExists(t, key)
		})
	}

	t.Run("alias on the same host line", func(t *testing.T) {
		m, key := serviceModel(t, "Host github.com gh\n    # tusshi: service\n    IdentityFile ~/.ssh/k\n")
		m.executeCommand("svc rm github.com")
		answer(t, m, true)
		assert.Nil(t, m.ActiveComponent)
		assert.FileExists(t, key)
	})
}

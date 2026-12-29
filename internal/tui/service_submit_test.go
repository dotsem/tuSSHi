package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dotsem/tuSSHi/internal/tui/components"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeKeygen makes script the only command on PATH, which also keeps the real clipboard untouched.
func fakeKeygen(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	// #nosec G306 - the stub has to be executable
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ssh-keygen"), []byte("#!/bin/sh\n"+script), 0o700))
	t.Setenv("PATH", dir)
}

func githubForm(keySource, keyPath string) *ServiceFormState {
	return &ServiceFormState{Action: actionAdd, PresetAlias: "github.com", KeySource: keySource, KeyPath: keyPath}
}

func TestServiceSubmit(t *testing.T) {
	const saved = "Host github.com\n    # tusshi: service\n    HostName github.com\n    User git\n    IdentityFile ~/.ssh/new\n"

	t.Run("existing key is saved without generating", func(t *testing.T) {
		m, _ := serviceModel(t, "")
		fakeKeygen(t, "exit 1")
		m.executeServiceFormSubmit(githubForm(keySourceExisting, "~/.ssh/new"))
		assert.Empty(t, m.ErrorText)
		assert.Equal(t, saved, readConfig(t, m))
		assert.Contains(t, lastToast(t, m), "configured")
	})

	t.Run("generated key is shown", func(t *testing.T) {
		m, _ := serviceModel(t, "")
		fakeKeygen(t, `echo "ssh-ed25519 AAAA" > "$4.pub"`)
		m.executeServiceFormSubmit(githubForm(keySourceGenerate, "~/.ssh/new"))
		assert.Equal(t, saved, readConfig(t, m))
		alert, ok := m.ActiveComponent.(*components.Alert)
		require.True(t, ok)
		assert.Contains(t, alert.Message, "ssh-ed25519 AAAA")
	})

	t.Run("failed generation saves nothing", func(t *testing.T) {
		m, _ := serviceModel(t, "")
		fakeKeygen(t, "echo 'no space left'; exit 1")
		m.executeServiceFormSubmit(githubForm(keySourceGenerate, "~/.ssh/new"))
		assert.Contains(t, m.ErrorText, "no space left")
		assert.Empty(t, readConfig(t, m))
	})

	t.Run("unreadable public key is reported", func(t *testing.T) {
		m, _ := serviceModel(t, "")
		fakeKeygen(t, "exit 0")
		m.executeServiceFormSubmit(githubForm(keySourceGenerate, "~/.ssh/new"))
		assert.Contains(t, m.AlertText, "could not read public key")
	})

	t.Run("submitting again works after an outside edit", func(t *testing.T) {
		m, _ := serviceModel(t, "")
		require.NoError(t, os.WriteFile(m.Manager.PrimaryPath, []byte("Host outside\n"), 0600))
		m.executeServiceFormSubmit(githubForm(keySourceExisting, "~/.ssh/new"))
		assert.Contains(t, m.ErrorText, "changed on disk")
		m.executeServiceFormSubmit(githubForm(keySourceExisting, "~/.ssh/new"))
		assert.Equal(t, "Host outside\n"+saved, readConfig(t, m))
	})

	t.Run("default path never points at an existing key", func(t *testing.T) {
		m, key := serviceModel(t, "")
		require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(key), "id_ed25519_github"), nil, 0600))
		form := githubForm(keySourceExisting, "")
		m.executeServiceFormSubmit(form)
		assert.Equal(t, "~/.ssh/id_ed25519_github_1", form.KeyPath)
	})
}

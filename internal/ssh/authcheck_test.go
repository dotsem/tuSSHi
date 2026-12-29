package ssh

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeSSH makes script the only command on PATH, named ssh, and returns its directory.
func fakeSSH(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	// #nosec G306 - the stub has to be executable
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\n"+script), 0o700))
	t.Setenv("PATH", dir)
	return dir
}

func TestCheckAuth(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   AuthResult
	}{
		{"shell opened", "exit 0", AuthResult{OK: true}},
		{"git host closes the session", "echo 'no shell access' >&2; exit 1", AuthResult{OK: true}},
		{"ssh failure reports the first line", "echo 'Permission denied' >&2; echo more >&2; exit 255", AuthResult{Error: "Permission denied"}},
		{"silent failure still has a message", "exit 255", AuthResult{Error: "exit status 255"}},
		{"killed process is not a success", "kill -9 $$", AuthResult{Error: "signal: killed"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeSSH(t, tt.script)
			assert.Equal(t, tt.want, CheckAuth("github.com"))
		})
	}

	t.Run("missing ssh is a failure", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		result := CheckAuth("github.com")
		assert.False(t, result.OK)
		assert.NotEmpty(t, result.Error)
	})

	t.Run("alias is never parsed as an option", func(t *testing.T) {
		argsFile := filepath.Join(fakeSSH(t, stubSSH), "args")
		t.Setenv("SSH_ARGS_FILE", argsFile)
		CheckAuth("-oProxyCommand=touch injected")

		// #nosec G304 - the path is inside the test's temp dir
		args, err := os.ReadFile(argsFile)
		require.NoError(t, err)
		assert.Contains(t, string(args), "BatchMode=yes\n")
		assert.Contains(t, string(args), "\n--\n-oProxyCommand=touch injected\n")
	})
}

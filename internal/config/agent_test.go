package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	bitwardenSock    = "~/.bitwarden-ssh-agent.sock"
	socketWithSpaces = "~/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	got, err := os.ReadFile(filepath.Clean(path))
	require.NoError(t, err)
	return string(got)
}

func TestSetGlobalAgent(t *testing.T) {
	tests := []struct {
		name    string
		content string
		socket  string
		want    string
	}{
		{
			name:    "empty config",
			content: "",
			socket:  bitwardenSock,
			want:    "Host *\n    IdentityAgent ~/.bitwarden-ssh-agent.sock\n",
		},
		{
			name:    "block is appended last and other hosts are unchanged",
			content: "# top\nHost web\n  LocalForward 1 a:1\n  IdentityAgent ~/own.sock\n",
			socket:  bitwardenSock,
			want:    "# top\nHost web\n  LocalForward 1 a:1\n  IdentityAgent ~/own.sock\nHost *\n    IdentityAgent ~/.bitwarden-ssh-agent.sock\n",
		},
		{
			name:    "existing wildcard block keeps its options and comments",
			content: "Host *\n  # keep\n  Compression yes # why\n\n# next\nHost web\n  User a\n",
			socket:  bitwardenSock,
			want:    "Host *\n  # keep\n  Compression yes # why\n  IdentityAgent ~/.bitwarden-ssh-agent.sock\n\n# next\nHost web\n  User a\n",
		},
		{
			name:    "switching replaces the value in place and quotes spaces",
			content: "Host *\n  identityagent ~/old.sock # mine\n  User a\n",
			socket:  socketWithSpaces,
			want:    "Host *\n  identityagent \"" + socketWithSpaces + "\" # mine\n  User a\n",
		},
		{
			name:    "option above the first host is updated there",
			content: "IdentityAgent ~/old.sock\nHost *\n  User a\n",
			socket:  bitwardenSock,
			want:    "IdentityAgent ~/.bitwarden-ssh-agent.sock\nHost *\n  User a\n",
		},
		{
			name:    "duplicate global values are reduced to one",
			content: "Host *\n  IdentityAgent ~/a\n  IdentityAgent ~/b\nHost web\n  IdentityAgent ~/own\nHost *\n  User a\n  IdentityAgent ~/c\n",
			socket:  bitwardenSock,
			want:    "Host *\n  IdentityAgent ~/.bitwarden-ssh-agent.sock\nHost web\n  IdentityAgent ~/own\nHost *\n  User a\n",
		},
		{
			name:    "wildcard block with an exception is not global",
			content: "Host * !web\n  IdentityAgent ~/a\n",
			socket:  bitwardenSock,
			want:    "Host * !web\n  IdentityAgent ~/a\nHost *\n    IdentityAgent ~/.bitwarden-ssh-agent.sock\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := loadManager(t, tt.content)
			require.NoError(t, mgr.SetGlobalAgent(tt.socket))
			assert.Equal(t, tt.want, readFile(t, mgr.PrimaryPath))

			require.NoError(t, mgr.Load())
			assert.Equal(t, tt.socket, mgr.GlobalAgent())
		})
	}

	t.Run("config that failed to load is not overwritten", func(t *testing.T) {
		mgr := loadManager(t, "")
		const broken = "Match exec true\n"
		require.NoError(t, os.WriteFile(mgr.PrimaryPath, []byte(broken), 0600))
		require.Error(t, mgr.Load())

		require.Error(t, mgr.SetGlobalAgent(bitwardenSock))
		assert.Equal(t, broken, readFile(t, mgr.PrimaryPath))
	})
}

func TestGlobalAgentInIncludedFile(t *testing.T) {
	dir := t.TempDir()
	primary, included := filepath.Join(dir, "config"), filepath.Join(dir, "extra")
	primaryContent := "Include " + included + "\nHost *\n    User a\n"
	require.NoError(t, os.WriteFile(primary, []byte(primaryContent), 0600))
	require.NoError(t, os.WriteFile(included, []byte("Host *\n    IdentityAgent ~/old\n    Port 22\n"), 0600))
	mgr := NewManager(primary)
	require.NoError(t, mgr.Load())

	require.NoError(t, mgr.SetGlobalAgent(bitwardenSock))
	assert.Equal(t, primaryContent, readFile(t, primary))
	assert.Equal(t, "Host *\n    IdentityAgent "+bitwardenSock+"\n    Port 22\n", readFile(t, included))

	require.NoError(t, mgr.ClearGlobalAgent())
	assert.Equal(t, primaryContent, readFile(t, primary))
	assert.Equal(t, "Host *\n    Port 22\n", readFile(t, included))
}

func TestClearGlobalAgent(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"block left empty is removed", "Host web\n  User a\nHost *\n  IdentityAgent ~/a\n\n", "Host web\n  User a\n"},
		{"block with options stays", "Host *\n  IdentityAgent ~/a\n  User b\n", "Host *\n  User b\n"},
		{"block with a comment stays", "Host *\n  # note\n  IdentityAgent ~/a\n", "Host *\n  # note\n"},
		{"block that was already empty stays", "Host *\nHost web\n  User a\n", "Host *\nHost web\n  User a\n"},
		{"option above the first host is removed", "User b\nIdentityAgent ~/a\nHost web\n", "User b\nHost web\n"},
		{"per-host value stays", "Host web\n  IdentityAgent ~/own\n", "Host web\n  IdentityAgent ~/own\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := loadManager(t, tt.content)
			require.NoError(t, mgr.ClearGlobalAgent())
			assert.Equal(t, tt.want, readFile(t, mgr.PrimaryPath))
			assert.Empty(t, mgr.GlobalAgent())
		})
	}
}

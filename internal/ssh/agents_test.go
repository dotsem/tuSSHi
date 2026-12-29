package ssh

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const socketWithSpaces = "~/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock"

// listenIn creates a real socket through a relative path, because temp paths exceed the socket length limit.
func listenIn(t *testing.T, home, socket string) {
	t.Helper()
	path := filepath.Join(home, socket[2:])
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
	t.Chdir(filepath.Dir(path))
	listener, err := net.Listen("unix", filepath.Base(path))
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
}

func TestDetectAgents(t *testing.T) {
	t.Run("no sockets", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		assert.Empty(t, DetectAgents())
	})

	t.Run("only existing sockets", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		listenIn(t, home, socketWithSpaces)
		require.NoError(t, os.WriteFile(filepath.Join(home, ".bitwarden-ssh-agent.sock"), nil, 0600))

		agents := DetectAgents()

		require.Len(t, agents, 1, "a regular file is not a socket")
		assert.Equal(t, socketWithSpaces, agents[0].Socket)
	})
}

func TestFindAgent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	for _, path := range []string{"~/.bitwarden-ssh-agent.sock", filepath.Join(home, ".bitwarden-ssh-agent.sock")} {
		agent, ok := FindAgent(path)
		assert.True(t, ok, path)
		assert.Equal(t, "Bitwarden", agent.Name)
	}

	_, ok := FindAgent("~/custom.sock")
	assert.False(t, ok)
}

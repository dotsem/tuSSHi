package config

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDeleteHostKeepsNextComment verifies which comments go with a host and which belong to what follows it.
func TestDeleteHostKeepsNextComment(t *testing.T) {
	const next = "# about b\n# more about b\nHost b\n    User y\n"

	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"comment of the next host stays", "Host p\n    User z\n\nHost a\n    User x\n\n" + next, "Host p\n    User z\n\n" + next},
		{"first host in the file", "Host a\n    User x\n\n" + next, next},
		{"options above the first host", "User me\n\nHost a\n    User x\n\n" + next, "User me\n\n" + next},
		{"comment at the end of the file", "Host a\n    User x\n\n# vim: ft=sshconfig\n", "# vim: ft=sshconfig\n"},
		{"indented comment goes with the host", "Host a\n    User x\n    # about a\n\n" + next, next},
		{"comment between options goes with the host", "Host a\n# about a\n    User x\n" + next, next},
		{"tags go with the host", "Host p\nHost a\nUser x\n# tags: prod\n" + next, "Host p\n" + next},
		{"service marker goes with the host", "Host p\nHost a\nUser x\n# tusshi: service\n" + next, "Host p\n" + next},
		{"blank lines do not pile up", "Host p\n\nHost a\n\nHost b\n", "Host p\n\nHost b\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := loadManager(t, tt.content)
			require.NoError(t, mgr.DeleteHost("a"))
			assert.Equal(t, tt.want, readFile(t, mgr.PrimaryPath))
		})
	}
}

// TestDeleteOnlyHostOfNewFile verifies deleting from a config that was created in memory.
func TestDeleteOnlyHostOfNewFile(t *testing.T) {
	mgr := NewManager(filepath.Join(t.TempDir(), "config"))
	require.NoError(t, mgr.Load())
	require.NoError(t, mgr.AddHost(mgr.PrimaryPath, &Host{Alias: "a", User: "x\n# note"}))
	require.NoError(t, mgr.DeleteHost("a"))
	assert.Equal(t, "# note\n", readFile(t, mgr.PrimaryPath))
}

// TestMoveHostKeepsNextComment verifies that the target file only receives lines of the moved host.
func TestMoveHostKeepsNextComment(t *testing.T) {
	const rest = "\n# about b\nHost b\n    User y\n"

	tests := []struct{ name, content, want string }{
		{"whole block", "Host p\nHost a\n    User x\n" + rest, "Include work\nHost p\n# about b\nHost b\n    User y\n"},
		{"one alias of a block", "Host a c\n    User x\n" + rest, "Include work\nHost c\n    User x\n" + rest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := loadManager(t, tt.content)
			target := filepath.Join(filepath.Dir(mgr.PrimaryPath), "work")
			require.NoError(t, mgr.MoveHost("a", target))
			assert.Equal(t, "Host a\n    User x\n\n", readFile(t, target))
			assert.Equal(t, tt.want, readFile(t, mgr.PrimaryPath))
		})
	}
}

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIsKeyUsedElsewhere verifies that a key only counts as unused when nothing else can need it.
func TestIsKeyUsedElsewhere(t *testing.T) {
	const service = "Host gh\n    IdentityFile ~/.ssh/k\n"

	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{"only the host itself", service, false},
		{"another host has another key", service + "Host web\n    IdentityFile ~/.ssh/other\n", false},
		{"another host", service + "Host web\n    IdentityFile ~/.ssh/k\n", true},
		{"home directory token", service + "Host web\n    IdentityFile %d/.ssh/k\n", true},
		{"environment variable", service + "Host web\n    IdentityFile ${HOME}/.ssh/k\n", true},
		{"quoted path", service + "Host web\n    IdentityFile \"~/.ssh/k\"\n", true},
		{"second block with the same alias", service + service, true},
		{"alias on the same line", "Host gh git\n    IdentityFile ~/.ssh/k\n", true},
		{"option above the first host", "IdentityFile ~/.ssh/k\n" + service, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := loadManager(t, tt.content)
			assert.Equal(t, tt.want, mgr.IsKeyUsedElsewhere("~/.ssh/k", "gh"))
		})
	}

	t.Run("included file that cannot be parsed", func(t *testing.T) {
		mgr := loadManager(t, "Include work\n"+service)
		work := filepath.Join(filepath.Dir(mgr.PrimaryPath), "work")
		require.NoError(t, os.WriteFile(work, []byte("Match exec true\n"), 0600))
		require.NoError(t, mgr.Load())
		assert.True(t, mgr.IsKeyUsedElsewhere("~/.ssh/k", "gh"))

		require.NoError(t, os.WriteFile(work, []byte("Host web\n"), 0600))
		require.NoError(t, mgr.Load())
		assert.False(t, mgr.IsKeyUsedElsewhere("~/.ssh/k", "gh"))
	})
}

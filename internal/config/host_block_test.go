package config

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDeleteHost verifies that only the requested alias disappears.
func TestDeleteHost(t *testing.T) {
	const options = "\n    HostName 10.0.0.1\n"

	tests := []struct {
		name    string
		content string
		alias   string
		want    string
	}{
		{"single alias removes the block", "Host a" + options + "Host b" + options, "a", "Host b" + options},
		{"first alias keeps the others", "Host a b c" + options, "a", "Host b c" + options},
		{"last alias keeps the others", "Host a b c" + options, "c", "Host a b" + options},
		{"block with only negations left is removed", "Host a !b" + options, "a", ""},
		{"options above the first host survive", "User me\n\nHost *" + options, "*", "User me\n\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := loadManager(t, tt.content)
			require.NoError(t, mgr.DeleteHost(tt.alias))
			assert.Equal(t, tt.want, readFile(t, mgr.PrimaryPath))
		})
	}

	t.Run("unknown alias is an error and changes nothing", func(t *testing.T) {
		mgr := loadManager(t, richHost)
		assert.ErrorContains(t, mgr.DeleteHost("nope"), "not found")
		assert.Equal(t, richHost, readFile(t, mgr.PrimaryPath))
	})
}

// TestMoveHost verifies that a host moves with its options and leaves everything else in place.
func TestMoveHost(t *testing.T) {
	t.Run("new file is created and included", func(t *testing.T) {
		mgr := loadManager(t, richHost)
		target := filepath.Join(filepath.Dir(mgr.PrimaryPath), "work")
		require.NoError(t, mgr.MoveHost("db", target))

		assert.Equal(t, "Host db\n    HostName 10.0.0.2\n", readFile(t, target))
		primary := readFile(t, mgr.PrimaryPath)
		assert.Contains(t, primary, "Include work\n")
		assert.NotContains(t, primary, "Host db")

		require.NoError(t, mgr.Load())
		assert.Equal(t, target, loadedHost(t, mgr, "db").SourceFile)
		assert.Equal(t, mgr.PrimaryPath, loadedHost(t, mgr, "web").SourceFile)
	})

	t.Run("tracked file keeps its hosts", func(t *testing.T) {
		mgr := loadManager(t, richHost)
		target := filepath.Join(filepath.Dir(mgr.PrimaryPath), "work")
		require.NoError(t, mgr.AddHost(target, &Host{Alias: "old", Name: "10.0.0.9"}))
		require.NoError(t, mgr.MoveHost("db", target))

		require.NoError(t, mgr.Load())
		assert.Equal(t, target, loadedHost(t, mgr, "old").SourceFile)
		assert.Equal(t, target, loadedHost(t, mgr, "db").SourceFile)
	})

	t.Run("other aliases of the block stay behind", func(t *testing.T) {
		mgr := loadManager(t, "Host a b\n    HostName 10.0.0.1\n")
		target := filepath.Join(filepath.Dir(mgr.PrimaryPath), "work")
		require.NoError(t, mgr.MoveHost("a", target))

		assert.Equal(t, "Host a\n    HostName 10.0.0.1\n", readFile(t, target))
		assert.Contains(t, readFile(t, mgr.PrimaryPath), "Host b\n    HostName 10.0.0.1\n")
	})

	t.Run("moving to the same file keeps the host", func(t *testing.T) {
		mgr := loadManager(t, singleHost)
		require.NoError(t, mgr.MoveHost("web", mgr.PrimaryPath))
		assert.Equal(t, singleHost, readFile(t, mgr.PrimaryPath))
	})

	t.Run("unknown alias creates no file", func(t *testing.T) {
		mgr := loadManager(t, richHost)
		target := filepath.Join(filepath.Dir(mgr.PrimaryPath), "work")
		assert.ErrorContains(t, mgr.MoveHost("nope", target), "not found")
		assert.NoFileExists(t, target)
	})
}

// TestAddServiceHost verifies the exact block and that it loads back as a service.
func TestAddServiceHost(t *testing.T) {
	const block = "Host gh\n    # tusshi: service\n    HostName github.com\n    User git\n    Port 443\n    IdentityFile ~/.ssh/k\n"
	service := &Host{Alias: "gh", Name: "github.com", User: "git", Port: "443", IdentityFile: "~/.ssh/k"}

	t.Run("appended to an existing config", func(t *testing.T) {
		mgr := loadManager(t, singleHost)
		require.NoError(t, mgr.AddServiceHost(service))
		assert.Equal(t, singleHost+block, readFile(t, mgr.PrimaryPath))
		require.NoError(t, mgr.Load())
		assert.True(t, loadedHost(t, mgr, "gh").IsService)
		assert.False(t, loadedHost(t, mgr, "web").IsService)
	})

	t.Run("primary config is created when missing", func(t *testing.T) {
		mgr := NewManager(filepath.Join(t.TempDir(), ".ssh", "config"))
		require.NoError(t, mgr.AddServiceHost(service))
		assert.Equal(t, block, readFile(t, mgr.PrimaryPath))
	})
}

func TestFindConfigFile(t *testing.T) {
	mgr := loadManager(t, singleHost)
	work := filepath.Join(filepath.Dir(mgr.PrimaryPath), "work.conf")
	require.NoError(t, mgr.AddConfigFile(work))

	for _, name := range []string{work, "work.conf", "work"} {
		got, found := mgr.FindConfigFile(name)
		assert.True(t, found, name)
		assert.Equal(t, work, got, name)
	}
	_, found := mgr.FindConfigFile("wor")
	assert.False(t, found)
}

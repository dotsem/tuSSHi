package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const singleHost = "Host web\n    HostName 10.0.0.1\n"

// TestUntrackedFilesAreNotOverwritten verifies that no operation writes over a file that was never parsed.
func TestUntrackedFilesAreNotOverwritten(t *testing.T) {
	const secret = "PRIVATE KEY"

	tests := []struct {
		name string
		run  func(mgr *Manager, target string) error
	}{
		{"move host", func(mgr *Manager, target string) error { return mgr.MoveHost("web", target) }},
		{"add host", func(mgr *Manager, target string) error { return mgr.AddHost(target, &Host{Alias: "db"}) }},
		{"add config file", func(mgr *Manager, target string) error { return mgr.AddConfigFile(target) }},
		{"rename config file", func(mgr *Manager, target string) error {
			source := filepath.Join(filepath.Dir(target), "tracked")
			if err := mgr.AddConfigFile(source); err != nil {
				return err
			}
			return mgr.RenameConfigFile(source, target)
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := loadManager(t, singleHost)
			target := filepath.Join(filepath.Dir(mgr.PrimaryPath), "id_ed25519")
			require.NoError(t, os.WriteFile(target, []byte(secret), 0600))

			assert.ErrorContains(t, tt.run(mgr, target), "already exists")

			assert.Equal(t, secret, readFile(t, target))
			assert.Contains(t, readFile(t, mgr.PrimaryPath), singleHost)
			assert.NotContains(t, readFile(t, mgr.PrimaryPath), "id_ed25519")
			loadedHost(t, mgr, "web")
		})
	}
}

// TestUnparsablePrimaryIsNotOverwritten verifies that a primary config that failed to load survives every add.
func TestUnparsablePrimaryIsNotOverwritten(t *testing.T) {
	const content = "Match exec \"true\"\n    User me\n\n" + singleHost

	tests := []struct {
		name string
		run  func(mgr *Manager) error
	}{
		{"add host", func(mgr *Manager) error { return mgr.AddHost(mgr.PrimaryPath, &Host{Alias: "db"}) }},
		{"add service host", func(mgr *Manager) error { return mgr.AddServiceHost(&Host{Alias: "github.com"}) }},
		{"add config file", func(mgr *Manager) error {
			return mgr.AddConfigFile(filepath.Join(filepath.Dir(mgr.PrimaryPath), "work"))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config")
			require.NoError(t, os.WriteFile(path, []byte(content), 0600))
			mgr := NewManager(path)
			require.Error(t, mgr.Load())

			assert.Error(t, tt.run(mgr))
			assert.Equal(t, content, readFile(t, path))
		})
	}
}

// TestAddConfigFileCanBeRetried verifies that a failed attempt leaves nothing behind that blocks the next one.
func TestAddConfigFileCanBeRetried(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	work := filepath.Join(filepath.Dir(path), "work")
	require.NoError(t, os.WriteFile(path, []byte("Match exec true\n"), 0600))
	mgr := NewManager(path)
	require.Error(t, mgr.Load())
	require.Error(t, mgr.AddConfigFile(work))
	assert.NoFileExists(t, work)

	require.NoError(t, os.WriteFile(path, []byte(singleHost), 0600))
	require.NoError(t, mgr.Load())
	require.NoError(t, mgr.AddConfigFile(work))
	assert.Equal(t, "# SSH config file created by tusshi\n", readFile(t, work))
	assert.Equal(t, "Include work\n"+singleHost, readFile(t, path))
}

// TestRenameConfigFileCase verifies a rename that only changes case, which is the same file on macOS and Windows.
func TestRenameConfigFileCase(t *testing.T) {
	mgr := loadManager(t, singleHost)
	dir := filepath.Dir(mgr.PrimaryPath)
	require.NoError(t, mgr.AddConfigFile(filepath.Join(dir, "work")))
	require.NoError(t, mgr.RenameConfigFile(filepath.Join(dir, "work"), filepath.Join(dir, "Work")))

	entries, err := filepath.Glob(filepath.Join(dir, "[Ww]ork"))
	require.NoError(t, err)
	assert.Equal(t, []string{filepath.Join(dir, "Work")}, entries)
	assert.Contains(t, readFile(t, mgr.PrimaryPath), "Include Work\n")
}

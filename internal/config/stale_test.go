package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// staleManager returns a manager with host web in the primary config and host db in the included file work.
func staleManager(t *testing.T) (mgr *Manager, work string) {
	t.Helper()
	mgr = loadManager(t, "Include work\n"+singleHost)
	work = filepath.Join(filepath.Dir(mgr.PrimaryPath), "work")
	require.NoError(t, os.WriteFile(work, []byte("Host db\n"), 0600))
	require.NoError(t, mgr.Load())
	return mgr, work
}

// TestOutsideEditsSurvive verifies that nothing is written, moved or removed when a file changed after loading.
func TestOutsideEditsSurvive(t *testing.T) {
	tests := []struct {
		name string
		run  func(mgr *Manager, work string) error
	}{
		{"add host", func(mgr *Manager, _ string) error { return mgr.AddHost(mgr.PrimaryPath, &Host{Alias: "n"}) }},
		{"add service host", func(mgr *Manager, _ string) error { return mgr.AddServiceHost(&Host{Alias: "n"}) }},
		{"update host", func(mgr *Manager, _ string) error { return mgr.UpdateHost("web", &Host{Alias: "n"}) }},
		{"delete host", func(mgr *Manager, _ string) error { return mgr.DeleteHost("web") }},
		{"move out of the changed file", func(mgr *Manager, work string) error { return mgr.MoveHost("web", work) }},
		{"move into the changed file", func(mgr *Manager, _ string) error { return mgr.MoveHost("db", mgr.PrimaryPath) }},
		{"set agent", func(mgr *Manager, _ string) error { return mgr.SetGlobalAgent("~/a.sock") }},
		{"add config file", func(mgr *Manager, work string) error { return mgr.AddConfigFile(work + "2") }},
		{"rename config file", func(mgr *Manager, work string) error { return mgr.RenameConfigFile(work, work+"2") }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr, work := staleManager(t)
			edited := readFile(t, mgr.PrimaryPath) + "Host outside\n"
			require.NoError(t, os.WriteFile(mgr.PrimaryPath, []byte(edited), 0600))

			assert.ErrorContains(t, tt.run(mgr, work), "changed on disk")
			assert.Equal(t, edited, readFile(t, mgr.PrimaryPath))
			assert.Equal(t, "Host db\n", readFile(t, work))
			assert.NoFileExists(t, work+"2")

			require.NoError(t, mgr.Load())
			assert.NoError(t, tt.run(mgr, work), "works again after a reload")
			loadedHost(t, mgr, "outside")
		})
	}

	t.Run("delete config file that gained a host", func(t *testing.T) {
		mgr, work := staleManager(t)
		require.NoError(t, mgr.DeleteHost("db"))
		require.NoError(t, os.WriteFile(work, []byte("Host outside\n"), 0600))
		assert.ErrorContains(t, mgr.DeleteConfigFile(work), "changed on disk")
		assert.Equal(t, "Host outside\n", readFile(t, work))
	})

	t.Run("delete config file that is already gone", func(t *testing.T) {
		mgr, work := staleManager(t)
		require.NoError(t, mgr.DeleteHost("db"))
		require.NoError(t, os.Remove(work))
		require.NoError(t, mgr.DeleteConfigFile(work))
		assert.Equal(t, singleHost, readFile(t, mgr.PrimaryPath))
	})

	t.Run("primary config created after loading", func(t *testing.T) {
		mgr := NewManager(filepath.Join(t.TempDir(), "config"))
		require.NoError(t, mgr.Load())
		require.NoError(t, os.WriteFile(mgr.PrimaryPath, []byte(singleHost), 0600))
		assert.Error(t, mgr.AddHost(mgr.PrimaryPath, &Host{Alias: "n"}))
		assert.Equal(t, singleHost, readFile(t, mgr.PrimaryPath))
	})

	t.Run("repeated saves are not mistaken for outside edits", func(t *testing.T) {
		mgr, work := staleManager(t)
		renamed := work + "2"
		require.NoError(t, mgr.AddHost(work, &Host{Alias: "x"}))
		require.NoError(t, mgr.DeleteHost("x"))
		require.NoError(t, mgr.RenameConfigFile(work, renamed))
		require.NoError(t, mgr.DeleteHost("db"))
		require.NoError(t, mgr.DeleteConfigFile(renamed))
		require.NoError(t, mgr.AddConfigFile(work))
	})
}

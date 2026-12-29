package tui

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestHostFormAdd verifies which file a new host is saved in for each kind of tab.
func TestHostFormAdd(t *testing.T) {
	const content = "Host web\n    # tags: prod\n"

	add := func(m *Model, tab string) {
		m.ActiveTab = tab
		m.FormAction = actionAdd
		_ = m.BuildHostForm(m.ActiveTab)
		m.FormHost.Alias = "db"
		m.executeFormSubmit()
	}

	t.Run("config tab saves in that file", func(t *testing.T) {
		m := newTestModel(t, content)
		add(m, m.Manager.PrimaryPath)
		assert.Equal(t, content+"Host db\n", readConfig(t, m))
	})

	t.Run("tag tab is not used as a file name", func(t *testing.T) {
		t.Chdir(t.TempDir())
		m := newTestModel(t, content)
		add(m, "#prod")
		stray, err := filepath.Glob("*")
		assert.NoError(t, err)
		assert.Empty(t, stray)
		assert.Equal(t, content+"Host db\n", readConfig(t, m))
	})
}

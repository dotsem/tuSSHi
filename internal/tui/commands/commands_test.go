package commands_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dotsem/tuSSHi/internal/config"
	"github.com/dotsem/tuSSHi/internal/tui/commands"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newContext returns a context with host web selected and an empty included config named work.
func newContext(t *testing.T) (*mockContext, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	require.NoError(t, os.WriteFile(path, []byte("Host web\n"), 0600))
	mgr := config.NewManager(path)
	require.NoError(t, mgr.Load())
	selected := mgr.GetHosts()[0]
	require.NoError(t, mgr.AddConfigFile(filepath.Join(dir, "work")))
	return &mockContext{mgr: mgr, selectedHost: selected}, dir
}

func dispatch(t *testing.T, ctx *mockContext, raw string) {
	t.Helper()
	require.NoError(t, commands.Dispatch(raw, ctx))
}

// TestCommandRouting verifies which action each command and its alternatives trigger.
func TestCommandRouting(t *testing.T) {
	tests := map[string]string{
		":q":              "quit",
		":help":           "help",
		":agent":          "agent",
		":n":              "form add",
		":edit":           "form edit",
		":ping":           "ping web",
		":pingall":        "ping all",
		":svc":            "services",
		":service add":    "service form add",
		":svc e git":      "service edit git",
		":services rm it": "service delete it",
	}
	for raw, want := range tests {
		t.Run(raw, func(t *testing.T) {
			ctx, _ := newContext(t)
			dispatch(t, ctx, raw)
			assert.Equal(t, []string{want}, ctx.calls)
		})
	}

	t.Run("empty input does nothing", func(t *testing.T) {
		ctx, _ := newContext(t)
		dispatch(t, ctx, ":  ")
		assert.Empty(t, ctx.calls)
	})
	t.Run("unknown command is an error", func(t *testing.T) {
		ctx, _ := newContext(t)
		assert.EqualError(t, commands.Dispatch(":nope", ctx), "unknown command: nope")
	})
	t.Run("host commands do nothing without a selection", func(t *testing.T) {
		for _, raw := range []string{":edit", ":rm", ":mv work", ":ping"} {
			ctx, _ := newContext(t)
			ctx.selectedHost = nil
			dispatch(t, ctx, raw)
			assert.Empty(t, ctx.calls, raw)
			assert.Empty(t, ctx.errorText, raw)
		}
	})
}

// TestCommandErrors verifies that wrong arguments are explained and change nothing.
func TestCommandErrors(t *testing.T) {
	tests := []struct{ raw, tab, want string }{
		{":mv", "", "Usage"},
		{":svc edit", "", "Usage"},
		{":svc rm", "", "Usage"},
		{":addconf", "", "Usage"},
		{":addconf work", "", "already tracked"},
		{":mvconf", "", "<old-name> <new-name>"},
		{":mvconf", "work", "Usage: :rename-config <new-name>"},
		{":mvconf new", "", "Cannot rename from 'All' tab"},
		{":mvconf nope new", "", "not found"},
		{":mvconf config new", "", "primary"},
		{":rmconf", "", "Usage"},
		{":rmconf nope", "", "not found"},
		{":rmconf config", "", "primary"},
		{":untag", "", "Usage"},
		{":tag web", "", "Usage"},
		{":untag web", "", "Usage"},
	}
	for _, tt := range tests {
		t.Run(tt.raw+" on tab "+tt.tab, func(t *testing.T) {
			ctx, dir := newContext(t)
			ctx.activeTab = tt.tab
			dispatch(t, ctx, tt.raw)
			assert.Contains(t, ctx.errorText, tt.want)
			assert.Empty(t, ctx.alertText)
			assert.FileExists(t, filepath.Join(dir, "work"))
		})
	}

	t.Run("tagging without a selection", func(t *testing.T) {
		for _, raw := range []string{":tag aws", ":untag aws"} {
			ctx, _ := newContext(t)
			ctx.selectedHost = nil
			dispatch(t, ctx, raw)
			assert.Equal(t, "No connection selected", ctx.errorText)
		}
	})
}

func TestMoveAndDeleteHost(t *testing.T) {
	sourceOf := func(ctx *mockContext) string {
		for _, h := range ctx.mgr.GetHosts() {
			if h.Alias == "web" {
				return filepath.Base(h.SourceFile)
			}
		}
		return ""
	}

	t.Run("move to a known or a new config", func(t *testing.T) {
		for _, target := range []string{"work", "fresh"} {
			ctx, dir := newContext(t)
			dispatch(t, ctx, ":mv "+target)
			assert.Empty(t, ctx.errorText)
			assert.Equal(t, target, sourceOf(ctx))
			assert.FileExists(t, filepath.Join(dir, target))
		}
	})

	t.Run("move refuses to overwrite another file", func(t *testing.T) {
		ctx, dir := newContext(t)
		key := filepath.Join(dir, "id_ed25519")
		require.NoError(t, os.WriteFile(key, []byte("key"), 0600))
		dispatch(t, ctx, ":mv id_ed25519")
		assert.Contains(t, ctx.errorText, "already exists")
		assert.Equal(t, "config", sourceOf(ctx))
	})

	t.Run("delete reports both outcomes", func(t *testing.T) {
		ctx, _ := newContext(t)
		dispatch(t, ctx, ":rm")
		assert.Empty(t, sourceOf(ctx))
		dispatch(t, ctx, ":rm")
		require.Len(t, ctx.calls, 2)
		assert.Contains(t, ctx.calls[0], "Deleted connection")
		assert.Contains(t, ctx.calls[1], "Delete error")
	})
}

// TestConfigCommandsFollowTab verifies that the active tab follows the file it shows.
func TestConfigCommandsFollowTab(t *testing.T) {
	ctx, dir := newContext(t)

	dispatch(t, ctx, ":addconf extra")
	assert.Equal(t, filepath.Join(dir, "extra"), ctx.activeTab)

	dispatch(t, ctx, ":mvconf renamed")
	assert.Equal(t, filepath.Join(dir, "renamed"), ctx.activeTab)

	dispatch(t, ctx, ":mvconf work other")
	assert.Equal(t, filepath.Join(dir, "renamed"), ctx.activeTab)

	dispatch(t, ctx, ":rmconf")
	assert.Equal(t, "All", ctx.activeTab)
	assert.NoFileExists(t, filepath.Join(dir, "renamed"))
	assert.Empty(t, ctx.errorText)
}

func TestHelpOptions(t *testing.T) {
	options := commands.HelpOptions()
	require.NotEmpty(t, options)
	for _, option := range options {
		assert.NotEmpty(t, option.Shortcut)
		assert.NotEmpty(t, option.Description)
	}
}

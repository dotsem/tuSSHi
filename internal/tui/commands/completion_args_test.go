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

func writeConfig(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
}

func findHost(t *testing.T, mgr *config.Manager, alias string) *config.Host {
	t.Helper()
	for _, h := range mgr.GetHosts() {
		if h.Alias == alias {
			return h
		}
	}
	require.Failf(t, "host not found", "alias %q", alias)
	return nil
}

func TestCompleteArguments(t *testing.T) {
	dir := t.TempDir()
	primary := filepath.Join(dir, "config")
	work := filepath.Join(dir, "work.conf")
	firstShared := filepath.Join(dir, "a", "shared.conf")
	secondShared := filepath.Join(dir, "b", "shared.conf")

	writeConfig(t, work, "Host db\n    # tags: prod, web\n    HostName 10.0.0.2\n")
	writeConfig(t, firstShared, "Host cache\n    HostName 10.0.0.3\n")
	writeConfig(t, secondShared, "Host github\n    # tusshi: service\n    HostName github.com\n")
	writeConfig(t, primary, "Include "+work+"\nInclude "+firstShared+"\nInclude "+secondShared+`

Host web
    # tags: aws, prod
    HostName 10.0.0.1

Host *.internal
    User deploy
`)

	mgr := config.NewManager(primary)
	require.NoError(t, mgr.Load())
	web := findHost(t, mgr, "web")
	db := findHost(t, mgr, "db")

	tests := []struct {
		name     string
		raw      string
		tab      string
		selected *config.Host
		want     []string
	}{
		{"mv skips the host's own file", "mv ", "All", web, []string{"mv work.conf", "mv shared.conf", "mv " + secondShared}},
		{"mv offers the primary file", "mv c", "All", db, []string{"mv config"}},
		{"mv works under its short key", "m w", "All", web, []string{"m work.conf"}},
		{"mv without a selected host", "mv ", "All", nil, nil},
		{"mv takes one argument", "mv work.conf ", "All", web, nil},

		{"rmconf skips the primary file", "rmconf ", "All", nil, []string{"rmconf work.conf", "rmconf shared.conf", "rmconf " + secondShared}},
		{"rmconf works under its long key", "delete-config w", work, nil, []string{"delete-config work.conf"}},
		{"rmconf takes one argument", "rmconf work.conf ", "All", nil, nil},

		{"mvconf completes the old name", "mvconf w", "All", nil, []string{"mvconf work.conf"}},
		{"mvconf skips the primary file", "mvconf c", "All", nil, nil},
		{"mvconf never completes the new name", "mvconf work.conf ", "All", nil, nil},
		{"mvconf on a file tab expects a new name", "mvconf ", work, nil, nil},

		{"service subcommands", "svc ", "All", nil, []string{"svc add", "svc edit", "svc rm"}},
		{"service edit offers service aliases", "service edit ", "All", nil, []string{"service edit github"}},
		{"service rm short form", "svc d ", "All", nil, []string{"svc d github"}},
		{"service add takes no alias", "svc add ", "All", nil, nil},
		{"service takes one alias", "svc rm github ", "All", nil, nil},

		{"tag offers missing tags then aliases, without the tag that equals an alias", "tag ", "All", web,
			[]string{"tag web", "tag db", "tag cache", "tag github"}},
		{"tag offers tags of other hosts first", "tag ", "All", db,
			[]string{"tag aws", "tag web", "tag db", "tag cache", "tag github"}},
		{"tag uses the named host as target", "tag cache ", "All", web, []string{"tag cache aws", "tag cache prod", "tag cache web"}},
		{"tag skips tags already typed", "tag cache prod,aws ", "All", web, []string{"tag cache prod,aws web"}},
		{"tag without a target offers only aliases", "tag ", "All", nil,
			[]string{"tag web", "tag db", "tag cache", "tag github"}},
		{"tag without a target after a tag", "tag aws ", "All", nil, nil},

		{"untag offers own tags then aliases", "untag ", "All", web,
			[]string{"untag aws", "untag prod", "untag web", "untag db", "untag cache", "untag github"}},
		{"untag skips the tag that equals an alias", "untag w", "All", db, []string{"untag web"}},
		{"untag uses the named host as target", "untag db ", "All", web, []string{"untag db prod", "untag db web"}},
		{"untag skips tags already typed", "untag db prod ", "All", web, []string{"untag db prod web"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := completionState{activeTab: tt.tab, selectedHost: tt.selected, mgr: mgr}
			assert.Equal(t, tt.want, commands.Complete(tt.raw, state))
		})
	}
}

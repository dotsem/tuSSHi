package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const richHost = `# header
Host web
    # tags: prod
    # keep me
    HostName 10.0.0.1 # primary
    User deploy
    IdentityAgent ~/.agent.sock
    LocalForward 8080 localhost:80
    LocalForward 9090 localhost:90
    ProxyJump bastion
    ForwardAgent yes

# next host
Host db
    HostName 10.0.0.2
`

func loadManager(t *testing.T, content string) *Manager {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	mgr := NewManager(path)
	require.NoError(t, mgr.Load())
	return mgr
}

func loadedHost(t *testing.T, mgr *Manager, alias string) *Host {
	t.Helper()
	for _, h := range mgr.GetHosts() {
		if h.Alias == alias {
			return h
		}
	}
	require.Failf(t, "host not found", "alias %q", alias)
	return nil
}

// TestUpdateHostMerge verifies that an edit changes only the lines of the edited fields.
func TestUpdateHostMerge(t *testing.T) {
	tests := []struct {
		name    string
		content string
		alias   string
		edit    func(h *Host)
		want    string
	}{
		{
			name:    "no edit leaves the file untouched",
			content: richHost,
			alias:   "web",
			edit:    func(*Host) {},
			want:    richHost,
		},
		{
			name:    "changed field keeps its position, comment and all other lines",
			content: "Host web\n  LocalForward 1 a:1\n  hostname = old # why\n  LocalForward 2 b:2\n  IdentityAgent x\n",
			alias:   "web",
			edit:    func(h *Host) { h.Name = "new" },
			want:    "Host web\n  LocalForward 1 a:1\n  hostname = new # why\n  LocalForward 2 b:2\n  IdentityAgent x\n",
		},
		{
			name:    "new field is added after the options, before trailing comments",
			content: "Host web\n  HostName a\n  IdentityAgent x\n\n# next host\nHost db\n  HostName b\n",
			alias:   "web",
			edit:    func(h *Host) { h.User = "root" },
			want:    "Host web\n  HostName a\n  IdentityAgent x\n  User root\n\n# next host\nHost db\n  HostName b\n",
		},
		{
			name:    "new field in an empty block",
			content: "Host web\n\nHost db\n",
			alias:   "web",
			edit:    func(h *Host) { h.User = "root" },
			want:    "Host web\n    User root\n\nHost db\n",
		},
		{
			name:    "cleared fields are removed whatever their case",
			content: "Host web\n    hostname a\n    USER b\n    port 22\n    identityfile k\n    proxyjump j\n    forwardagent yes\n    Compression yes\n",
			alias:   "web",
			edit: func(h *Host) {
				h.Name, h.User, h.Port, h.IdentityFile = "", "", "", ""
				h.Properties = map[string]string{keyProxyJump: "", keyForwardAgent: ""}
			},
			want: "Host web\n    Compression yes\n",
		},
		{
			name:    "properties that are not provided are kept",
			content: "Host web\n    HostName a\n    ProxyJump j\n    ForwardAgent yes\n",
			alias:   "web",
			edit: func(h *Host) {
				h.Name = "b"
				h.Properties = nil
			},
			want: "Host web\n    HostName b\n    ProxyJump j\n    ForwardAgent yes\n",
		},
		{
			name:    "editing the identity file changes only the first one",
			content: "Host web\n    IdentityFile one\n    IdentityFile two\n",
			alias:   "web",
			edit:    func(h *Host) { h.IdentityFile = "three" },
			want:    "Host web\n    IdentityFile three\n    IdentityFile two\n",
		},
		{
			name:    "clearing the identity file removes only the first one",
			content: "Host web\n    IdentityFile one\n    IdentityFile two\n",
			alias:   "web",
			edit:    func(h *Host) { h.IdentityFile = "" },
			want:    "Host web\n    IdentityFile two\n",
		},
		{
			name:    "clearing a duplicated single-value field removes every line",
			content: "Host web\n    User one\n    User two\n    Port 22\n",
			alias:   "web",
			edit:    func(h *Host) { h.User = "" },
			want:    "Host web\n    Port 22\n",
		},
		{
			name:    "values with spaces stay quoted",
			content: "Host web\n    IdentityFile \"~/my key\"\n",
			alias:   "web",
			edit:    func(h *Host) { h.IdentityFile = "~/other key" },
			want:    "Host web\n    IdentityFile \"~/other key\"\n",
		},
		{
			name:    "renaming one alias keeps the others",
			content: "Host a b # both\n    User x\n",
			alias:   "a",
			edit:    func(h *Host) { h.Alias = "c" },
			want:    "Host c b # both\n    User x\n",
		},
		{
			name:    "inherited values are not written into the block",
			content: "Host web\n    HostName a\n\nHost *\n    User shared\n    Port 2222\n    IdentityFile k\n",
			alias:   "web",
			edit:    func(h *Host) { h.Name = "b" },
			want:    "Host web\n    HostName b\n\nHost *\n    User shared\n    Port 2222\n    IdentityFile k\n",
		},
		{
			name:    "editing the wildcard block does not touch global options",
			content: "Compression yes\nHost *\n    User a\n",
			alias:   "*",
			edit:    func(h *Host) { h.User = "b" },
			want:    "Compression yes\nHost *\n    User b\n",
		},
		{
			name:    "comment containing a hashtag survives when tags are unchanged",
			content: "Host web\n    # see ticket #42\n    User a\n",
			alias:   "web",
			edit:    func(h *Host) { h.User = "b" },
			want:    "Host web\n    # see ticket #42\n    User b\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := loadManager(t, tt.content)
			h := loadedHost(t, mgr, tt.alias)
			tt.edit(h)

			require.NoError(t, mgr.UpdateHost(tt.alias, h))

			got, err := os.ReadFile(mgr.PrimaryPath)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}

// TestGetHostsManagedKeys verifies that managed options are read the way OpenSSH reads them.
func TestGetHostsManagedKeys(t *testing.T) {
	mgr := loadManager(t, "Host web\n    proxyjump j\n    FORWARDAGENT yes\n    User first\n    User second\n")
	h := loadedHost(t, mgr, "web")

	assert.Equal(t, "j", h.Properties[keyProxyJump])
	assert.Equal(t, "yes", h.Properties[keyForwardAgent])
	assert.Equal(t, "first", h.User)
}

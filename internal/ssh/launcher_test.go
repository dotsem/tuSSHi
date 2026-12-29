package ssh

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const stubSSH = "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$SSH_ARGS_FILE\"\n"

func TestNewSSHCommand(t *testing.T) {
	tests := []struct {
		name  string
		alias string
	}{
		{name: "plain alias", alias: "prod-web"},
		{name: "command separator", alias: "prod;touch injected"},
		{name: "command substitution", alias: "$(touch injected)"},
		{name: "single quote", alias: "prod';touch injected;'"},
		{name: "option lookalike", alias: "-oProxyCommand=touch injected"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			argsFile := filepath.Join(dir, "args")
			// #nosec G306 - the stub has to be executable
			require.NoError(t, os.WriteFile(filepath.Join(dir, "ssh"), []byte(stubSSH), 0o700))
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("SSH_ARGS_FILE", argsFile)

			cmd := NewSSHCommand(tt.alias)
			cmd.Dir = dir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, string(output))

			// #nosec G304 - the path is inside the test's temp dir
			args, err := os.ReadFile(argsFile)
			require.NoError(t, err)
			assert.Equal(t, "--\n"+tt.alias+"\n", string(args))
			assert.Contains(t, string(output), tt.alias)
			assert.NoFileExists(t, filepath.Join(dir, "injected"))
		})
	}
}

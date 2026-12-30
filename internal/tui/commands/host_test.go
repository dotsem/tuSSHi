package commands_test

import (
	"testing"

	"github.com/dotsem/tuSSHi/internal/config"
	"github.com/dotsem/tuSSHi/internal/tui/commands"

	"github.com/stretchr/testify/assert"
)

func TestMoveCommand(t *testing.T) {
	t.Run("usage names a registered command", func(t *testing.T) {
		ctx := &mockContext{selectedHost: &config.Host{Alias: "web"}}

		assert.NoError(t, commands.Dispatch(":mv", ctx))
		assert.Contains(t, ctx.errorText, "Usage: :mv ")
	})
}

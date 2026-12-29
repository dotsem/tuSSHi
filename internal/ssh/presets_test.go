package ssh_test

import (
	"testing"

	"github.com/dotsem/tuSSHi/internal/ssh"

	"github.com/stretchr/testify/assert"
)

func TestFindPreset(t *testing.T) {
	t.Run("returns built-in github preset", func(t *testing.T) {
		preset, ok := ssh.FindPreset("github.com")
		assert.True(t, ok)
		assert.Equal(t, "GitHub", preset.Name)
		assert.Equal(t, "github", preset.KeyName)
		assert.Equal(t, "github.com", preset.HostName)
		assert.Equal(t, "git", preset.User)
	})

	t.Run("returns built-in gitlab preset", func(t *testing.T) {
		preset, ok := ssh.FindPreset("gitlab.com")
		assert.True(t, ok)
		assert.Equal(t, "GitLab", preset.Name)
		assert.Equal(t, "gitlab", preset.KeyName)
		assert.Equal(t, "gitlab.com", preset.HostName)
		assert.Equal(t, "git", preset.User)
	})

	t.Run("returns built-in custom preset", func(t *testing.T) {
		preset, ok := ssh.FindPreset(ssh.PresetCustom)
		assert.True(t, ok)
		assert.Equal(t, "Custom", preset.Name)
		assert.Equal(t, "service", preset.KeyName)
		assert.Equal(t, ssh.PresetCustom, preset.HostName)
		assert.Equal(t, "git", preset.User)
	})

	t.Run("returns false for unknown preset", func(t *testing.T) {
		_, ok := ssh.FindPreset("unknown-service")
		assert.False(t, ok)
	})
}

package config

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/dotsem/tuSSHi/internal/utils"

	"github.com/kevinburke/ssh_config"
)

// IsKeyUsedElsewhere reports whether anything besides alias has keyPath as an IdentityFile.
func (m *Manager) IsKeyUsedElsewhere(keyPath, alias string) bool {
	want := normalizeKeyPath(keyPath)
	usesKey := func(n ssh_config.Node) bool {
		return isOption(n, keyIdentityFile) && normalizeKeyPath(n.(*ssh_config.KV).Value) == want
	}

	for _, cfg := range m.Configs {
		for _, block := range cfg.Hosts {
			onlyAlias := len(block.Patterns) == 1 && patternIndex(block, alias) == 0
			if !onlyAlias && slices.ContainsFunc(block.Nodes, usesKey) {
				return true
			}
		}
	}
	return false
}

func normalizeKeyPath(path string) string {
	return filepath.Clean(utils.ExpandTilde(strings.Trim(path, `"`)))
}

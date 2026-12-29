package config

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/kevinburke/ssh_config"
)

// IsKeyUsedElsewhere reports whether anything besides the block of alias may need the key at keyPath.
// Why: only file names are compared, since a path can hold tokens and variables that only ssh expands.
func (m *Manager) IsKeyUsedElsewhere(keyPath, alias string) bool {
	if m.hasUnreadIncludes {
		return true
	}

	usesKey := func(n ssh_config.Node) bool {
		return isOption(n, keyIdentityFile) && keyFileName(n.(*ssh_config.KV).Value) == keyFileName(keyPath)
	}
	own, _ := m.findHostBlock(alias)
	for _, cfg := range m.Configs {
		for _, block := range cfg.Hosts {
			isRemoved := block == own && len(block.Patterns) == 1
			if !isRemoved && slices.ContainsFunc(block.Nodes, usesKey) {
				return true
			}
		}
	}
	return false
}

func keyFileName(path string) string {
	return filepath.Base(strings.Trim(path, `"`))
}

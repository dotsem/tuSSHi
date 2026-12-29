package config

import (
	"fmt"
	"slices"

	"github.com/kevinburke/ssh_config"
)

// GlobalAgent returns the IdentityAgent that applies to all hosts, or an empty string if none is set.
func (m *Manager) GlobalAgent() string {
	block, _ := m.findGlobalAgentBlock()
	if block == nil {
		return ""
	}
	return block.Nodes[optionIndex(block.Nodes, keyIdentityAgent)].(*ssh_config.KV).Value
}

// SetGlobalAgent makes socket the only IdentityAgent that applies to all hosts.
// It updates the existing value, or adds one to the Host * block of the primary config.
func (m *Manager) SetGlobalAgent(socket string) error {
	block, filePath := m.findGlobalAgentBlock()
	if block == nil {
		var err error
		if block, err = m.primaryWildcardBlock(); err != nil {
			return err
		}
		filePath = m.PrimaryPath
	}

	nodes, err := setOption(block.Nodes, keyIdentityAgent, socket)
	if err != nil {
		return err
	}
	block.Nodes = nodes
	if err := m.SaveFile(filePath); err != nil {
		return err
	}
	return m.removeGlobalAgents(nodes[optionIndex(nodes, keyIdentityAgent)])
}

// ClearGlobalAgent removes every IdentityAgent that applies to all hosts.
func (m *Manager) ClearGlobalAgent() error {
	return m.removeGlobalAgents(nil)
}

// findGlobalAgentBlock returns the first global block that sets IdentityAgent, and the file it lives in.
// TODO: files are searched in load order and an Include inside a Host block counts as global,
// follow the Include positions if users mix those with a global agent.
func (m *Manager) findGlobalAgentBlock() (*ssh_config.Host, string) {
	for _, filePath := range m.FileOrder {
		cfg, exists := m.Configs[filePath]
		if !exists {
			continue
		}
		for _, block := range cfg.Hosts {
			if isGlobalBlock(block) && optionIndex(block.Nodes, keyIdentityAgent) != -1 {
				return block, filePath
			}
		}
	}
	return nil, ""
}

// primaryWildcardBlock returns the Host * block of the primary config, appending one if it is missing.
func (m *Manager) primaryWildcardBlock() (*ssh_config.Host, error) {
	cfg, exists := m.Configs[m.PrimaryPath]
	if !exists {
		return nil, fmt.Errorf("config for file %q not tracked", m.PrimaryPath)
	}
	for _, block := range cfg.Hosts {
		if isGlobalBlock(block) && !isImplicitHost(block) {
			return block, nil
		}
	}

	pattern, err := ssh_config.NewPattern("*")
	if err != nil {
		return nil, err
	}
	block := &ssh_config.Host{Patterns: []*ssh_config.Pattern{pattern}}
	// Why: OpenSSH uses the first value it finds, so the block goes last to let per-host values win.
	cfg.Hosts = append(cfg.Hosts, block)
	return block, nil
}

// removeGlobalAgents deletes every global IdentityAgent except keep, along with blocks that become empty.
func (m *Manager) removeGlobalAgents(keep ssh_config.Node) error {
	for _, filePath := range m.FileOrder {
		cfg, exists := m.Configs[filePath]
		if !exists {
			continue
		}

		changed := false
		cfg.Hosts = slices.DeleteFunc(cfg.Hosts, func(block *ssh_config.Host) bool {
			if !isGlobalBlock(block) {
				return false
			}
			before := len(block.Nodes)
			block.Nodes = slices.DeleteFunc(block.Nodes, func(n ssh_config.Node) bool {
				return n != keep && isOption(n, keyIdentityAgent)
			})
			if len(block.Nodes) == before {
				return false
			}
			changed = true
			return !isImplicitHost(block) && isEmptyBlock(block)
		})

		if changed {
			if err := m.SaveFile(filePath); err != nil {
				return err
			}
		}
	}
	return nil
}

// isGlobalBlock reports whether block applies to every host, including the options above the first Host line.
func isGlobalBlock(block *ssh_config.Host) bool {
	return len(block.Patterns) == 1 && block.Patterns[0].String() == "*"
}

// isEmptyBlock reports whether block holds no options and no comments.
func isEmptyBlock(block *ssh_config.Host) bool {
	return block.EOLComment == "" && !slices.ContainsFunc(block.Nodes, func(n ssh_config.Node) bool {
		return n.String() != ""
	})
}

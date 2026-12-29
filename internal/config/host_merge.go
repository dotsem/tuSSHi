package config

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/kevinburke/ssh_config"
)

const defaultIndent = 4

// isImplicitHost reports whether the parser injected astHost to hold the options above the first Host line.
func isImplicitHost(astHost *ssh_config.Host) bool {
	return reflect.ValueOf(astHost).Elem().FieldByName("implicit").Bool()
}

// findHostBlock returns the first explicit block with a pattern equal to alias, and the file it lives in.
func (m *Manager) findHostBlock(alias string) (*ssh_config.Host, string) {
	for _, filePath := range m.FileOrder {
		cfg, exists := m.Configs[filePath]
		if !exists {
			continue
		}
		for _, astHost := range cfg.Hosts {
			if !isImplicitHost(astHost) && patternIndex(astHost, alias) != -1 {
				return astHost, filePath
			}
		}
	}
	return nil, ""
}

func patternIndex(astHost *ssh_config.Host, alias string) int {
	return slices.IndexFunc(astHost.Patterns, func(p *ssh_config.Pattern) bool {
		return p.String() == alias
	})
}

// managedOptions returns the options h provides. An empty value means cleared, a missing key means not provided.
func managedOptions(h *Host) map[string]string {
	options := map[string]string{
		keyHostName:     h.Name,
		keyUser:         h.User,
		keyPort:         h.Port,
		keyIdentityFile: h.IdentityFile,
	}
	for _, key := range []string{keyProxyJump, keyForwardAgent} {
		if value, provided := h.Properties[key]; provided {
			options[key] = value
		}
	}
	return options
}

// mergeManagedOptions returns a copy of nodes with the managed options of h applied.
func (m *Manager) mergeManagedOptions(nodes []ssh_config.Node, h *Host) ([]ssh_config.Node, error) {
	merged := slices.Clone(nodes)
	options := managedOptions(h)
	global := m.buildGlobalConfig()

	for _, key := range managedKeys {
		value, provided := options[key]
		if !provided {
			continue
		}
		// Why: GetHosts fills empty fields with inherited values, which must not be pinned in the block.
		if inherited, err := global.Get(h.Alias, key); err == nil && inherited == value && optionIndex(merged, key) == -1 {
			continue
		}
		var err error
		if merged, err = setOption(merged, key, value); err != nil {
			return nil, err
		}
	}
	return merged, nil
}

// setOption updates, inserts or (for an empty value) removes an option, keeping all other nodes in order.
func setOption(nodes []ssh_config.Node, key, value string) ([]ssh_config.Node, error) {
	idx := optionIndex(nodes, key)
	if value == "" {
		return removeOption(nodes, key, idx), nil
	}
	if idx == -1 {
		return insertOption(nodes, key, value)
	}

	current := nodes[idx].(*ssh_config.KV)
	if current.Value == value {
		return nodes, nil
	}
	node, err := replaceOptionValue(current, value)
	if err != nil {
		return nil, err
	}
	nodes[idx] = node
	return nodes, nil
}

func removeOption(nodes []ssh_config.Node, key string, idx int) []ssh_config.Node {
	if idx == -1 {
		return nodes
	}
	// Why: identity files accumulate and only the first is shown to the user, so the others must survive.
	if key == keyIdentityFile {
		return slices.Delete(nodes, idx, idx+1)
	}
	return slices.DeleteFunc(nodes, func(n ssh_config.Node) bool { return isOption(n, key) })
}

// insertOption adds an option after the last one, so comments that introduce the next block stay at the end.
func insertOption(nodes []ssh_config.Node, key, value string) ([]ssh_config.Node, error) {
	position, indent := 0, defaultIndent
	for i, node := range nodes {
		if kv, ok := node.(*ssh_config.KV); ok {
			position, indent = i+1, kv.Pos().Col-1
		}
	}
	node, err := newOptionNode(strings.Repeat(" ", indent)+key+" ", value, "")
	if err != nil {
		return nil, err
	}
	return slices.Insert(nodes, position, node), nil
}

// replaceOptionValue rebuilds the node, because the parser keeps printing the original text after Value changes.
func replaceOptionValue(kv *ssh_config.KV, value string) (ssh_config.Node, error) {
	keyEnd := kv.Pos().Col - 1 + len(kv.Key)
	line := kv.String()
	separator := " "
	if strings.HasPrefix(strings.TrimSpace(line[keyEnd:]), "=") {
		separator = " = "
	}
	return newOptionNode(line[:keyEnd]+separator, value, kv.Comment)
}

func newOptionNode(prefix, value, comment string) (ssh_config.Node, error) {
	if strings.ContainsAny(value, " \t") && !strings.HasPrefix(value, `"`) {
		value = `"` + value + `"`
	}
	line := prefix + value
	if comment != "" {
		line += " #" + comment
	}
	decoded, err := ssh_config.Decode(strings.NewReader(line + "\n"))
	if err != nil {
		return nil, fmt.Errorf("parse option %q: %w", strings.TrimSpace(line), err)
	}
	if len(decoded.Hosts[0].Nodes) != 1 {
		return nil, fmt.Errorf("invalid option %q", strings.TrimSpace(line))
	}
	return decoded.Hosts[0].Nodes[0], nil
}

func optionIndex(nodes []ssh_config.Node, key string) int {
	return slices.IndexFunc(nodes, func(n ssh_config.Node) bool { return isOption(n, key) })
}

func isOption(node ssh_config.Node, key string) bool {
	kv, ok := node.(*ssh_config.KV)
	return ok && strings.EqualFold(kv.Key, key)
}

// detachAlias removes alias from cfg and returns a block that holds it.
// Aliases sharing the Host line keep their options, block itself goes once no positive pattern is left.
func detachAlias(cfg *ssh_config.Config, block *ssh_config.Host, alias string) *ssh_config.Host {
	idx := patternIndex(block, alias)
	remaining := slices.Delete(slices.Clone(block.Patterns), idx, idx+1)

	isPositive := func(p *ssh_config.Pattern) bool { return !strings.HasPrefix(p.String(), "!") }
	if !slices.ContainsFunc(remaining, isPositive) {
		cfg.Hosts = slices.DeleteFunc(cfg.Hosts, func(h *ssh_config.Host) bool { return h == block })
		return block
	}

	detached := *block
	detached.Patterns = []*ssh_config.Pattern{block.Patterns[idx]}
	detached.Nodes = slices.Clone(block.Nodes)
	block.Patterns = remaining
	return &detached
}

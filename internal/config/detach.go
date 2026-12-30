package config

import (
	"slices"
	"strings"

	"github.com/kevinburke/ssh_config"
)

// detachAlias removes alias from cfg and returns a block that holds only its own lines.
// Aliases sharing the Host line keep their options, block itself goes once no positive pattern is left.
func detachAlias(cfg *ssh_config.Config, block *ssh_config.Host, alias string) *ssh_config.Host {
	idx := patternIndex(block, alias)
	remaining := slices.Delete(slices.Clone(block.Patterns), idx, idx+1)
	split := followingCommentsIndex(block.Nodes)

	isPositive := func(p *ssh_config.Pattern) bool { return !strings.HasPrefix(p.String(), "!") }
	if !slices.ContainsFunc(remaining, isPositive) {
		following := slices.Clone(block.Nodes[split:])
		block.Nodes = block.Nodes[:split]
		replaceWithNodes(cfg, block, following)
		return block
	}

	detached := *block
	detached.Patterns = []*ssh_config.Pattern{block.Patterns[idx]}
	detached.Nodes = slices.Clone(block.Nodes[:split])
	block.Patterns = remaining
	return &detached
}

// followingCommentsIndex returns where the comments start that the parser attached to a block,
// but that describe what comes after it. It returns len(nodes) if there are none.
func followingCommentsIndex(nodes []ssh_config.Node) int {
	start := len(nodes)
	for i, node := range slices.Backward(nodes) {
		line := node.String()
		if line == "" {
			continue
		}
		if _, isComment := node.(*ssh_config.Empty); !isComment || strings.HasPrefix(line, " ") || isHostMetadata(node) {
			break
		}
		start = i
	}
	return start
}

// isHostMetadata reports whether node is a comment that tuSSHi reads as part of its host.
func isHostMetadata(node ssh_config.Node) bool {
	nodes := []ssh_config.Node{node}
	return ExtractServiceMarker(nodes) || len(ExtractTagsFromNodes(nodes)) > 0
}

// replaceWithNodes removes block from cfg and leaves nodes in its place.
func replaceWithNodes(cfg *ssh_config.Config, block *ssh_config.Host, nodes []ssh_config.Node) {
	idx := slices.Index(cfg.Hosts, block)
	cfg.Hosts = slices.Delete(cfg.Hosts, idx, idx+1)
	if len(nodes) == 0 {
		return
	}
	// Why: every config starts with an implicit block, so there is always one in front.
	previous := cfg.Hosts[idx-1]
	previous.Nodes = append(previous.Nodes, nodes...)
}

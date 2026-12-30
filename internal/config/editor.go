// Package config provides abstractions for parsing, resolving, updating,
// and serializing OpenSSH configuration files.
package config

import (
	"fmt"
	"github.com/dotsem/tuSSHi/internal/utils"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kevinburke/ssh_config"
)

// AddHost appends a new Host connection block to a specific target configuration file
// and serializes the modified AST back to disk.
func (m *Manager) AddHost(targetFile string, h *Host) error {
	absTarget := utils.ExpandTilde(targetFile)
	if abs, err := filepath.Abs(absTarget); err == nil {
		absTarget = abs
	}

	cfg, err := m.configFor(absTarget)
	if err != nil {
		return err
	}

	hostBlockStr := buildHostString(h)
	decoded, err := ssh_config.Decode(strings.NewReader(hostBlockStr))
	if err != nil {
		return err
	}

	var newASTHost *ssh_config.Host
	for _, astHost := range decoded.Hosts {
		if !isImplicitHost(astHost) && len(astHost.Patterns) > 0 {
			newASTHost = astHost
			break
		}
	}

	if newASTHost != nil {
		if err := UpdateASTHostTags(newASTHost, h.Tags); err != nil {
			return err
		}
		cfg.Hosts = append(cfg.Hosts, newASTHost)
	}
	return m.SaveFile(absTarget)
}

// AddServiceHost writes a service host block (e.g. GitHub, GitLab) directly to the
// primary SSH config file with a # tusshi: service marker, keeping it invisible in
// the tuSSHi connection list while remaining fully functional for git and SSH auth.
func (m *Manager) AddServiceHost(h *Host) error {
	hostBlockStr := buildHostString(h)
	decoded, err := ssh_config.Decode(strings.NewReader(hostBlockStr))
	if err != nil {
		return err
	}

	var newASTHost *ssh_config.Host
	for _, astHost := range decoded.Hosts {
		if !isImplicitHost(astHost) && len(astHost.Patterns) > 0 {
			newASTHost = astHost
			break
		}
	}

	if newASTHost == nil {
		return fmt.Errorf("could not parse host block for alias %q", h.Alias)
	}

	if err := WriteServiceMarker(newASTHost); err != nil {
		return err
	}

	primaryCfg, err := m.configFor(m.PrimaryPath)
	if err != nil {
		return err
	}

	primaryCfg.Hosts = append(primaryCfg.Hosts, newASTHost)
	return m.SaveFile(m.PrimaryPath)
}

// UpdateHost edits an existing Host block matched by its original alias.
// Only the managed options and tags of h are applied: an empty value removes the option, while
// ProxyJump and ForwardAgent are left alone when missing from h.Properties. All other nodes and
// the other aliases on the Host line are preserved.
func (m *Manager) UpdateHost(originalAlias string, h *Host) error {
	astHost, filePath := m.findHostBlock(originalAlias)
	if astHost == nil {
		return fmt.Errorf("host alias %q not found", originalAlias)
	}

	pattern, err := ssh_config.NewPattern(h.Alias)
	if err != nil {
		return err
	}
	nodes, err := m.mergeManagedOptions(astHost.Nodes, h)
	if err != nil {
		return err
	}

	astHost.Patterns[patternIndex(astHost, originalAlias)] = pattern
	astHost.Nodes = nodes
	// Why: rewriting unchanged tags would replace comments that merely contain a hashtag.
	if !slices.Equal(ExtractTagsFromNodes(nodes), h.Tags) {
		if err := UpdateASTHostTags(astHost, h.Tags); err != nil {
			return err
		}
	}
	return m.SaveFile(filePath)
}

// DeleteHost removes alias from its file, other aliases on the same Host line are kept.
func (m *Manager) DeleteHost(alias string) error {
	astHost, filePath := m.findHostBlock(alias)
	if astHost == nil {
		return fmt.Errorf("host alias %q not found", alias)
	}
	detachAlias(m.Configs[filePath], astHost, alias)
	return m.SaveFile(filePath)
}

// MoveHost transfers alias and its options from one configuration file to another.
func (m *Manager) MoveHost(alias string, targetFile string) error {
	absTarget := utils.ExpandTilde(targetFile)
	if abs, err := filepath.Abs(absTarget); err == nil {
		absTarget = abs
	}

	astHost, sourceFile := m.findHostBlock(alias)
	if astHost == nil {
		return fmt.Errorf("host alias %q not found for move", alias)
	}
	if sourceFile == absTarget {
		return nil
	}

	// Why: checked before anything is written, otherwise the host could end up in both files.
	if err := m.requireUnchanged(sourceFile); err != nil {
		return err
	}
	targetCfg, err := m.configFor(absTarget)
	if err != nil {
		return err
	}

	targetCfg.Hosts = append(targetCfg.Hosts, detachAlias(m.Configs[sourceFile], astHost, alias))

	// Why: the target is saved first so a failed write never leaves the host in neither file.
	if err := m.SaveFile(absTarget); err != nil {
		return err
	}
	return m.SaveFile(sourceFile)
}

// SaveFile serializes the specified config AST and writes it back to disk losslessly.
// It fails when another program changed the file since it was loaded.
func (m *Manager) SaveFile(filePath string) error {
	cfg, exists := m.Configs[filePath]
	if !exists {
		return fmt.Errorf("config for file %q not tracked", filePath)
	}

	if err := m.requireUnchanged(filePath); err != nil {
		return err
	}

	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	content := []byte(cfg.String())
	if err := os.WriteFile(filePath, content, 0600); err != nil {
		return err
	}
	m.contents[filePath] = content
	return nil
}

// registerInclude appends an Include statement to the primary file if not already present.
func (m *Manager) registerInclude(includePath string) error {
	primaryCfg, err := m.configFor(m.PrimaryPath)
	if err != nil {
		return err
	}

	relPath := includePath
	if primaryDir := filepath.Dir(m.PrimaryPath); strings.HasPrefix(includePath, primaryDir) {
		if rel, err := filepath.Rel(primaryDir, includePath); err == nil {
			relPath = rel
		}
	}

	decoded, err := ssh_config.Decode(strings.NewReader("Include " + relPath + "\n"))
	if err != nil || len(decoded.Hosts) == 0 {
		return fmt.Errorf("failed to generate include AST node: %w", err)
	}

	primaryCfg.Hosts = append([]*ssh_config.Host{decoded.Hosts[0]}, primaryCfg.Hosts...)
	return m.SaveFile(m.PrimaryPath)
}

// buildHostString generates the raw formatted host block text for decoding.
func buildHostString(h *Host) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Host %s\n", h.Alias)
	if h.Name != "" {
		fmt.Fprintf(&sb, "    %s %s\n", keyHostName, h.Name)
	}
	if h.User != "" {
		fmt.Fprintf(&sb, "    %s %s\n", keyUser, h.User)
	}
	if h.Port != "" {
		fmt.Fprintf(&sb, "    %s %s\n", keyPort, h.Port)
	}
	if h.IdentityFile != "" {
		fmt.Fprintf(&sb, "    %s %s\n", keyIdentityFile, h.IdentityFile)
	}

	for k, v := range h.Properties {
		if k != keyHostName && k != keyUser && k != keyPort && k != keyIdentityFile && v != "" {
			fmt.Fprintf(&sb, "    %s %s\n", k, v)
		}
	}
	return sb.String()
}

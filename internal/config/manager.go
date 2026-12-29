package config

import (
	"fmt"
	"github.com/dotsem/tuSSHi/internal/utils"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kevinburke/ssh_config"
)

// Manager coordinates the loading, parsing, editing, and writing of one or more
// OpenSSH configuration files. It supports Include glob directives natively.
type Manager struct {
	// PrimaryPath is the absolute path to the main SSH config file (usually ~/.ssh/config).
	PrimaryPath string

	// Configs holds the parsed AST of each individual config file, keyed by its absolute path.
	Configs map[string]*ssh_config.Config

	// FileOrder tracks the order in which files are discovered to preserve hierarchy during display.
	FileOrder []string

	// contents holds each file as it was last read or written, to notice edits made by other programs.
	contents map[string][]byte

	// hasUnreadIncludes is true when an included file could not be loaded, so its hosts are unknown.
	hasUnreadIncludes bool
}

// NewManager creates and initializes a Manager with the specified primary config file.
// It performs basic path expansion on the provided primary path.
func NewManager(primaryPath string) *Manager {
	absPath := utils.ExpandTilde(primaryPath)
	if abs, err := filepath.Abs(absPath); err == nil {
		absPath = abs
	}
	return &Manager{
		PrimaryPath: absPath,
		Configs:     make(map[string]*ssh_config.Config),
		FileOrder:   []string{absPath},
		contents:    make(map[string][]byte),
	}
}

// Load reads and parses the primary configuration file and recursively parses all
// included configuration files discovered via the Include directives.
func (m *Manager) Load() error {
	m.Configs = make(map[string]*ssh_config.Config)
	m.FileOrder = []string{m.PrimaryPath}
	m.contents = make(map[string][]byte)
	m.hasUnreadIncludes = false
	return m.loadPath(m.PrimaryPath, 0)
}

// GetHosts converts the parsed ASTs into clean, high-level Host models.
// It automatically resolves wildcard settings for each specific host.
func (m *Manager) GetHosts() []*Host {
	var hosts []*Host
	globalConfig := m.buildGlobalConfig()

	for _, filePath := range m.FileOrder {
		cfg, exists := m.Configs[filePath]
		if !exists {
			continue
		}

		for _, astHost := range cfg.Hosts {
			// why: the parser injects a default implicit host block that we do not want to display
			if isImplicitHost(astHost) {
				continue
			}

			for _, pat := range astHost.Patterns {
				alias := pat.String()
				if alias == "" {
					continue
				}

				isWildcard := strings.ContainsAny(alias, "*?")
				h := &Host{
					Alias:      alias,
					SourceFile: filePath,
					IsWildcard: isWildcard,
					IsService:  ExtractServiceMarker(astHost.Nodes),
					Properties: make(map[string]string),
				}

				for _, node := range astHost.Nodes {
					if kv, ok := node.(*ssh_config.KV); ok {
						key := canonicalKey(kv.Key)
						// why: OpenSSH uses the first value when an option is repeated
						if _, exists := h.Properties[key]; !exists {
							h.Properties[key] = kv.Value
						}
					}
				}

				h.Tags = ExtractTagsFromNodes(astHost.Nodes)
				h.Name = h.Properties["HostName"]
				h.User = h.Properties["User"]
				h.Port = h.Properties["Port"]
				h.IdentityFile = h.Properties["IdentityFile"]

				h.ResolvedProperties = make(map[string]string)
				maps.Copy(h.ResolvedProperties, h.Properties)

				if !isWildcard && globalConfig != nil {
					for _, key := range managedKeys {
						if _, explicit := h.Properties[key]; !explicit {
							if resolvedVal, err := globalConfig.Get(alias, key); err == nil && resolvedVal != "" {
								h.ResolvedProperties[key] = resolvedVal
							}
						}
					}
				}

				if h.Name == "" && h.ResolvedProperties[keyHostName] != "" {
					h.Name = h.ResolvedProperties[keyHostName]
				}
				if h.User == "" && h.ResolvedProperties[keyUser] != "" {
					h.User = h.ResolvedProperties[keyUser]
				}
				if h.Port == "" && h.ResolvedProperties[keyPort] != "" {
					h.Port = h.ResolvedProperties[keyPort]
				}
				if h.IdentityFile == "" && h.ResolvedProperties[keyIdentityFile] != "" {
					h.IdentityFile = h.ResolvedProperties[keyIdentityFile]
				}

				hosts = append(hosts, h)
			}
		}
	}
	return hosts
}

// loadPath handles the recursive parsing and include tracking.
func (m *Manager) loadPath(path string, depth int) error {
	if depth > 5 {
		return fmt.Errorf("exceeded max include recursion depth")
	}

	if _, exists := m.Configs[path]; exists {
		return nil
	}

	// #nosec G304 G703 - path is a config file path loaded from the SSH configuration
	content, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		if os.IsNotExist(err) && path == m.PrimaryPath {
			// why: if primary file doesn't exist, we start with a clean empty config
			m.Configs[path] = &ssh_config.Config{Hosts: []*ssh_config.Host{}}
			return nil
		}
		return err
	}

	cfg, err := ssh_config.DecodeBytes(content)
	if err != nil {
		return err
	}

	m.Configs[path] = cfg
	m.contents[path] = content

	for _, astHost := range cfg.Hosts {
		for _, node := range astHost.Nodes {
			if incl, ok := node.(*ssh_config.Include); ok {
				inclStr := strings.TrimSpace(incl.String())
				if idx := strings.Index(inclStr, "#"); idx != -1 {
					inclStr = strings.TrimSpace(inclStr[:idx])
				}
				inclStr = strings.TrimPrefix(inclStr, "Include")
				inclStr = strings.TrimSpace(inclStr)
				inclStr = strings.TrimPrefix(inclStr, "=")
				inclStr = strings.TrimSpace(inclStr)

				for _, pattern := range strings.Fields(inclStr) {
					m.resolveAndLoadIncludes(pattern, depth+1)
				}
			}
		}
	}
	return nil
}

// resolveAndLoadIncludes matches globs and recursively loads matched files.
func (m *Manager) resolveAndLoadIncludes(pattern string, depth int) {
	expanded := utils.ExpandTilde(pattern)
	if !filepath.IsAbs(expanded) {
		expanded = filepath.Join(filepath.Dir(m.PrimaryPath), expanded)
	}

	matches, err := filepath.Glob(expanded)
	if err != nil {
		return
	}

	for _, match := range matches {
		absMatch, err := filepath.Abs(match)
		if err != nil {
			continue
		}

		if err := m.loadPath(absMatch, depth); err != nil {
			m.hasUnreadIncludes = true
			continue
		}
		if !slices.Contains(m.FileOrder, absMatch) {
			m.FileOrder = append(m.FileOrder, absMatch)
		}
	}
}

// buildGlobalConfig merges all parsed configs into a single config object for queries.
func (m *Manager) buildGlobalConfig() *ssh_config.Config {
	var mergedHosts []*ssh_config.Host
	for _, path := range m.FileOrder {
		if cfg, exists := m.Configs[path]; exists {
			mergedHosts = append(mergedHosts, cfg.Hosts...)
		}
	}
	return &ssh_config.Config{Hosts: mergedHosts}
}

// FindConfigFile searches FileOrder for a path matching the given name,
// base name, or extensionless nickname.
func (m *Manager) FindConfigFile(name string) (string, bool) {
	for _, file := range m.FileOrder {
		if file == name || filepath.Base(file) == name || strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)) == name {
			return file, true
		}
	}
	return "", false
}

package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/kevinburke/ssh_config"
)

// requireNoFile returns an error when something already exists at path.
func requireNoFile(path string) error {
	_, err := os.Lstat(path)
	if err == nil {
		return fmt.Errorf("file %q already exists and is not a loaded config", path)
	}
	if !os.IsNotExist(err) {
		return err
	}
	return nil
}

// isSameFile reports whether both paths lead to one file, such as names that differ only in case on macOS.
func isSameFile(a, b string) bool {
	infoA, errA := os.Lstat(a)
	infoB, errB := os.Lstat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

// requireUnchanged returns an error when the file at path is not what was last read or written.
func (m *Manager) requireUnchanged(path string) error {
	known, isKnown := m.contents[path]
	if !isKnown {
		return requireNoFile(path)
	}
	// #nosec G304 - path is a config file that was loaded or created before
	current, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	if !bytes.Equal(current, known) {
		return fmt.Errorf("file %q changed on disk, nothing was saved, please try again", path)
	}
	return nil
}

// emptyConfig returns a config like the parser does for an empty file, including the implicit first block.
func emptyConfig() (*ssh_config.Config, error) {
	return ssh_config.DecodeBytes(nil)
}

// configFor returns the tracked config for path, or starts tracking an empty one and includes it in the primary.
func (m *Manager) configFor(path string) (*ssh_config.Config, error) {
	if cfg, exists := m.Configs[path]; exists {
		return cfg, nil
	}
	// Why: an untracked file failed to parse or is not a config, saving an empty one would destroy it.
	if err := requireNoFile(path); err != nil {
		return nil, err
	}

	if path != m.PrimaryPath {
		if err := m.registerInclude(path); err != nil {
			return nil, err
		}
	}

	cfg, err := emptyConfig()
	if err != nil {
		return nil, err
	}
	m.Configs[path] = cfg
	if !slices.Contains(m.FileOrder, path) {
		m.FileOrder = append(m.FileOrder, path)
	}
	return cfg, nil
}

package commands

import (
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/dotsem/tuSSHi/internal/config"
)

// CompletionContext exposes the read-only state that commands may use to suggest arguments.
type CompletionContext interface {
	GetActiveTab() string
	GetSelectedHost() *config.Host
	GetManager() *config.Manager
}

// Completer is implemented by commands whose arguments refer to existing values.
// It receives the finished arguments without the command name and the word being typed,
// and returns candidate words in display order.
type Completer interface {
	Complete(ctx CompletionContext, args []string, partial string) []string
}

// Complete returns the full command lines that raw can be completed to.
func (r *Registry) Complete(raw string, ctx CompletionContext) []string {
	head := strings.TrimRightFunc(raw, isNotSpace)
	partial := raw[len(head):]

	finished := strings.Fields(head)
	if len(finished) == 0 {
		return completeLine(head, partial, r.completableNames())
	}

	completer, ok := r.find(finished[0]).(Completer)
	if !ok {
		return nil
	}
	return completeLine(head, partial, completer.Complete(ctx, finished[1:], partial))
}

// completableNames lists the command keys that are longer than a single character.
func (r *Registry) completableNames() []string {
	var names []string
	for _, cmd := range r.commands {
		for _, key := range cmd.Keys() {
			if len(key) > 1 {
				names = append(names, key)
			}
		}
	}
	return names
}

func completeLine(head, partial string, candidates []string) []string {
	var lines []string
	for _, candidate := range candidates {
		if candidate == partial || !strings.HasPrefix(candidate, partial) || strings.ContainsFunc(candidate, unicode.IsSpace) {
			continue
		}
		if line := head + candidate; !slices.Contains(lines, line) {
			lines = append(lines, line)
		}
	}
	return lines
}

func isNotSpace(r rune) bool {
	return !unicode.IsSpace(r)
}

// configFileNames lists the tracked config files except the excluded path.
// Why: FindConfigFile returns the first match for a name, so a shared name falls back to the full path.
func configFileNames(mgr *config.Manager, excluded string) []string {
	var names []string
	for _, file := range mgr.FileOrder {
		if file == excluded {
			continue
		}
		name := filepath.Base(file)
		if found, ok := mgr.FindConfigFile(name); !ok || found != file {
			name = file
		}
		names = append(names, name)
	}
	return names
}

// hostAliases lists the aliases of all hosts that are not wildcard patterns.
func hostAliases(hosts []*config.Host) []string {
	var aliases []string
	for _, h := range hosts {
		if !h.IsWildcard {
			aliases = append(aliases, h.Alias)
		}
	}
	return aliases
}

// Complete returns completions for raw from the default registry.
func Complete(raw string, ctx CompletionContext) []string {
	return DefaultRegistry.Complete(raw, ctx)
}

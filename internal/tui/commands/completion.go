package commands

import (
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
func (r *Registry) Complete(_ string, _ CompletionContext) []string {
	return nil
}

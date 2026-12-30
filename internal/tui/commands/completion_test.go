package commands_test

import (
	"testing"

	"github.com/dotsem/tuSSHi/internal/config"
	"github.com/dotsem/tuSSHi/internal/tui/commands"

	"github.com/stretchr/testify/assert"
)

type completionState struct {
	activeTab    string
	selectedHost *config.Host
	mgr          *config.Manager
}

func (s completionState) GetActiveTab() string          { return s.activeTab }
func (s completionState) GetSelectedHost() *config.Host { return s.selectedHost }
func (s completionState) GetManager() *config.Manager   { return s.mgr }

type plainCommand struct{ keys []string }

func (c plainCommand) Keys() []string                         { return c.keys }
func (c plainCommand) Description() string                    { return "" }
func (c plainCommand) Execute(_ commands.Context, _ []string) {}

type completingCommand struct {
	plainCommand
	candidates  []string
	seenArgs    *[]string
	seenPartial *string
}

func (c completingCommand) Complete(_ commands.CompletionContext, args []string, partial string) []string {
	*c.seenArgs = args
	*c.seenPartial = partial
	return c.candidates
}

func TestRegistryComplete(t *testing.T) {
	var seenArgs []string
	var seenPartial string

	registry := commands.NewRegistry()
	registry.Register(plainCommand{keys: []string{"p", "ping"}})
	registry.Register(plainCommand{keys: []string{"P", "pingall"}})
	registry.Register(completingCommand{
		plainCommand: plainCommand{keys: []string{"mv"}},
		candidates:   []string{"work.conf", "Work.conf", "two words", "home.conf", "work.conf", "wörk"},
		seenArgs:     &seenArgs,
		seenPartial:  &seenPartial,
	})

	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{"names in registration order", "pi", []string{"ping", "pingall"}},
		{"drops a name that is already complete", "ping", []string{"pingall"}},
		{"names are case-sensitive", "PI", nil},
		{"empty input offers only multi-character names", "", []string{"ping", "pingall", "mv"}},
		{"never offers single-character keys", "P", nil},
		{"arguments are full lines", "mv h", []string{"mv home.conf"}},
		{"arguments are case-sensitive and unique", "mv w", []string{"mv work.conf", "mv wörk"}},
		{"drops candidates with whitespace", "mv t", nil},
		{"keeps typed spacing", " mv  h", []string{" mv  home.conf"}},
		{"command without completer", "ping h", nil},
		{"unknown command", "nope h", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, registry.Complete(tt.raw, completionState{}))
		})
	}

	t.Run("passes finished arguments and the current word", func(t *testing.T) {
		registry.Complete("mv one two thr", completionState{})
		assert.Equal(t, []string{"one", "two"}, seenArgs)
		assert.Equal(t, "thr", seenPartial)
	})
}

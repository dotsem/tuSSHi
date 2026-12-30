package commands

import (
	"slices"

	"github.com/dotsem/tuSSHi/internal/config"
)

const (
	serviceAdd    = "add"
	serviceEdit   = "edit"
	serviceRemove = "rm"
)

type serviceCmd struct{}

func (c *serviceCmd) Keys() []string      { return []string{"service", "services", "svc"} }
func (c *serviceCmd) Description() string { return "Manage SSH services (:svc [add|edit|rm])" }
func (c *serviceCmd) Execute(ctx Context, parts []string) {
	subcmd := ""
	alias := ""
	if len(parts) > 1 {
		subcmd = parts[1]
	}
	if len(parts) > 2 {
		alias = parts[2]
	}

	switch subcmd {
	case serviceAdd, "a":
		ctx.OpenServiceForm(serviceAdd, nil)
	case serviceEdit, "e":
		if alias == "" {
			ctx.SetError("Usage: :service edit <alias>")
			return
		}
		ctx.OpenServiceEdit(alias)
	case serviceRemove, "d":
		if alias == "" {
			ctx.SetError("Usage: :service rm <alias>")
			return
		}
		ctx.DeleteService(alias)
	default:
		ctx.OpenServices()
	}
}

// Complete suggests subcommands, then service aliases for the subcommands that need one.
func (c *serviceCmd) Complete(ctx CompletionContext, args []string, _ string) []string {
	switch len(args) {
	case 0:
		return []string{serviceAdd, serviceEdit, serviceRemove}
	case 1:
		if slices.Contains([]string{serviceEdit, "e", serviceRemove, "d"}, args[0]) {
			services := slices.DeleteFunc(ctx.GetManager().GetHosts(), func(h *config.Host) bool {
				return !h.IsService
			})
			return hostAliases(services)
		}
	}
	return nil
}

func init() {
	Register(&serviceCmd{})
}

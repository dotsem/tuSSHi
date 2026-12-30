package commands

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dotsem/tuSSHi/internal/config"
)

type tagCmd struct{}

func (c *tagCmd) Keys() []string      { return []string{"tag"} }
func (c *tagCmd) Description() string { return "Add tags to connection (:tag [alias] <tags...>)" }
func (c *tagCmd) Execute(ctx Context, parts []string) {
	if len(parts) < 2 {
		ctx.SetError("Usage: :tag [alias] <tag1> [tag2...]")
		return
	}

	mgr := ctx.GetManager()
	selectedHost := ctx.GetSelectedHost()
	targetHost, tagArgs := resolveTargetHostAndTags(mgr, selectedHost, parts[1:])
	if targetHost == nil {
		ctx.SetError("No connection selected")
		return
	}

	if len(tagArgs) == 0 {
		ctx.SetError("Usage: :tag [alias] <tag1> [tag2...]")
		return
	}

	newTags := targetHost.Tags
	for _, t := range tagArgs {
		clean := config.ExtractTagsFromComment("# tags: " + t)
		for _, ct := range clean {
			if !slices.Contains(newTags, ct) {
				newTags = append(newTags, ct)
			}
		}
	}

	targetHost.Tags = newTags
	if err := mgr.UpdateHost(targetHost.Alias, targetHost); err != nil {
		ctx.SetError("Tag error: " + err.Error())
	} else {
		ctx.SetAlert(fmt.Sprintf("Tagged %q with %s.", targetHost.Alias, strings.Join(tagArgs, ", ")))
	}
	ctx.Reload()
}

// Complete suggests tags the target host lacks, then aliases to target another host.
func (c *tagCmd) Complete(ctx CompletionContext, args []string, _ string) []string {
	hosts := ctx.GetManager().GetHosts()
	return completeTags(ctx, hosts, args, func(target *config.Host) []string {
		return excluding(allTags(hosts), target.Tags)
	})
}

type untagCmd struct{}

func (c *untagCmd) Keys() []string { return []string{"untag"} }
func (c *untagCmd) Description() string {
	return "Remove tags from connection (:untag [alias] <tags...>)"
}
func (c *untagCmd) Execute(ctx Context, parts []string) {
	if len(parts) < 2 {
		ctx.SetError("Usage: :untag [alias] <tag1> [tag2...]")
		return
	}

	mgr := ctx.GetManager()
	selectedHost := ctx.GetSelectedHost()
	targetHost, tagArgs := resolveTargetHostAndTags(mgr, selectedHost, parts[1:])
	if targetHost == nil {
		ctx.SetError("No connection selected")
		return
	}

	if len(tagArgs) == 0 {
		ctx.SetError("Usage: :untag [alias] <tag1> [tag2...]")
		return
	}

	var tagsToRemove []string
	for _, t := range tagArgs {
		clean := config.ExtractTagsFromComment("# tags: " + t)
		tagsToRemove = append(tagsToRemove, clean...)
	}

	var remaining []string
	for _, t := range targetHost.Tags {
		if !slices.Contains(tagsToRemove, t) {
			remaining = append(remaining, t)
		}
	}

	targetHost.Tags = remaining
	if err := mgr.UpdateHost(targetHost.Alias, targetHost); err != nil {
		ctx.SetError("Untag error: " + err.Error())
	} else {
		ctx.SetAlert(fmt.Sprintf("Removed tags from %q.", targetHost.Alias))
	}
	ctx.Reload()
}

// Complete suggests tags of the target host, then aliases to target another host.
func (c *untagCmd) Complete(ctx CompletionContext, args []string, _ string) []string {
	hosts := ctx.GetManager().GetHosts()
	return completeTags(ctx, hosts, args, func(target *config.Host) []string {
		return target.Tags
	})
}

func resolveTargetHostAndTags(mgr *config.Manager, selectedHost *config.Host, args []string) (*config.Host, []string) {
	if len(args) == 0 {
		return selectedHost, nil
	}

	hosts := mgr.GetHosts()
	firstArg := args[0]
	for _, h := range hosts {
		if h.Alias == firstArg {
			return h, args[1:]
		}
	}

	return selectedHost, args
}

func init() {
	Register(&tagCmd{})
	Register(&untagCmd{})
}

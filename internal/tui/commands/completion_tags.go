package commands

import (
	"slices"
	"strings"

	"github.com/dotsem/tuSSHi/internal/config"
)

// completeTags suggests the tags that tagsFor returns for the target host, minus those already typed.
// The first position also accepts an alias, so aliases follow the tags there.
func completeTags(ctx CompletionContext, hosts []*config.Host, args []string, tagsFor func(*config.Host) []string) []string {
	target, typed := resolveTargetHostAndTags(ctx.GetManager(), ctx.GetSelectedHost(), args)

	var tags []string
	if target != nil {
		tags = excluding(tagsFor(target), config.ExtractTagsFromComment("# tags: "+strings.Join(typed, " ")))
	}
	if len(args) > 0 {
		return tags
	}

	// Why: a first argument that equals an alias is executed as the target host, not as a tag.
	aliases := hostAliases(hosts)
	return append(excluding(tags, aliases), aliases...)
}

func allTags(hosts []*config.Host) []string {
	var tags []string
	for _, h := range hosts {
		tags = append(tags, h.Tags...)
	}
	slices.Sort(tags)
	return slices.Compact(tags)
}

func excluding(values, excluded []string) []string {
	var kept []string
	for _, v := range values {
		if !slices.Contains(excluded, v) {
			kept = append(kept, v)
		}
	}
	return kept
}

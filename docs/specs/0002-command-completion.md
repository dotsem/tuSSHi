---
status: approved
pr: []
depends: []
supersedes: []
superseded_by: []
---

# 0002: Tab completion in the command line

## Why

- Command arguments such as config files, aliases and tags must be typed from memory, so using them means looking them up first.
- `:mv` treats an unknown file name as a new config file, so a typo creates and includes a file nobody wanted.
- Command names are only listed in the help overlay, so discovering one means leaving the prompt.

## Scope

In:

- Ghost-text completion of command names in command mode
- Ghost-text completion of existing values for `mv`, `tag`, `untag`, `mvconf`, `rmconf` and `service`, under every key of those commands
- Cycling through matches with repeated Tab, and backwards with Shift+Tab
- The `:mv` usage message, which names a `:move` command that does not exist
- A line about completion in the README command reference

Out:

- A visible list of all matches
- Completion in search mode, forms and the service overlay
- Fuzzy matching, command history and ranking by use
- Filesystem path completion, including for `addconf`
- Rejecting unknown files in `:mv`, or any other change to how commands parse and execute

## Design

### Use the suggestions built into textinput

`bubbles/textinput` provides ghost text and up/down to choose another match, but only with `ShowSuggestions` on. Recompute suggestions after every key handled in command mode except Tab and Shift+Tab, and clear them when command mode opens. Tab on an empty prompt does nothing, because textinput never matches an empty value.

Two properties of textinput shape the rest:

- It compares the whole input value, so each suggestion is a full line (`mv work.conf`), not a word.
- It matches case-insensitively but keeps the typed characters, so `PI` would complete to the unknown command `PIng`. Suggestions must be filtered case-sensitively before they are handed over.

### Tab cycles through a fixed list of matches

textinput's own Tab only accepts a match: the input then equals that match, so the other matches are gone. Command mode therefore handles Tab itself:

- The first Tab inserts the match shown as ghost text and remembers the full list of matches.
- Each further Tab replaces the inserted text with the next match in that list, Shift+Tab with the previous one. Both wrap around.
- Shift+Tab without an active cycle does nothing.
- No ghost text is shown during a cycle.
- Any other key ends the cycle, keeps the inserted text and then acts as usual. So a space moves on to the next argument, and Enter runs the line.

Rejected: Tab cycling without ghost text, because the user could not see what the first Tab inserts.

### Argument completion is an optional interface

Commands that take existing values also implement:

```go
type Completer interface {
	Complete(ctx CompletionContext, args []string, partial string) []string
}
```

`args` holds the finished arguments without the command name, and `partial` is the word being typed. The result holds candidate words in display order. `CompletionContext` exposes only `GetManager`, `GetSelectedHost` and `GetActiveTab`, so completing can never open a form or quit. The existing `Context` satisfies it. `Command` stays unchanged.

Rejected: declarative argument types per command, because the optional alias of `tag` and the subcommands of `service` would need a small parser for six commands.

### The registry owns matching

The registry turns raw input into full-line suggestions: it completes names until the first word is finished, then delegates to the command's `Completer`. For all commands it:

- keeps the text before the current word exactly as typed
- drops candidates that do not start with the current word, that equal it, or that contain whitespace, since arguments are split on whitespace
- never suggests single-character command keys

Names appear in registration order, candidates in the order the command returns them.

### Candidates per command

- `mv`: config files except the selected host's own; nothing without a selected host
- `rmconf`: config files except the primary one, which cannot be deleted
- `mvconf`: on the `All` tab, the first argument completes to config files except the primary one. On any other tab a single argument is the new name, so nothing is suggested. The new name is never completed.
- `service`: `add`, `edit` and `rm`; after `edit`, `rm` or their short forms, aliases of service hosts
- `tag`: tags used on any host that the target host lacks, then in the first position host aliases
- `untag`: tags of the target host, then in the first position host aliases

For `tag` and `untag` the target is the host named by the first argument, otherwise the selected host, exactly as execution resolves it. Tags already on the line are not suggested again. Wildcard hosts are never suggested.

### A tag that equals an alias is skipped in the first position

Execution reads a first argument that matches any alias as the target host. Accepting a tag with that name would select a host instead of adding the tag, so the tag is not suggested there.

### Config files complete to a name that resolves back

Suggest the base name if `FindConfigFile` returns that same file for it, otherwise the absolute path. `FindConfigFile` returns the first match and also accepts names without extension, so a shared base name could act on the wrong file.

### Ghost text stays within the footer

Ghost text uses the theme's `Muted` color. textinput does not limit it to its own width, so the footer truncates the rendered prompt to the terminal width.

## Risks

- R1: A suggestion completes to something the command reads differently or rejects
- R2: Refreshing suggestions after up/down resets the cycled choice, so Tab always accepts the first match
- R3: Long ghost text wraps on a narrow terminal and breaks the layout
- R4: Suggestions or a cycle from an earlier command survive when the prompt reopens
- R5: Tab after an edit continues the old cycle and overwrites what the user typed

## Plan

1. `fix(commands): correct usage text of mv (internal/tui/commands/host.go)`
2. `feat(commands): add completion of command names (internal/tui/commands/completion.go)`
3. `feat(commands): complete arguments (internal/tui/commands/host.go, tag.go, config.go, service.go)`
4. `feat(tui): complete and cycle with tab in command mode (internal/tui/command_completion.go, keybinds.go, model.go, view_footer.go)`
5. `docs(readme): describe command completion (README.md)`

## Verification

- A1: Tab completes a partial command name — model test sending key messages through `Update`
- A2: Tab completes arguments of all six commands, following the candidate rules — table tests per command
- A3: Up and down change which match the first Tab inserts — model test through `Update`
- A4: Matching is case-sensitive and never offers single-character keys — registry tests
- A5: Tab on an empty prompt, or without matches, leaves the input unchanged — model test through `Update`
- A6: Enter runs only what was typed, never the unaccepted ghost text — model test through `Update`
- A7: `:mv` without an argument shows a usage message with `:mv` — command test
- A8: The README command reference mentions completion — review
- A9: Formatting and linting are clean — `just fmt` and `just lint`
- A10: Repeated Tab steps through all matches and wraps around, Shift+Tab steps back — model test through `Update`
- R1: Tests cover a tag that equals an alias, `mvconf` on a file tab, and two config files sharing a base name
- R2: The A3 test cycles before pressing Tab
- R3: Footer test asserts that the prompt with ghost text fits a narrow width on one line
- R4: Model test reopens command mode after leaving it with active suggestions and an active cycle
- R5: Model test cycles, types a character and presses Tab again

## Assumptions

- The `:mv` usage fix belongs in this change, because it is one line in a command that is edited anyway.
- Accepting a suggestion adds no trailing space; the user types it before the next argument.
- Aliases come after tags because the selected host is the default target, even though only one match is visible at a time.
- Computing suggestions on every key needs no caching, since the configs are already in memory.

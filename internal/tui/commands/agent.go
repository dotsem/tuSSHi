package commands

type agentCmd struct{}

func (c *agentCmd) Keys() []string                  { return []string{"agent"} }
func (c *agentCmd) Description() string             { return "Choose the SSH agent for all hosts" }
func (c *agentCmd) Execute(ctx Context, _ []string) { ctx.OpenAgentPicker() }

func init() {
	Register(&agentCmd{})
}

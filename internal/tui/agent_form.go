package tui

import (
	"fmt"

	"github.com/dotsem/tuSSHi/internal/ssh"
	"github.com/dotsem/tuSSHi/internal/tui/components"
	"github.com/dotsem/tuSSHi/internal/tui/style"
	"github.com/dotsem/tuSSHi/internal/tui/theme"

	"github.com/charmbracelet/huh"
)

const (
	systemAgentName  = "System default (SSH_AUTH_SOCK)"
	noAgentsFoundMsg = "Enable the SSH agent in your password manager, then run :agent again.\n\n" +
		"• Bitwarden: Settings → App settings → Enable SSH agent\n" +
		"• 1Password: Settings → Developer → Use the SSH Agent"
)

// OpenAgentPicker opens the picker that routes all hosts through one SSH agent.
func (c *cmdContext) OpenAgentPicker() {
	current := c.model.Manager.GlobalAgent()
	agents := ssh.DetectAgents()
	if len(agents) == 0 && current == "" {
		c.model.ActiveComponent = &components.Alert{
			Title:   "No SSH Agents Found",
			Message: noAgentsFoundMsg,
			Theme:   theme.Global,
		}
		return
	}

	selected := ""
	c.model.ActiveComponent = &components.Form{
		Form:     buildAgentForm(agents, current, &selected),
		OnSubmit: func() { c.submitAgent(current, selected) },
	}
	c.cmd = c.model.ActiveComponent.Init()
}

// buildAgentForm lists the system default, the given agents and no agent, with the cursor on the active one.
func buildAgentForm(agents []ssh.AgentPreset, current string, selected *string) *huh.Form {
	active, _ := ssh.FindAgent(current)
	label := func(name string, isActive bool) string {
		if isActive {
			return name + " (active)"
		}
		return name
	}

	options := []huh.Option[string]{huh.NewOption(label(systemAgentName, current == ""), "")}
	for _, agent := range append(agents, ssh.NoAgent) {
		isActive := agent == active
		options = append(options, huh.NewOption(label(agent.Name, isActive), agent.Socket))
		if isActive {
			*selected = agent.Socket
		}
	}

	description := "Used by all hosts without their own IdentityAgent"
	if current != "" {
		description = "Current: " + current
	}

	return huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("SSH Agent").
			Description(description).
			Options(options...).
			Value(selected),
	)).
		WithTheme(style.Form()).
		WithWidth(60).
		WithShowHelp(false)
}

// submitAgent applies the choice, asking first when it would discard a value tuSSHi does not know.
func (c *cmdContext) submitAgent(current, socket string) {
	if _, known := ssh.FindAgent(current); known || current == "" {
		c.applyAgent(socket)
		return
	}
	c.Confirm("Replace Custom SSH Agent?",
		fmt.Sprintf("IdentityAgent is currently set to:\n%s", current),
		true,
		func() { c.applyAgent(socket) },
	)
}

// applyAgent saves the socket as the global agent, where an empty socket means the system default.
func (c *cmdContext) applyAgent(socket string) {
	name := systemAgentName
	var err error
	if socket == "" {
		err = c.model.Manager.ClearGlobalAgent()
	} else {
		agent, _ := ssh.FindAgent(socket)
		name = agent.Name
		err = c.model.Manager.SetGlobalAgent(socket)
	}

	c.Reload()
	if err != nil {
		c.SetError("Failed to set SSH agent: " + err.Error())
		return
	}
	c.AddToast(components.ActionEdit, "SSH agent: "+name)
}

package ssh

import (
	"os"

	"github.com/dotsem/tuSSHi/internal/utils"
)

// AgentPreset describes a password manager that serves SSH keys through its own agent socket.
type AgentPreset struct {
	Name   string // display name, e.g. "Bitwarden"
	Socket string // socket path starting with ~, as written to the SSH config
}

// AgentPresets contains the documented agent sockets for each platform and install method.
var AgentPresets = []AgentPreset{
	{Name: "Bitwarden", Socket: "~/.bitwarden-ssh-agent.sock"},
	{Name: "Bitwarden (App Store)", Socket: "~/Library/Containers/com.bitwarden.desktop/Data/.bitwarden-ssh-agent.sock"},
	{Name: "Bitwarden (Snap)", Socket: "~/snap/bitwarden/current/.bitwarden-ssh-agent.sock"},
	{Name: "Bitwarden (Flatpak)", Socket: "~/.var/app/com.bitwarden.desktop/data/.bitwarden-ssh-agent.sock"},
	{Name: "1Password", Socket: "~/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock"},
	{Name: "1Password (~/.1password)", Socket: "~/.1password/agent.sock"},
}

// NoAgent turns agents off through the OpenSSH keyword "none", so only key files on disk are used.
var NoAgent = AgentPreset{Name: "No agent", Socket: "none"}

// DetectAgents returns the known agents whose socket exists on this machine.
func DetectAgents() []AgentPreset {
	var found []AgentPreset
	for _, agent := range AgentPresets {
		info, err := os.Stat(utils.ExpandTilde(agent.Socket))
		if err == nil && info.Mode()&os.ModeSocket != 0 {
			found = append(found, agent)
		}
	}
	return found
}

// FindAgent returns the known agent for an IdentityAgent value, including NoAgent.
func FindAgent(socket string) (AgentPreset, bool) {
	if socket == NoAgent.Socket {
		return NoAgent, true
	}
	for _, agent := range AgentPresets {
		if utils.ExpandTilde(agent.Socket) == utils.ExpandTilde(socket) {
			return agent, true
		}
	}
	return AgentPreset{}, false
}

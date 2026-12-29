package commands

import (
	"github.com/dotsem/tuSSHi/internal/config"
	"github.com/dotsem/tuSSHi/internal/tui/components"
)

// Context defines the behavioral interface for executing TUI commands.
type Context interface {
	Quit()
	OpenHelp()
	OpenForm(action string)
	SetAlert(text string)
	SetError(text string)
	AddToast(action components.ToastAction, message string)
	Reload()
	GetActiveTab() string
	SetActiveTab(tab string)
	OpenServiceForm(action string, targetHost *config.Host)
	OpenServiceEdit(alias string)
	DeleteService(alias string)
	OpenServices()
	OpenAgentPicker()
	GetSelectedHost() *config.Host
	GetManager() *config.Manager
	Confirm(title, message string, destructive bool, onConfirm func())
	PingHost(host *config.Host)
	PingAll()
}

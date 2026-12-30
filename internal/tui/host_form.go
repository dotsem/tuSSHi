package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dotsem/tuSSHi/internal/config"
	"github.com/dotsem/tuSSHi/internal/tui/components"
	"github.com/dotsem/tuSSHi/internal/tui/style"
	"github.com/dotsem/tuSSHi/internal/validation"

	"github.com/charmbracelet/huh"
)

// BuildHostForm creates a multi-step interactive form for adding or editing an SSH connection.
func (m *Model) BuildHostForm(defaultFile string) *huh.Form {
	m.FormHost = &config.Host{
		Properties: make(map[string]string),
	}

	_, isConfigTab := m.Manager.Configs[defaultFile]
	m.FormDestFile = defaultFile
	if !isConfigTab {
		m.FormDestFile = m.Manager.PrimaryPath
	}
	m.FormProxyJump = ""
	m.FormForwardAgent = ""
	m.FormTagsString = ""

	if m.FormAction == actionEdit && m.SelectedIndex < len(m.Filtered) {
		selected := m.Filtered[m.SelectedIndex]
		m.FormOriginalAlias = selected.Alias
		m.FormHost.Alias = selected.Alias
		m.FormHost.Name = selected.Name
		m.FormHost.User = selected.User
		m.FormHost.Port = selected.Port
		m.FormHost.IdentityFile = selected.IdentityFile
		m.FormDestFile = selected.SourceFile
		m.FormTagsString = strings.Join(selected.Tags, ", ")

		m.FormProxyJump = selected.Properties["ProxyJump"]
		m.FormForwardAgent = selected.Properties["ForwardAgent"]
	}

	var fileOptions []huh.Option[string]
	for _, f := range m.Manager.FileOrder {
		fileOptions = append(fileOptions, huh.NewOption(filepath.Base(f), f))
	}

	var groups []*huh.Group

	if m.FormAction == actionAdd && !isConfigTab {
		groups = append(groups, huh.NewGroup(
			huh.NewSelect[string]().
				Title("Destination SSH Config File").
				Description("Choose the file where this connection block will be saved").
				Options(fileOptions...).
				Value(&m.FormDestFile),
		))
	}

	groups = append(groups, huh.NewGroup(
		huh.NewInput().
			Title("Alias / Connection Name").
			Description("What you will type to connect (e.g. prod-web-01)").
			Placeholder("my-server").
			Value(&m.FormHost.Alias).
			Validate(validation.ValidateAlias),
		huh.NewInput().
			Title("Server Address / HostName").
			Description("Domain or IP address of the target server").
			Placeholder("10.200.1.45").
			Value(&m.FormHost.Name),
		huh.NewInput().
			Title("Username").
			Description("SSH login user").
			Placeholder("deploy").
			Value(&m.FormHost.User),
		huh.NewInput().
			Title("Port").
			Description("SSH target port").
			Placeholder("22").
			Value(&m.FormHost.Port),
	))

	groups = append(groups, huh.NewGroup(
		huh.NewInput().
			Title("Tags").
			Description("Metadata tags (comma, space, or # hashtag separated)").
			Placeholder("production, database, aws").
			Value(&m.FormTagsString),
		huh.NewInput().
			Title("Identity File Path").
			Description("Private key path (e.g. ~/.ssh/id_rsa)").
			Placeholder("~/.ssh/id_rsa").
			Value(&m.FormHost.IdentityFile),
		huh.NewInput().
			Title("Proxy Jump Gateway").
			Description("Intermediate jump host alias if routing through a bastion").
			Placeholder("bastion-host").
			Value(&m.FormProxyJump),
		huh.NewSelect[string]().
			Title("Forward Agent").
			Description("Allow agent forwarding for chained authentication").
			Options(forwardAgentOptions(m.FormForwardAgent)...).
			Value(&m.FormForwardAgent),
	))

	form := huh.NewForm(groups...).
		WithTheme(style.Form()).
		WithWidth(60).
		WithShowHelp(false)

	return form
}

// forwardAgentOptions lists the choices, including a current value such as an agent socket path.
func forwardAgentOptions(current string) []huh.Option[string] {
	options := []huh.Option[string]{
		huh.NewOption("Default (inherit)", ""),
		huh.NewOption("No", "no"),
		huh.NewOption("Yes", "yes"),
	}
	if current != "" && current != "no" && current != "yes" {
		options = append(options, huh.NewOption(current, current))
	}
	return options
}

// ValidateForm validates the current fields in the host form.
func (m *Model) ValidateForm() error {
	if m.FormHost == nil {
		return nil
	}
	return validation.ValidateAlias(m.FormHost.Alias)
}

// executeFormSubmit saves the completed CRUD form details back to disk AST.
func (m *Model) executeFormSubmit() {
	var err error

	m.FormHost.SourceFile = m.FormDestFile
	m.FormHost.Tags = config.ExtractTagsFromComment("# tags: " + m.FormTagsString)
	m.FormHost.Properties["ProxyJump"] = m.FormProxyJump
	m.FormHost.Properties["ForwardAgent"] = m.FormForwardAgent

	switch m.FormAction {
	case actionAdd:
		err = m.Manager.AddHost(m.FormHost.SourceFile, m.FormHost)
		if err == nil {
			m.AddToast(components.ActionAdd, fmt.Sprintf("Host %q added successfully!", m.FormHost.Alias))
		}
	case actionEdit:
		err = m.Manager.UpdateHost(m.FormOriginalAlias, m.FormHost)
		if err == nil {
			m.AddToast(components.ActionEdit, fmt.Sprintf("Host %q updated successfully!", m.FormHost.Alias))
		}
	}

	if err != nil {
		m.AddToast(components.ActionDelete, "Error saving host: "+err.Error())
	}

	m.Reload()
}

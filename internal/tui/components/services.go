package components

import (
	"fmt"
	"github.com/dotsem/tuSSHi/internal/config"
	"github.com/dotsem/tuSSHi/internal/constants"
	tussh "github.com/dotsem/tuSSHi/internal/ssh"
	"github.com/dotsem/tuSSHi/internal/tui/theme"
	"github.com/dotsem/tuSSHi/internal/utils"
	"strings"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ServiceStatus holds the live auth check state for one service host.
type ServiceStatus struct {
	Checked bool
	Result  tussh.AuthResult
}

// ServiceActionMsg is dispatched when a user triggers an action (edit, add, delete) from the Services overlay.
type ServiceActionMsg struct {
	Action string // "edit", "add", "delete"
	Host   *config.Host
}

// Services is an interactive overlay listing all IsService hosts with async auth indicators.
type Services struct {
	Hosts         []*config.Host
	SelectedIndex int
	Results       map[string]*ServiceStatus
	Theme         theme.Theme
}

// Init triggers auth checks for all service hosts immediately.
func (s *Services) Init() tea.Cmd {
	return nil
}

// Update handles navigation and action keybindings in the services overlay.
// It returns true when the overlay should close, false otherwise.
func (s *Services) Update(msg tea.Msg) (tea.Cmd, bool) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch {
		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyEsc):
			return nil, true

		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyUp):
			if s.SelectedIndex > 0 {
				s.SelectedIndex--
			}
			return nil, false

		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyDown):
			if s.SelectedIndex < len(s.Hosts)-1 {
				s.SelectedIndex++
			}
			return nil, false

		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyEdit):
			if s.SelectedIndex >= 0 && s.SelectedIndex < len(s.Hosts) {
				selected := s.Hosts[s.SelectedIndex]
				return func() tea.Msg {
					return ServiceActionMsg{Action: "edit", Host: selected}
				}, true
			}

		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyAdd):
			return func() tea.Msg {
				return ServiceActionMsg{Action: "add"}
			}, true

		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyDelete):
			if s.SelectedIndex >= 0 && s.SelectedIndex < len(s.Hosts) {
				selected := s.Hosts[s.SelectedIndex]
				return func() tea.Msg {
					return ServiceActionMsg{Action: "delete", Host: selected}
				}, true
			}
		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyCopy):
			if s.SelectedIndex >= 0 && s.SelectedIndex < len(s.Hosts) {
				// TODO: send success & error message to toast when toast component is implemented
				selected := s.Hosts[s.SelectedIndex]
				pubKey, _ := tussh.ReadPublicKey(selected.IdentityFile)

				_ = clipboard.WriteAll(pubKey)
				return nil, false
			}

		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyPing):
			if s.SelectedIndex >= 0 && s.SelectedIndex < len(s.Hosts) {
				selected := s.Hosts[s.SelectedIndex]
				if s.Results == nil {
					s.Results = make(map[string]*ServiceStatus)
				}
				s.Results[selected.Alias] = &ServiceStatus{Checked: false}
				return func() tea.Msg {
					return ServiceActionMsg{Action: "ping", Host: selected}
				}, false
			}

		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyPingAll):
			if s.Results == nil {
				s.Results = make(map[string]*ServiceStatus)
			}
			for _, h := range s.Hosts {
				s.Results[h.Alias] = &ServiceStatus{Checked: false}
			}
			return func() tea.Msg {
				return ServiceActionMsg{Action: "pingall"}
			}, false

		}
	}

	return nil, false
}

// SetResult stores an auth check result received from a background tea.Cmd.
func (s *Services) SetResult(alias string, result tussh.AuthResult) {
	if s.Results == nil {
		s.Results = make(map[string]*ServiceStatus)
	}
	s.Results[alias] = &ServiceStatus{Checked: true, Result: result}
}

// View renders the interactive services overlay table.
func (s *Services) View(width int) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(s.Theme.Primary).
		Bold(true).
		Align(lipgloss.Center).
		Width(width)

	divider := lipgloss.NewStyle().
		Foreground(s.Theme.Muted).
		Render(strings.Repeat("─", width))

	muteStyle := lipgloss.NewStyle().Foreground(s.Theme.Muted)
	onlineStyle := lipgloss.NewStyle().Foreground(s.Theme.Success)
	offlineStyle := lipgloss.NewStyle().Foreground(s.Theme.Error)

	selectedRowStyle := lipgloss.NewStyle().
		Background(s.Theme.Highlight).
		Bold(true)

	rows := []string{
		titleStyle.Render("SSH Services"),
		divider,
		"",
	}

	if len(s.Hosts) == 0 {
		rows = append(rows, muteStyle.Align(lipgloss.Center).Width(width).Render("No service hosts configured — press 'a' or use :svc add"))
	} else {
		aliasW := 14
		hostW := 20
		keyW := max(width-aliasW-hostW-7, 24)

		headerStyle := lipgloss.NewStyle().Foreground(s.Theme.Muted).Bold(true)
		header := fmt.Sprintf("    %-*s %-*s %s",
			aliasW, headerStyle.Render("ALIAS"),
			hostW, headerStyle.Render("HOST"),
			headerStyle.Render("KEY"),
		)
		rows = append(rows, header)
		rows = append(rows, muteStyle.Render(strings.Repeat("─", width)))

		for i, h := range s.Hosts {
			isOK := false
			hasError := false
			errMsg := ""

			if st, ok := s.Results[h.Alias]; ok && st.Checked {
				if st.Result.OK {
					isOK = true
				} else {
					hasError = true
					errMsg = st.Result.Error
				}
			}

			aliasCell := truncateStr(h.Alias, aliasW)
			hostCell := truncateStr(h.Name, hostW)
			keyCell := truncateStr(shortenPath(h.IdentityFile), keyW)

			if i == s.SelectedIndex {
				indicator := selectedRowStyle.Foreground(s.Theme.Text).Render("○")
				if isOK {
					indicator = selectedRowStyle.Foreground(s.Theme.Success).Render("●")
				} else if hasError {
					indicator = selectedRowStyle.Foreground(s.Theme.Error).Render("●")
				}

				padLeft := selectedRowStyle.Render("  ")
				padMid := selectedRowStyle.Render("  ")
				restText := fmt.Sprintf("%-*s %-*s %s", aliasW, aliasCell, hostW, hostCell, keyCell)
				restFormatted := selectedRowStyle.Width(max(width-5, 10)).Render(restText)

				rows = append(rows, padLeft+indicator+padMid+restFormatted)

				if hasError {
					errText := truncateStr(errMsg, max(width-8, 15))
					listLine2 := fmt.Sprintf("     └ %s", errText)
					rows = append(rows, selectedRowStyle.Width(width).Render(listLine2))
				}
			} else {
				indicator := muteStyle.Render("○")
				if isOK {
					indicator = onlineStyle.Render("●")
				} else if hasError {
					indicator = offlineStyle.Render("●")
				}

				line1 := fmt.Sprintf("  %s  %-*s %-*s %s",
					indicator,
					aliasW, aliasCell,
					hostW, hostCell,
					keyCell,
				)
				rows = append(rows, line1)

				if hasError {
					errText := truncateStr(errMsg, max(width-8, 15))
					line2 := fmt.Sprintf("     %s %s", muteStyle.Render("└"), offlineStyle.Render(errText))
					rows = append(rows, line2)
				}
			}
		}

	}

	rows = append(rows, "")
	rows = append(rows, muteStyle.Align(lipgloss.Center).Width(width).Render("↑/↓ navigate • e edit • a add • d delete • c copy • p/P recheck • Esc close"))

	return strings.Join(rows, "\n")
}

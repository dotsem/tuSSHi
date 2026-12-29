package components

import (
	"github.com/dotsem/tuSSHi/internal/constants"
	"github.com/dotsem/tuSSHi/internal/tui/theme"
	"github.com/dotsem/tuSSHi/internal/utils"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Confirm represents a reusable TUI confirmation modal component.
type Confirm struct {
	Title       string
	Message     string
	YesSelected bool
	Theme       theme.Theme
	OnConfirm   func() tea.Cmd
	OnCancel    func() tea.Cmd
	YesStr      string
	NoStr       string
	Destructive bool
}

func (c *Confirm) getYesStr() string {
	if c.YesStr == "" {
		return " Yes "
	}
	return c.YesStr
}

func (c *Confirm) getNoStr() string {
	if c.NoStr == "" {
		return " No  "
	}
	return c.NoStr
}

// Init initializes the confirmation dialog.
func (c *Confirm) Init() tea.Cmd {
	return nil
}

// Update processes navigation and selection events.
func (c *Confirm) Update(msg tea.Msg) (tea.Cmd, bool) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch {
		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyLeft):
			c.YesSelected = true
		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyRight):
			c.YesSelected = false
		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyEnter):
			if c.YesSelected && c.OnConfirm != nil {
				return c.OnConfirm(), true
			}
			if !c.YesSelected && c.OnCancel != nil {
				return c.OnCancel(), true
			}
			return nil, true
		case utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyEsc),
			utils.MatchesMultipleStringOptions(keyMsg.String(), constants.KeyQuit):
			return nil, true
		}
	}
	return nil, false
}

// View renders the confirmation modal nicely styled with Lip Gloss.
func (c *Confirm) View(width int) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(c.Theme.Primary).
		Bold(true).
		Align(lipgloss.Center).
		Width(width)

	msgStyle := lipgloss.NewStyle().
		Foreground(c.Theme.Text).
		Align(lipgloss.Center).
		Width(width)

	divider := lipgloss.NewStyle().Foreground(c.Theme.Muted).Render(strings.Repeat("─", width))

	btnActive := lipgloss.NewStyle().
		Background(c.Theme.Primary).
		Foreground(c.Theme.OnAccent).
		Bold(true).
		Padding(0, 3)

	btnDestructive := lipgloss.NewStyle().
		Background(c.Theme.Error).
		Foreground(c.Theme.OnAccent).
		Bold(true).
		Padding(0, 3)

	btnInactive := lipgloss.NewStyle().
		Background(c.Theme.Highlight).
		Foreground(c.Theme.Text).
		Padding(0, 3)

	var yesBtn, noBtn string
	if c.YesSelected {
		if c.Destructive {
			yesBtn = btnDestructive.Render(c.getYesStr())
		} else {
			yesBtn = btnActive.Render(c.getYesStr())
		}
		noBtn = btnInactive.Render(c.getNoStr())
	} else {
		if c.Destructive {
			noBtn = btnDestructive.Render(c.getNoStr())
		} else {
			noBtn = btnActive.Render(c.getNoStr())
		}
		yesBtn = btnInactive.Render(c.getYesStr())
	}

	buttonsRow := lipgloss.JoinHorizontal(lipgloss.Center,
		yesBtn,
		"     ",
		noBtn,
	)
	buttonsStyle := lipgloss.NewStyle().Align(lipgloss.Center).Width(width)

	rows := []string{
		titleStyle.Render(c.Title),
		divider,
		"",
		msgStyle.Render(c.Message),
		"",
		buttonsStyle.Render(buttonsRow),
		"",
		lipgloss.NewStyle().Foreground(c.Theme.Muted).Align(lipgloss.Center).Width(width).Render("← / → to switch • Enter to select • Esc to cancel"),
	}

	return strings.Join(rows, "\n")
}

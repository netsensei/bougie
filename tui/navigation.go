package tui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/netsensei/bougie/config"
)

type Navigation struct {
	input textinput.Model
	mode  browserMode
	ready bool
	width int
}

func NewNavigation() Navigation {
	input := textinput.New()
	input.Placeholder = "go to..."
	input.CharLimit = 250
	input.Focus()

	m := Navigation{
		mode:  nav,
		input: input,
	}

	return m
}

func (m Navigation) Init() tea.Cmd {
	return nil
}

func (m Navigation) Update(msg tea.Msg) (Navigation, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width

	case ErrorMsg:
		m.input.SetValue(msg.url)

	case GeminiQueryMsg:
		m.input.SetValue(msg.url)

	case LocalFileQueryMsg:
		m.input.SetValue(msg.path)

	case GopherFileQueryMsg:
		m.input.SetValue(msg.url)

	case GopherDocumentQueryMsg:
		m.input.SetValue(msg.url)

	case BrowserModeMsg:
		switch browserMode(msg) {
		case view:
			m.input.Blur()
		case nav:
			m.input.Focus()
		}

	case tea.KeyPressMsg:
		if key.Matches(msg, config.Keymap.View) {
			cmds = append(cmds, SetBrowserModeCmd(view))
		}

		if key.Matches(msg, config.Keymap.Enter) {
			value := m.input.Value()
			if value != "" {
				cmds = append(cmds, PushHistoryCmd(value))
				cmds = append(cmds, DispatchQueryCmd(value))
				return m, tea.Batch(cmds...)
			}
		}

		m.input, cmd = m.input.Update(msg)

		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Navigation) View() tea.View {
	logoKey := LogoStyle.Render(" « Bougie » ")
	navKey := NavBaseStyle.Copy().Width(m.width).Render(m.input.View())

	return tea.NewView(lipgloss.JoinHorizontal(lipgloss.Top, logoKey, navKey))
}

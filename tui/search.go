package tui

import (
	"net/url"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/netsensei/bougie/config"
)

type searchDialogCmpnt int

const (
	searchIn searchDialogCmpnt = iota
	cancelBtn
	okBtn
)

type Search struct {
	searchIn    textinput.Model
	url         string
	Width       int
	Height      int
	activeCmpnt searchDialogCmpnt
}

func NewSearch() Search {
	return Search{
		activeCmpnt: searchIn,
	}
}

func (m Search) Init() tea.Cmd {
	return nil
}

func (m Search) Update(msg tea.Msg) (Search, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case SearchMsg:
		in := textinput.New()
		in.Prompt = "Search > "
		in.Placeholder = "go to..."
		in.CharLimit = 250
		in.SetWidth(75)
		in.Focus()

		m.searchIn = in
		m.url = msg.url
		m.activeCmpnt = searchIn

		cmd = SetBrowserModeCmd(input)
		return m, cmd

	case tea.KeyPressMsg:
		if key.Matches(msg, config.Keymap.Enter) {
			value := m.searchIn.Value()

			if value != "" && m.activeCmpnt == okBtn {
				purl, _ := url.Parse(m.url)
				q := purl.Query()
				q.Set("q", value)
				purl.RawQuery = q.Encode()

				cmds = append(cmds, PushHistoryCmd(purl.String()))
				cmds = append(cmds, DispatchQueryCmd(purl.String()))
				return m, tea.Batch(cmds...)
			}

			if m.activeCmpnt == cancelBtn {
				cmds = append(cmds, CancelSearchCmd())
				return m, tea.Batch(cmds...)
			}
		}

		if key.Matches(msg, config.Keymap.CmpntForward) {
			switch m.activeCmpnt {
			case searchIn:
				m.searchIn.Blur()
				m.activeCmpnt = okBtn
				cmds = append(cmds, SetBrowserModeCmd(search))
			case okBtn:
				m.searchIn.Blur()
				m.activeCmpnt = cancelBtn
				cmds = append(cmds, SetBrowserModeCmd(search))
			case cancelBtn:
				m.searchIn.Focus()
				m.activeCmpnt = searchIn
				cmds = append(cmds, SetBrowserModeCmd(input))
			}
		}

		if key.Matches(msg, config.Keymap.CmpntBackward) {
			switch m.activeCmpnt {
			case searchIn:
				m.searchIn.Blur()
				m.activeCmpnt = cancelBtn
				cmds = append(cmds, SetBrowserModeCmd(search))
			case okBtn:
				m.searchIn.Blur()
				m.activeCmpnt = searchIn
				cmds = append(cmds, SetBrowserModeCmd(search))
			case cancelBtn:
				m.searchIn.Focus()
				m.activeCmpnt = okBtn
				cmds = append(cmds, SetBrowserModeCmd(input))
			}
		}

		m.searchIn, cmd = m.searchIn.Update(msg)
		cmds = append(cmds, cmd)

		return m, tea.Batch(cmds...)
	}

	return m, tea.Batch(cmds...)
}

func (m Search) View() tea.View {
	var okButton, cancelButton string
	switch m.activeCmpnt {
	case searchIn:
		okButton = ButtonStyle.MarginRight(2).Render("Search")
		cancelButton = ButtonStyle.Render("Cancel")
	case cancelBtn:
		okButton = ButtonStyle.MarginRight(2).Render("Search")
		cancelButton = ActiveButtonStyle.Render("Cancel")
	case okBtn:
		okButton = ActiveButtonStyle.MarginRight(2).Render("Search")
		cancelButton = ButtonStyle.Render("Cancel")
	}

	question := QuestionStyle.Render(m.searchIn.View())
	buttons := lipgloss.JoinHorizontal(lipgloss.Top, okButton, cancelButton)
	ui := lipgloss.JoinVertical(lipgloss.Center, question, buttons)

	dialog := lipgloss.Place(m.Width, m.Height,
		lipgloss.Center, lipgloss.Center,
		DialogBoxStyle.Render(ui),
		lipgloss.WithWhitespaceChars("  "),
		lipgloss.WithWhitespaceStyle(lipgloss.NewStyle().Foreground(ColorSubtle)),
	)

	return tea.NewView(dialog)
}

func (m *Search) SetSize(width int, height int) {
	m.Width = width
	m.Height = height
}

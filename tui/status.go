package tui

import (
	"fmt"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Status struct {
	spinner  spinner.Model
	status   status
	mode     browserMode
	url      string
	resource string
	err      error
	width    int
}

func NewStatus() Status {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorSpinner)

	m := Status{
		status:  ready,
		mode:    nav,
		spinner: s,
		url:     "",
	}

	return m
}

func (m Status) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m Status) Update(msg tea.Msg) (Status, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width

	case GeminiQueryMsg:
		m.status = loading
		m.url = msg.url

	case GopherDocumentQueryMsg:
		m.status = loading
		m.url = msg.url

	case LocalFileQueryMsg:
		m.status = loading
		m.url = msg.path

	case GeminiDownloadFileMsg:
		m.status = downloading
		m.url = msg.url

	case GopherFileQueryMsg:
		m.status = downloading
		m.url = msg.url

	case FileDownloadedMsg:
		m.status = downloaded
		m.resource = msg.resource

	case ErrorMsg:
		m.status = errored
		m.url = msg.url
		m.err = msg.err

	case ContentReadyMsg:
		m.status = ready
		m.err = nil

	case BrowserModeMsg:
		m.mode = browserMode(msg)

	default:
		m.spinner, cmd = m.spinner.Update(msg)
	}

	return m, cmd
}

func (m Status) View() tea.View {
	var status string
	var statusMsg string
	var mode string

	if m.status == loading {
		statusMsg = fmt.Sprintf("Loading %s...", m.url)

	}

	if m.status == downloading {
		statusMsg = fmt.Sprintf("Downloading %s...", m.url)
	}

	if m.status == downloaded {
		statusMsg = fmt.Sprintf("Downloaded %s succesfully", m.resource)
	}

	if m.status == errored {
		status = fmt.Sprintf("Error: %v", m.err)
	}

	if m.status == ready {
		status = "Ready."
	}

	if m.mode == nav {
		mode = "Navigation"
	}
	if m.mode == view {
		mode = "View"
	}
	if m.mode == search {
		mode = "Search"
	}
	if m.mode == input {
		mode = "Input"
	}
	if m.mode == save {
		mode = "Saving"
	}
	if m.mode == source {
		mode = "Source"
	}

	if m.status == downloading || m.status == loading {
		statusKey := StatusMsgStyle.Render(statusMsg)
		status = lipgloss.JoinHorizontal(lipgloss.Top, m.spinner.View(), statusKey)
	}

	if m.status == downloaded {
		statusKey := StatusMsgStyle.Render(statusMsg)
		status = lipgloss.JoinHorizontal(lipgloss.Top, statusKey)
	}

	statusKey := StatusKeyStyle.Copy().Width(lipgloss.Width(status) + 2).Render(status)
	modeKey := ModeStyle.Render(mode)
	midKey := BarStyle.Copy().
		Width(m.width - lipgloss.Width(statusKey) - lipgloss.Width(modeKey)).
		Render(" ")

	bar := lipgloss.JoinHorizontal(lipgloss.Top, statusKey, midKey, modeKey)

	return tea.NewView(bar)
}

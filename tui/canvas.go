package tui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/netsensei/bougie/config"
)

type Canvas struct {
	viewport   viewport.Model
	mode       browserMode
	doc        string
	content    string
	scheme     string
	currentUrl string
	vpOffset   int
	links      Links
}

func NewCanvas() Canvas {
	vp := viewport.New()
	vp.KeyMap = CanvasKeyMap()
	return Canvas{
		mode:     view,
		viewport: vp,
	}
}

func (m Canvas) Init() tea.Cmd {
	return nil
}

func (c Canvas) Update(msg tea.Msg) (Canvas, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		const chromeHeight = 2 // status bar + navigation bar

		c.viewport.SetWidth(msg.Width)
		c.viewport.SetHeight(msg.Height - chromeHeight)

	case BrowserModeMsg:
		c.mode = browserMode(msg)

	case ContentReadyMsg:
		c.doc = msg.doc
		c.currentUrl = msg.currentUrl
		c.links = NewLinks(msg.links)
		c.content = msg.content
		c.scheme = msg.scheme
		c.viewport.SetYOffset(0)

		//c.viewport.SetContent(string(msg.content))
		c.center(msg.content)
		cmds = append(cmds, SetBrowserModeCmd(view))

		return c, tea.Batch(cmds...)

	case CancelSearchMsg:
		//c.viewport.SetContent(c.content)
		c.center(c.content)
		c.viewport.SetYOffset(c.vpOffset)

		cmds = append(cmds, SetBrowserModeCmd(view))
		return c, tea.Batch(cmds...)

	case ViewSourceMsg:
		c.viewport.SetContent(c.doc)
		c.viewport.SetYOffset(0)

	case RerenderMsg:
		//c.viewport.SetContent(msg.content)
		c.center(string(msg.content))
		offset := msg.active - (c.viewport.Height() / 2)
		c.viewport.SetYOffset(offset)

	case GopherRenderDirectoryMsg:
		cmds = append(cmds, GopherRenderDirectoryCmd(msg.body, msg.url, c.viewport.Width()))

	case GeminiRenderGemTextMsg:
		cmds = append(cmds, GeminiRenderGemTextCmd(msg.capsule, msg.url, c.viewport.Width()))

	case tea.KeyPressMsg:
		if key.Matches(msg, config.Keymap.Nav) {
			cmds = append(cmds, SetBrowserModeCmd(nav))
		}

		if key.Matches(msg, config.Keymap.View) {
			cmds = append(cmds, RerenderCmd(c.scheme, c.currentUrl, c.doc, c.links.ActiveLineNumber(), c.viewport.Width()))
			cmds = append(cmds, SetBrowserModeCmd(view))
		}

		if key.Matches(msg, config.Keymap.Source) {
			cmds = append(cmds, ViewSourceCmd())
			cmds = append(cmds, SetBrowserModeCmd(source))
		}

		if key.Matches(msg, config.Keymap.ItemForward) {
			if c.links.Forward() {
				cmds = append(cmds, RerenderCmd(c.scheme, c.currentUrl, c.doc, c.links.ActiveLineNumber(), c.viewport.Width()))
				return c, tea.Batch(cmds...)
			}
		}

		if key.Matches(msg, config.Keymap.ItemBackward) {
			if c.links.Backward() {
				cmds = append(cmds, RerenderCmd(c.scheme, c.currentUrl, c.doc, c.links.ActiveLineNumber(), c.viewport.Width()))
				return c, tea.Batch(cmds...)
			}
		}

		if key.Matches(msg, config.Keymap.Enter) {
			url := c.links.ActiveURL()
			if url == "" {
				return c, nil
			}
			cmds = append(cmds, PushHistoryCmd(url))
			cmds = append(cmds, DispatchQueryCmd(url))
			return c, tea.Batch(cmds...)
		}

		c.viewport, cmd = c.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	cmds = append(cmds, cmd)

	return c, tea.Batch(cmds...)
}

func (c Canvas) View() tea.View {
	return tea.NewView(c.viewport.View())
}

func (c *Canvas) SetSize(width int, height int) {
	c.viewport.SetWidth(width)
	c.viewport.SetHeight(height)
}

func (c *Canvas) center(content string) {
	block := lipgloss.NewStyle().
		Width(contentWidth).
		Render(content)

	centered := lipgloss.NewStyle().
		Width(c.viewport.Width()).
		Align(lipgloss.Center).
		Render(block)

	c.viewport.SetContent(centered)
}

func CanvasKeyMap() viewport.KeyMap {
	return viewport.KeyMap{
		PageDown:     config.Keymap.PageDown,
		PageUp:       config.Keymap.PageUp,
		HalfPageUp:   config.Keymap.HalfPageUp,
		HalfPageDown: config.Keymap.HalfPageDown,
		Up:           config.Keymap.Up,
		Down:         config.Keymap.Down,
		Left:         config.Keymap.Left,
		Right:        config.Keymap.Right,
	}
}

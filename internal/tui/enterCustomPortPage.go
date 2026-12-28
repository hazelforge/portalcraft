package tui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"git.int32.dev/hazel/portalcraft/internal/vpn"
)

func (m model) updateEnterCustomPortPage(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			port, err := strconv.ParseUint(m.textInput.Value(), 10, 16)
			if err != nil {
				m.error = "failed to parse port: " + err.Error()
				break
			}

			info, err := vpn.PortServer(uint16(port), "custom port")
			if err != nil {
				m.error = "failed to host port server: " + err.Error()
				break
			}

			m.error = ""
			m.serverInfo = info
			m.page = pageHostingPort

			m.textInput.Blur()
			m.textInput, _ = m.textInput.Update(msg)

			return m, m.clientStatusCmd
		}
	}

	ti, cmd := m.textInput.Update(msg)
	m.textInput = ti

	return m, cmd
}

func (m model) viewEnterCustomPortPage() tea.View {
	var c *tea.Cursor
	if !m.textInput.VirtualCursor() {
		c = m.textInput.Cursor()
	}

	sb := strings.Builder{}

	sb.WriteString("enter custom port to host:\n\n")

	sb.WriteString(m.textInput.View())

	sb.WriteString("\n\n")
	if m.error != "" {
		sb.WriteString("Error: ")
		sb.WriteString(m.error)
		sb.WriteString("\n\n")
	}

	v := tea.NewView(sb.String())
	v.Cursor = c
	v.Cursor.Y += 2

	return v
}

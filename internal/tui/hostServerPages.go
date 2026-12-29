package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type serverStatusMessage []string

func (m model) clientStatusCmd() tea.Msg {
	time.Sleep(time.Second * 5)

	peers := m.serverInfo.Server.Status().Peer

	statusLines := make([]string, 0, len(peers))
	for k, p := range peers {
		if !p.Active {
			continue
		}

		path := "relay"
		if p.CurAddr != "" {
			path = "direct"
		}

		statusLines = append(statusLines, fmt.Sprintf("%s %s", k.ShortString(), path))
	}

	slices.Sort(statusLines)

	return serverStatusMessage(statusLines)
}

func (m model) updateHostServerPage(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "c":
			// copy code
			return m, tea.SetClipboard(m.serverInfo.ConnectInfo.EncodeToString())
		}
	case serverStatusMessage:
		m.connectionStats = strings.Join(msg, "\n")
		return m, m.clientStatusCmd
	}

	return m, nil
}

func (m model) renderServerInfoPage(sb *strings.Builder) {
	sb.WriteString("Connect with code:\n\n")
	sb.WriteString(lipgloss.Wrap(m.serverInfo.ConnectInfo.EncodeToString(), m.width, ""))
	sb.WriteString("\n\n(Press 'c' to copy code. May not work in all terminals.)\n\n")

	sb.WriteString("Connected Clients:\n")
	sb.WriteString(m.connectionStats)
}

func (m model) viewHostingPortPage() tea.View {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("Hosting port server for port %d\n\n", m.serverInfo.ConnectInfo.Port))

	m.renderServerInfoPage(&sb)
	return tea.NewView(sb.String())
}

func (m model) viewHostMinecraftLanWorldPage() tea.View {
	sb := strings.Builder{}

	sb.WriteString(fmt.Sprintf("Hosting minecraft lan world %q \n\n", m.serverInfo.ConnectInfo.Motd))

	m.renderServerInfoPage(&sb)

	return tea.NewView(sb.String())
}

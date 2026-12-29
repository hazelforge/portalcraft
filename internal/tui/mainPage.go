package tui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"git.int32.dev/hazel/portalcraft/internal/mc"
	"git.int32.dev/hazel/portalcraft/internal/vpn"
)

type scanData struct {
	lanWorlds      []mc.ServerInfo
	cancelScan     context.CancelFunc
	serverInfoChan chan mc.ServerInfo
}

type worldFoundMsg mc.ServerInfo

func waitForNextServerInfo(worlds <-chan mc.ServerInfo) tea.Cmd {
	return func() tea.Msg {
		return worldFoundMsg(<-worlds)
	}
}

func (m model) updateMainPage(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor+1 < len(m.scanData.lanWorlds)+2 {
				m.cursor++
			}

		case "enter":
			// stop scan, since we're done waiting to see worlds
			m.scanData.cancelScan()

			switch m.cursor {
			case 0:
				m.page = pageConnectWithCode
				m.textInput.Placeholder = "share code"
				m.textInput.Reset()
				m.textInput.Focus()
				m.textInput.SetVirtualCursor(false)
				return m, textinput.Blink
			case 1:
				m.page = pageEnterCustomPort
				m.textInput.Placeholder = "custom port"
				m.textInput.Reset()
				m.textInput.Focus()
				m.textInput.SetVirtualCursor(false)
				return m, textinput.Blink
			default:
				m.page = pageHostMinecraftLanWorld
				world := m.scanData.lanWorlds[m.cursor-2]

				serverInfo, err := vpn.PortServer(world.Port, world.Motd)
				if err != nil {
					m.error = fmt.Sprintf("error starting port server: %s", err)
					return m, nil
				}

				m.page = pageHostMinecraftLanWorld
				m.error = ""
				m.serverInfo = serverInfo

				return m, m.clientStatusCmd
			}

		}
	case worldFoundMsg:
		found := false
		for _, world := range m.scanData.lanWorlds {
			if world.Motd == msg.Motd && world.Addr.String() == msg.Addr.String() && world.Port == msg.Port {
				found = true
				break
			}
		}

		if !found {
			m.scanData.lanWorlds = append(m.scanData.lanWorlds, mc.ServerInfo(msg))
		}

		return m, waitForNextServerInfo(m.scanData.serverInfoChan)
	default:
		spinner, cmd := m.spinner.Update(msg)
		m.spinner = spinner
		return m, cmd
	}

	return m, nil
}

var highlightStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("4"))

func renderWithCursor(sb *strings.Builder, selected bool, msg string) {
	if selected {
		sb.WriteString(highlightStyle.Render("> "))
		sb.WriteString(highlightStyle.Render(msg))
	} else {
		sb.WriteString("  ")
		sb.WriteString(msg)
	}
}

var spinnerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))

func (m model) viewMainPage() tea.View {
	sb := strings.Builder{}
	sb.WriteString("Choose what action you want to take\n\n")

	renderWithCursor(&sb, m.cursor == 0, "Connect with code")
	sb.WriteString("\n")

	renderWithCursor(&sb, m.cursor == 1, "Host custom tcp port")
	sb.WriteString("\n\n")

	for i, world := range m.scanData.lanWorlds {
		renderWithCursor(&sb, m.cursor-2 == i, fmt.Sprintf("Share Minecraft lan world %q", world.Motd))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")

	sb.WriteString(spinnerStyle.Render(m.spinner.View()))
	sb.WriteString(" Scanning for minecraft lan worlds...\n\n")

	sb.WriteString("press q to quit\n")

	return tea.NewView(sb.String())
}

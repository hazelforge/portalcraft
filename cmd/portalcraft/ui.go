package main

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	lanWorlds      []ServerInfo
	cursor         int
	scanCtx        context.Context
	cancelScan     context.CancelFunc
	serverInfoChan chan ServerInfo
}

func initialModel() model {
	ctx, cancel := context.WithCancel(context.Background())
	infoChan := scanForMinecraftLanWorlds(ctx)
	return model{
		lanWorlds:      make([]ServerInfo, 0),
		cursor:         0,
		cancelScan:     cancel,
		serverInfoChan: infoChan,
	}
}

type worldFoundMsg ServerInfo

func waitForNextServerInfo(worlds <-chan ServerInfo) tea.Cmd {
	return func() tea.Msg {
		return worldFoundMsg(<-worlds)
	}
}

func (m model) Init() tea.Cmd {
	return waitForNextServerInfo(m.serverInfoChan)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor+1 < len(m.lanWorlds)+2 {
				m.cursor++
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case worldFoundMsg:
		found := false
		for _, world := range m.lanWorlds {
			if world.Motd == msg.Motd && world.Addr.String() == msg.Addr.String() && world.Port == msg.Port {
				found = true
				break
			}
		}

		if !found {
			m.lanWorlds = append(m.lanWorlds, ServerInfo(msg))
		}

		return m, waitForNextServerInfo(m.serverInfoChan)
	}

	return m, nil
}

func (m model) View() tea.View {
	sb := strings.Builder{}
	sb.WriteString("Choose what action you want to take\n\n")

	cursor := " "
	if m.cursor == 0 {
		cursor = ">"
	}
	sb.WriteString(fmt.Sprintf("%s Connect with code\n", cursor))

	cursor = " "
	if m.cursor == 1 {
		cursor = ">"
	}

	sb.WriteString(fmt.Sprintf("%s Host custom tcp port\n\n", cursor))

	for i, world := range m.lanWorlds {
		// Is the cursor pointing at this choice?
		cursor := " " // no cursor
		if m.cursor-2 == i {
			cursor = ">" // cursor!
		}

		// Render the row
		sb.WriteString(fmt.Sprintf("%s Share Minecraft lan world %q\n", cursor, world.Motd))
	}

	sb.WriteString("\n\npress q to quit")

	return tea.NewView(sb.String())
}

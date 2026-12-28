package tui

import (
	"context"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"git.int32.dev/hazel/portalcraft/internal/mc"
	"git.int32.dev/hazel/portalcraft/internal/vpn"
)

type page uint8

const (
	pageMenu            page = iota // done
	pageConnectWithCode             // done
	pageEnterCustomPort
	pageHostMinecraftLanWorld // done
	pageHostingPort           // done
	pageConnectedAsClient     // done
)

type model struct {
	page   page
	cursor int

	error string

	scanData scanData
	spinner  spinner.Model

	textInput textinput.Model

	clientInfo vpn.ClientPortForward

	serverInfo vpn.ServerInfo

	connectionStats string

	width  int
	height int
}

func InitialModel() model {
	ctx, cancel := context.WithCancel(context.Background())
	infoChan := mc.ScanForMinecraftLanWorlds(ctx)
	s := spinner.New()
	s.Spinner = spinner.Dot

	return model{
		page:    pageMenu,
		cursor:  0,
		spinner: s,

		textInput: textinput.New(),

		scanData: scanData{
			lanWorlds:      make([]mc.ServerInfo, 0),
			cancelScan:     cancel,
			serverInfoChan: infoChan,
		},
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(waitForNextServerInfo(m.scanData.serverInfoChan), m.spinner.Tick)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			if m.textInput.Focused() && msg.String() == "q" {
				break
			}

			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	switch m.page {
	case pageMenu:
		return m.updateMainPage(msg)
	case pageConnectWithCode:
		return m.updateConnectWithCodePage(msg)
	case pageConnectedAsClient:
		return m.updateConnectedAsClientPage(msg)
	case pageHostMinecraftLanWorld, pageHostingPort:
		return m.updateHostServerPage(msg)
	case pageEnterCustomPort:
		return m.updateEnterCustomPortPage(msg)
	}

	return m, nil
}

func (m model) View() tea.View {
	switch m.page {
	case pageMenu:
		return m.viewMainPage()
	case pageConnectWithCode:
		return m.connectWithCodeView()
	case pageConnectedAsClient:
		return m.viewConnectedAsClient()
	case pageHostMinecraftLanWorld:
		return m.viewHostMinecraftLanWorldPage()
	case pageHostingPort:
		return m.viewHostingPortPage()
	case pageEnterCustomPort:
		return m.viewEnterCustomPortPage()
	}

	return tea.NewView("")
}

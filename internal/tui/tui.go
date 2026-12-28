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
	pageMenu page = iota
	pageConnectWithCode
	pageHostCustomPort
	pageHostMinecraftLanWorld
	pageHostingPort
	pageConnectedAsClient
)

type model struct {
	page   page
	cursor int

	error string

	scanData      scanData
	selectedWorld mc.ServerInfo
	spinner       spinner.Model

	textInput textinput.Model

	clientInfo vpn.ClientPortForward

	connectionStats string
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
	}

	switch m.page {
	case pageMenu:
		return m.updateMainPage(msg)
	case pageConnectWithCode:
		return m.updateConnectWithCodePage(msg)
	case pageConnectedAsClient:
		return m.updateConnectedAsClientPage(msg)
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
	}

	return tea.NewView("")
}

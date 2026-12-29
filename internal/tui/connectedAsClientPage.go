package tui

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"tailscale.com/ipn/ipnstate"
)

type pingMsg struct {
	result *ipnstate.PingResult
	err    error
}

func (m model) pingServerCmd(sleep time.Duration) func() tea.Msg {
	return func() tea.Msg {
		if sleep > 0 {
			time.Sleep(sleep)
		}

		ping, err := m.clientInfo.Client.DiscoPing(context.Background())

		return pingMsg{
			result: ping,
			err:    err,
		}
	}
}

func (m model) viewConnectedAsClient() tea.View {
	sb := strings.Builder{}

	if m.clientInfo.Motd != "custom port" {
		addrString := m.clientInfo.Addr.String()
		addr, ok := m.clientInfo.Addr.(*net.TCPAddr)
		if ok {
			addrString = fmt.Sprintf("127.0.0.1:%d", addr.Port)
		}

		sb.WriteString(fmt.Sprintf("Connected to minecraft world: %q\nJoin at %s\n\n", m.clientInfo.Motd, addrString))
	} else {
		sb.WriteString(fmt.Sprintf("Connected to custom port %d\nConnect at %s\n\n", m.serverInfo.ConnectInfo.Port, m.clientInfo.Addr.String()))
	}

	sb.WriteString(m.connectionStats)

	if m.error != "" {
		sb.WriteString(m.error)
	}

	sb.WriteString("press q to quit")

	return tea.NewView(sb.String())
}

func (m model) updateConnectedAsClientPage(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case pingMsg:
		if msg.err != nil {
			m.error = fmt.Sprintf("error pinging server: %s\n\n", msg.err)
		} else {
			m.error = ""

			latency := int64(msg.result.LatencySeconds * 1000)
			path := "relay"
			if msg.result.Endpoint != "" {
				path = "direct"
			}
			m.connectionStats = fmt.Sprintf("connectecd to server\nConnection: %s\nPing: %dms\n\n", path, latency)
		}

		return m, m.pingServerCmd(time.Second * 10)
	}

	return m, nil
}

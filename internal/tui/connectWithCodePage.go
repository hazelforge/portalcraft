package tui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"git.int32.dev/hazel/portalcraft/internal/mc"
	"git.int32.dev/hazel/portalcraft/internal/vpn"
)

func (m model) updateConnectWithCodePage(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			// parse addr into parts: tcaddr, port, motd?
			info, err := vpn.ParseConnString(strings.ReplaceAll(m.textInput.Value(), " ", ""))
			if err != nil {
				// show err?
				m.error = fmt.Sprintf("error validating address: %s", err)
				break
			}

			m.page = pageConnectedAsClient
			m.serverInfo = vpn.ServerInfo{
				ConnectInfo: info,
				Server:      nil,
			}

			var cl vpn.ClientPortForward
			// need to parse port from addr...
			cl, err = vpn.PortForwardClient(info.Tcaddr, info.Port, info.Port)
			if err != nil {
				if errors.Is(err, syscall.EADDRINUSE) {
					cl, err = vpn.PortForwardClient(info.Tcaddr, 0, info.Port)
					if err != nil {
						panic(err)
					}
				}
			}

			ip, ok := cl.Addr.(*net.TCPAddr)
			if ok {
				slog.Info("got valid ip", "ip", ip, "port", ip.Port)
				go mc.AdvertizeLanWorld(context.Background(), info.Motd, uint16(ip.Port))
			}

			cl.Motd = info.Motd
			m.clientInfo = cl
			m.textInput.Blur()
			m.textInput, _ = m.textInput.Update(msg)
			m.error = ""
			return m, m.pingServerCmd(0)
		}
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) connectWithCodeView() tea.View {
	var c *tea.Cursor
	if !m.textInput.VirtualCursor() {
		c = m.textInput.Cursor()
	}

	sb := strings.Builder{}
	sb.WriteString(m.textInput.View())

	if m.error != "" {
		sb.WriteRune('\n')
		sb.WriteRune('\n')
		sb.WriteString(m.error)
	}

	v := tea.NewView(sb.String())
	v.Cursor = c
	return v
}

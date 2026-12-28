package vpn

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"

	"github.com/tailscale/tailcat"
	"tailscale.com/wgengine/filter"
)

type ConnectInfo struct {
	Port   uint16
	Motd   string
	Tcaddr tailcat.Addr
}

type ServerInfo struct {
	ConnectInfo ConnectInfo
	Server      *tailcat.Server
}

func (ci ConnectInfo) EncodeToString() string {
	data, err := json.Marshal(ci)
	if err != nil {
		panic(err)
	}

	return base64.StdEncoding.EncodeToString(data)
}

var ErrInvalidConnString = errors.New("invalid conn string")

func ParseConnString(s string) (ConnectInfo, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		slog.Error("parse conn string: failed to decode base64", "err", err)
		return ConnectInfo{}, ErrInvalidConnString
	}

	info := ConnectInfo{}
	err = json.Unmarshal(b, &info)
	if err != nil {
		slog.Error("parse conn string: failed to decode json", "err", err)
		return info, ErrInvalidConnString
	}

	info.Tcaddr, err = ValidateAddr(string(info.Tcaddr))
	if err != nil {
		slog.Error("parse conn string: failed to validate tailcat addr", "err", err)
		return info, ErrInvalidConnString
	}

	return info, nil
}

// ValidateAddr checks that s is a well-formed tailcat address and returns it
// with surrounding whitespace removed. It makes no network calls, so it does
// not tell whether the server is reachable.
func ValidateAddr(s string) (tailcat.Addr, error) {
	addr := tailcat.Addr(strings.TrimSpace(s))
	ci, err := tailcat.ParseAddr(addr)
	if err != nil {
		return "", fmt.Errorf("invalid tailcat address: %w", err)
	}
	if ci.ServerPublic.IsZero() {
		return "", errors.New("invalid tailcat address: missing server key")
	}
	return addr, nil
}

type ClientPortForward struct {
	Client *tailcat.Client
	Addr   net.Addr
	Motd   string
}

func PortForwardClient(addr tailcat.Addr, localPort, remotePort uint16) (ClientPortForward, error) {
	cl := tailcat.NewClient(addr)
	cl.Logf = logDebug

	l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", localPort))
	if err != nil {
		slog.Error("failed to open port", "port", localPort, "err", err)
		return ClientPortForward{}, err
	}

	go func() {
		for {
			c2, err := l.Accept()
			if err != nil {
				slog.Error("error accepting client on local port", "port", localPort, "err", err)
				return
			}

			go func() {
				c, err := cl.DialTCPPort(context.Background(), remotePort)
				if err != nil {
					slog.Error("failed to dial through tailcat", "err", err)
					c2.Close()
					return
				}

				tailcat.ProxyConns(c, c2)
			}()
		}
	}()

	return ClientPortForward{
		Client: cl,
		Addr:   l.Addr(),
	}, nil
}

func PortServer(allowedPort uint16, motd string) (ServerInfo, error) {
	s := &tailcat.Server{
		ServedTCPPorts: []filter.PortRange{
			filter.PortRange{
				First: allowedPort,
				Last:  allowedPort,
			},
		},
		OnTCP: func(port uint16) (handler func(net.Conn)) {
			return func(conn net.Conn) {
				if port != allowedPort {
					conn.Close()
				}

				defer conn.Close()

				c2, err := net.Dial("tcp4", "127.0.0.1:"+strconv.FormatUint(uint64(port), 10))
				if err != nil {
					slog.Error("error connecting to localhost", "port", port, "err", err)
					return
				}

				tailcat.ProxyConns(conn, c2)
			}
		},
		Logf: logDebug,
	}

	if err := s.Start(); err != nil {
		return ServerInfo{}, fmt.Errorf("failed to start server: %w", err)
	}

	info := ConnectInfo{
		Motd:   motd,
		Port:   allowedPort,
		Tcaddr: s.TailcatAddr(),
	}

	// go func() {
	// 	for {
	// 		time.Sleep(5 * time.Second)
	// 		peers := s.Status().Peer
	// 		for _, p := range peers {
	// 			fmt.Printf("relay: %s, direct: %s\n", p.Relay, p.CurAddr)
	// 		}
	// 	}
	// }()

	return ServerInfo{
		ConnectInfo: info,
		Server:      s,
	}, nil
}

func logDebug(format string, args ...any) {
	slog.Debug(fmt.Sprintf(format, args...))
}

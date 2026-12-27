package main

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/tailscale/tailcat"
	"tailscale.com/wgengine/filter"
)

func main() {
	if len(os.Args) > 1 {
		if os.Args[1] == "advert" {
			motd := os.Args[2]

			ctx := context.Background()
			advertizeLanWorld(ctx, motd, 25565)
			return
		} else if os.Args[1] == "scan" {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			term := make(chan os.Signal)
			signal.Notify(term, os.Interrupt)

			serverInfoC := scanForMinecraftLanWorlds(ctx)

			received := make(map[string]struct{})

			for {
				select {
				case <-ctx.Done():
					return
				case <-term:
					return
				case info := <-serverInfoC:
					msg := fmt.Sprintf("Motd: %q Port: %d Addr: %s Iface: %s", info.Motd, info.Port, info.Addr.String(), info.iface.Name)
					hsh := base64.StdEncoding.EncodeToString(md5.New().Sum([]byte(msg)))
					if _, ok := received[hsh]; !ok {
						fmt.Println(msg)
						received[hsh] = struct{}{}
					}
				}
			}

		} else if os.Args[1] == "server" {
			portServer(uint16(12345))
		} else {
			portForwardClient(uint16(12345), uint16(12345))
			return
		}
	} else {
		p := tea.NewProgram(initialModel())
		if _, err := p.Run(); err != nil {
			slog.Error("failed to run tea program", "err", err)
			os.Exit(1)
		}
	}
}

func portForwardClient(localPort, remotePort uint16) {
	cl := tailcat.NewClient(tailcat.Addr(os.Args[1]))
	cl.Logf = logDebug
	defer cl.Close()

	l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", localPort))
	if err != nil {
		slog.Error("failed to open port", "port", localPort, "err", err)
		return
	}

	go func() {
		for {
			time.Sleep(5 * time.Second)
			ping, err := cl.DiscoPing(context.Background())
			if err != nil {
				slog.Error("failed to ping", "err", err)
				continue
			}

			fmt.Printf("%+v\n", ping)
		}
	}()

	for {
		c2, err := l.Accept()
		if err != nil {
			slog.Error("error accepting client on local poert", "port", localPort, "err", err)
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
}

func portServer(allowedPort uint16) {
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
		log.Fatal(err)
	}

	fmt.Println(s.TailcatAddr())

	go func() {
		for {
			time.Sleep(5 * time.Second)
			peers := s.Status().Peer
			for _, p := range peers {
				fmt.Printf("relay: %s, direct: %s\n", p.Relay, p.CurAddr)
			}
		}
	}()

	select {}
}

func logDebug(format string, args ...any) {
	slog.Debug(fmt.Sprintf(format, args...))
}

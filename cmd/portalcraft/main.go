package main

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"time"

	"github.com/tailscale/tailcat"
	"tailscale.com/wgengine/filter"
)

func main() {
	fmt.Println("portalcraft 0.0.1")

	if len(os.Args) > 1 {
		if os.Args[1] == "advert" {
			motd := os.Args[2]

			ctx := context.Background()
			advertizeLanWorld(ctx, motd, 25565)
			return
		}
		if os.Args[1] == "scan" {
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
		}

		portForwardClient(uint16(12345), uint16(12345))
		return
	}

	portServer(uint16(12345))
}

func advertizeLanWorld(ctx context.Context, motd string, port uint16) {
	msg := []byte(fmt.Sprintf("[MOTD]%s[/MOTD][AD]%d[/AD]", motd, port))

	group, err := net.ResolveUDPAddr("udp4", "224.0.2.60:4445")
	if err != nil {
		panic(err)
	}

	conn, err := net.DialUDP("udp4", nil, group)
	if err != nil {
		slog.Error("failed to dial udp broadcast addr", "err", err)
		return
	}

	defer conn.Close()

	ticker := time.NewTicker(2000 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			_, err := conn.Write(msg)
			if err != nil {
				slog.Error("failed to write to broadcast", "err", err)
			}
		case <-ctx.Done():
			return
		}
	}
}

func scanForMinecraftLanWorlds(ctx context.Context) chan ServerInfo {
	interfaces, err := net.Interfaces()
	if err != nil {
		slog.Error("failed to get interfaces", "err", err)
		return nil
	}

	serverInfoChan := make(chan ServerInfo)
	for _, i := range interfaces {
		conn, err := net.ListenMulticastUDP("udp4", &i, net.UDPAddrFromAddrPort(netip.MustParseAddrPort("224.0.2.60:4445")))
		if err != nil {
			slog.Error("failed to listen for broadcast on interface", "name", i.Name, "err", err)
			continue
		}

		go handleUdpScan(ctx, conn, serverInfoChan, i)
	}

	return serverInfoChan
}

type ServerInfo struct {
	Port  uint16
	Addr  net.Addr
	Motd  string
	iface net.Interface
}

// maxBroadcastSize is far larger than any real LAN announcement. Longer
// datagrams are truncated or rejected by the OS, so they can't grow memory.
const maxBroadcastSize = 2048

var broadcastPattern = regexp.MustCompile(`(?s)\[MOTD\](.*?)\[/MOTD\]\[AD\](\d{1,5})\[/AD\]`)

func parseBroadcast(packet []byte) (motd string, port uint16, ok bool) {
	m := broadcastPattern.FindSubmatch(packet)
	if m == nil {
		return "", 0, false
	}

	p, err := strconv.ParseUint(string(m[2]), 10, 16)
	if err != nil || p == 0 {
		return "", 0, false
	}

	return string(m[1]), uint16(p), true
}

func handleUdpScan(ctx context.Context, conn *net.UDPConn, out chan<- ServerInfo, iface net.Interface) {
	defer conn.Close()

	// Each announcement is one datagram, so nothing is kept between reads.
	buf := make([]byte, maxBroadcastSize)
	for ctx.Err() == nil {
		if err := conn.SetReadDeadline(time.Now().Add(time.Second * 5)); err != nil {
			slog.Error("failed to set conn read deadline", "err", err)
			return
		}

		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}

			if !errors.Is(err, os.ErrDeadlineExceeded) {
				slog.Error("failed to receive udp message", "err", err, "addr", addr)
			}
			continue
		}

		motd, port, ok := parseBroadcast(buf[:n])
		if !ok {
			continue
		}

		select {
		case out <- ServerInfo{Port: port, Addr: addr, Motd: motd, iface: iface}:
		case <-ctx.Done():
			return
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

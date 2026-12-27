package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"regexp"
	"strconv"
	"time"
)

type ServerInfo struct {
	Port  uint16
	Addr  net.Addr
	Motd  string
	iface net.Interface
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

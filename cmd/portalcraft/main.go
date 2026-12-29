package main

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"git.int32.dev/hazel/portalcraft/internal/mc"
	"git.int32.dev/hazel/portalcraft/internal/tui"
	"git.int32.dev/hazel/portalcraft/internal/vpn"
)

var Version = "dev"

func main() {
	if len(os.Args) > 1 {
		if os.Args[1] == "advert" {
			motd := os.Args[2]

			ctx := context.Background()
			mc.AdvertizeLanWorld(ctx, motd, 25565)
			return
		} else if os.Args[1] == "version" {
			fmt.Println("version:", Version)
		} else if os.Args[1] == "licenses" {
			printLicenses()
		} else if os.Args[1] == "scan" {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			term := make(chan os.Signal, 1)
			signal.Notify(term, os.Interrupt)

			serverInfoC := mc.ScanForMinecraftLanWorlds(ctx)

			received := make(map[string]struct{})

			for {
				select {
				case <-ctx.Done():
					return
				case <-term:
					return
				case info := <-serverInfoC:
					msg := fmt.Sprintf("Motd: %q Port: %d Addr: %s Iface: %s", info.Motd, info.Port, info.Addr.String(), info.Iface.Name)
					hsh := base64.StdEncoding.EncodeToString(md5.New().Sum([]byte(msg)))
					if _, ok := received[hsh]; !ok {
						fmt.Println(msg)
						received[hsh] = struct{}{}
					}
				}
			}

		} else if os.Args[1] == "server" {
			var err error
			var port uint64 = 12345
			if len(os.Args) > 2 {
				port, err = strconv.ParseUint(os.Args[2], 10, 16)
				if err != nil {
					slog.Error("invalid port", "err", err)
					os.Exit(1)
				}
			}

			info, err := vpn.PortServer(uint16(port), "fake world")
			if err != nil {
				slog.Error("failed to host server", "err", err)
				os.Exit(1)
			}

			fmt.Println("Join with code: ", info.ConnectInfo.EncodeToString())

			return
		} else {
			tcAddr, err := vpn.ValidateAddr(os.Args[1])
			if err != nil {
				slog.Error("failed to validate tailcat addr", "err", err)
				os.Exit(1)
			}

			vpn.PortForwardClient(tcAddr, uint16(12345), uint16(12345))
			select {}
		}
	} else {
		// log to a file so output doesn't corrupt the TUI
		f, err := os.OpenFile("portalcraft.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			fmt.Fprintln(os.Stderr, "failed to open log file:", err)
			os.Exit(1)
		}
		defer f.Close()

		slog.SetDefault(slog.New(slog.NewTextHandler(f, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})))

		p := tea.NewProgram(tui.InitialModel())
		if _, err := p.Run(); err != nil {
			// the TUI has exited, so the terminal is safe to write to
			fmt.Fprintln(os.Stderr, "failed to run tea program:", err)
			os.Exit(1)
		}
	}
}

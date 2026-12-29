# portalcraft

Play on a Minecraft "Open to LAN" world with friends over the internet. No port forwarding, no accounts, no dedicated server.

portalcraft is a terminal app. The host picks a world and gets a share code, friends paste the code, and the world appears in their Minecraft multiplayer list as if it were on their own network. It can also share any other TCP port.

<!-- SCREENSHOT: hero image. The portalcraft main menu next to a friend's Minecraft multiplayer list showing the world. -->
> 📷 **Screenshot placeholder:** portalcraft and the shared world in Minecraft

## Requirements

- **Minecraft: Java Edition** for both host and friends, on the same game version. Bedrock Edition is not supported for now.
- portalcraft running on the host's computer **and** on each friend's computer.
- An internet connection.
- [Go](https://go.dev/dl/) 1.27.5 or newer to build from source.

## Install

Build from source:

```sh
# First, clone the repo.

cd portalcraft
go build ./cmd/portalcraft/
```

This creates `portalcraft` (`portalcraft.exe` on Windows) in the current folder.

### Cross-compiling

With [Task](https://taskfile.dev) installed, you can build for other platforms. Output goes to `build/`.

| Command | Target |
| --- | --- |
| `task build-windows-amd64` | Windows, 64-bit |
| `task build-linux-amd64` | Linux, x86-64 |
| `task build-linux-arm64` | Linux, ARM64 |
| `task build-macos-arm64` | macOS, Apple silicon |
| `task build-all` | All of the above |

## Usage

Run portalcraft from a terminal:

```sh
./portalcraft          # Linux and macOS
.\portalcraft.exe      # Windows
```

Move with the arrow keys (or `j` / `k`) and press `Enter` to select.

### Host a world

1. In Minecraft, open your single-player world, press `Esc`, choose **Open to LAN**, then **Start LAN World**.

   <!-- SCREENSHOT: Minecraft pause menu / Open to LAN screen, with the "Start LAN World" button visible. -->
   > 📷 **Screenshot placeholder:** Minecraft's "Open to LAN" screen

2. Start portalcraft **on the same computer**. After a few seconds your world appears under "Scanning for minecraft lan worlds".

3. Select **Share Minecraft lan world "…"**.

   <!-- SCREENSHOT: main menu with a detected world highlighted by the cursor. -->
   > 📷 **Screenshot placeholder:** main menu with your world selected

4. Press `c` to copy the share code and send it to your friends. If your terminal doesn't support copying this way, select the code and copy it by hand.

   <!-- SCREENSHOT: hosting page showing the share code, the "press c" hint, and at least one connected client. Blur the code. -->
   > 📷 **Screenshot placeholder:** hosting page with share code and connected clients

Keep both Minecraft and portalcraft open while your friends play.

The list may also show worlds hosted by other computers on your network. Only worlds running on your own computer can be shared.

### Join a friend's world

1. Start portalcraft and select **Connect with code**.

2. Paste the share code and press `Enter`.

   <!-- SCREENSHOT: the share code input with a code pasted in. Blur the code. -->
   > 📷 **Screenshot placeholder:** entering the share code

3. Wait for the connection status to appear. It shows the address to join, your ping, and whether the connection is direct or relayed.

   <!-- SCREENSHOT: connected page showing "Join at 127.0.0.1:…", connection type, and ping. -->
   > 📷 **Screenshot placeholder:** connected page with join address

4. In Minecraft, open **Multiplayer**. The world shows up at the bottom of the server list as a LAN world. If it doesn't, choose **Direct Connection** and enter the address portalcraft shows.

   <!-- SCREENSHOT: Minecraft multiplayer screen with the LAN world listed. -->
   > 📷 **Screenshot placeholder:** the world in Minecraft's multiplayer list

Keep portalcraft open while you play.

### Share another TCP port

1. On the host, select **Host custom tcp port**, enter the port number, and press `Enter`. The service must be reachable at `127.0.0.1` on that port.
2. Send the share code to the other person.
3. They choose **Connect with code**, then connect their client to `127.0.0.1` on the port shown. This is the host's port number if it was free on their machine, otherwise a random one.

Only TCP is supported.

## Security

- **Treat the share code like a password.** Anyone who has it can connect to the shared port while portalcraft is running.
- Only the port you choose is exposed, not the rest of your computer.
- Quitting portalcraft ends the share. The next session gets a new code.
- On the joining side, the forwarded port listens on all network interfaces, so other devices on your local network can use it too.

## How it works

portalcraft uses [tailcat](https://github.com/tailscale/tailcat) to create an end-to-end encrypted WireGuard tunnel between the two computers, with no Tailscale account needed. Tailscale's relay servers are used to set up the connection, and carry the traffic if a direct path can't be made.

To find worlds, portalcraft listens for the announcements Minecraft multicasts on your local network. On the joining side, it sends the same kind of announcement so the forwarded world appears in the multiplayer list.

## Troubleshooting

- **My world isn't detected.** Check that you clicked **Start LAN World** and that Minecraft and portalcraft are on the same computer. A firewall may also be blocking multicast. Running portalcraft inside WSL or a virtual machine while Minecraft runs outside it may prevent detection.
- **The share code is rejected.** Make sure you copied the whole code. Codes from an earlier session no longer work.
- **The connection is slow.** If the status says `relay`, traffic is going through a relay server, which adds latency.
- **Something else went wrong.** Check `portalcraft.log`, created in the folder you ran portalcraft from.

## Controls

| Key | Action |
| --- | --- |
| `↑` / `↓` or `k` / `j` | Move |
| `Enter` | Select or confirm |
| `c` | Copy the share code (hosting screens) |
| `q` | Quit (except while typing in a text field) |
| `Ctrl+C` | Quit |

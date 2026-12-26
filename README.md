# Serverus

A cross-platform app for managing remote servers, built with
[giode](https://github.com/xmhrnx/giode) and its
[CLI](https://github.com/xmhrnx/giode/tree/main/cli). It runs natively (no webview) on Windows,
macOS and Linux, and builds for Android.

Website: <https://xmhrnx.github.io/serverus/>

## Development

Use Go 1.26.6 or later and the Giode CLI matching the version in `go.mod`.
On Linux, install the [Gio development libraries](https://gioui.org/doc/install)
for X11, Wayland, EGL and Vulkan. The release workflow lists the Ubuntu packages.

```sh
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@v2.0.23-alpha.1
giode fmt -check .
giode test -race ./...
giode run
```

Add `$(go env GOPATH)/bin` to your PATH if the CLI is missing.
Use `giode dev` for live development. Views live in `.gox` files next to
their state and handlers. Giode compiles the markup in a temporary overlay.
Plain `go test` and `go build` skip these files.

## Features

**Servers**
- Any number of servers in a searchable sidebar, grouped, with tags, colors and live
  connection status. Right-click a server to connect, reconnect, disconnect, wake, edit,
  duplicate or delete it.
- Connection types:
  - **SSH**: password, private key (with passphrase) or SSH agent (ssh-agent, the Windows
    OpenSSH agent, 1Password, Secretive). Keyboard-interactive and one-time codes are
    supported, as is a **jump host** (like `ssh -J`, chains allowed).
  - **This computer**: monitor and manage the local machine on any OS.
  - **Telnet**: a terminal for switches, routers and embedded boards.
  - **FTP / FTPS**: file management with explicit TLS.
- "Test connection" in the editor before saving.
- **Security**: passwords and passphrases are stored in the OS keychain (Keychain,
  Credential Manager/DPAPI, Secret Service), never in the workspace file. Host keys are
  checked against `~/.ssh/known_hosts` and Serverus's own file; new keys are confirmed by
  fingerprint and pinned, and changed keys show a warning.
- Keep-alives detect dead connections, and you can be notified when a server drops.

**Monitoring** (Linux, macOS and Windows, over SSH with nothing to install on the server, or
this computer)
- CPU (total, I/O wait, per core), memory and swap, load, uptime, process count.
- Every mounted file system, disk read/write throughput.
- Network throughput per interface and in total.
- **Temperatures** from hwmon and thermal zones, colored by their high and critical
  thresholds.
- Over SSH, macOS doesn't report I/O wait, single cores or temperatures without root;
  Windows has no load average or I/O wait, and gives temperatures only to administrators.
- Live charts of the last few minutes, and the CPU of each connected server in the
  sidebar.

**Dashboards**
- **Overview of every server** (Ctrl/Cmd+0): a summary in numbers, a tile per server
  with its status, CPU, memory and disk, what needs attention (failed connections,
  busy CPUs, full memory and disks, hot sensors), CPU and memory history of every server
  on one chart, and rankings by CPU, memory, disk space, temperature and traffic.
  "Connect all" connects the servers that are down.
- **Server overview**: system information, gauges, history charts (CPU and memory,
  network, temperatures per sensor, load average against the cores, disk activity),
  bars for cores, sensors, file systems and interfaces, a memory breakdown, and small
  versions of the processes, services and containers pages, plus connection details
  and the server's notes.
- Both are made of cards: **Customize** shows each card's actions, to make it small,
  half or full width, move it, or remove it, and **Add a card** picks from the cards not
  shown. **Reset** brings back the defaults. Layouts are saved in the workspace; the
  server overview's is shared by every server.

**Terminal**
- Tabs of xterm-256color shells with true color, bold/italic/underline, wide characters,
  the alternate screen (vim, htop), mouse-wheel scrollback, selection with copy,
  bracketed paste, resizing, and titles set by the shell.
- Ctrl+Shift+C / Ctrl+Shift+V (Cmd+C / Cmd+V on macOS), right-click to copy or paste,
  Shift+PageUp/PageDown to scroll.
- Insert saved snippets into the terminal from the toolbar.

**Files** (SFTP, FTP or local)
- Browse with breadcrumbs, back/up/home, filter, sorting, and hidden files on or off.
- Upload files or a whole folder with the picker, or by **dropping files and folders on
  the window**; download files or whole folders. Transfers run in the background (three
  at a time by default, set in Settings), with progress, speed and cancel in the
  Transfers panel. SFTP keeps many requests in flight, so transfers run at the speed of
  the network.
- Edit text files in place, create files and folders, rename, change permissions,
  delete, and copy paths. When the server refuses for lack of permission (files owned by
  root), Serverus offers to do it through sudo.

**Administration** (Linux, macOS and Windows)
- **Processes**: sortable, filterable, refreshed every 3 seconds; terminate, kill or
  send SIGHUP (on Windows, end).
- **Services** (systemd, launchd, Windows services): running/failed/stopped filters; start, stop, restart, reload,
  enable/disable at boot; logs and status.
- **Docker**: containers with state, ports and live CPU/memory; start, stop, restart,
  pause, remove; logs.
- **Power**: restart or shut down now, schedule a shutdown or restart (shown in the
  header until it happens) and cancel it. Servers are woken again with **Wake-on-LAN**;
  their MAC address is learned on the first SSH connection.
- **System**: package updates (apt, dnf, zypper, pacman, apk; Homebrew and Software Update
  on macOS; Windows Update's list, installed from Windows' Settings), the system log,
  users and who's signed in, the firewall (ufw, firewalld, Windows, and macOS's, which
  works by app rather than port), and scheduled jobs (cron and systemd timers, or Windows'
  scheduled tasks).
- **Drives**: see the disks plugged in, with their volumes, file systems and
  free space; mount, unmount and open them in Files, and eject a USB drive so it can be
  unplugged, without typing commands. Mount picks a folder by itself (udisks when it's
  there, `/mnt/<label>` otherwise), or mounts on a folder you choose. On Windows, volumes
  get a drive letter.
- Privileged actions run as root through sudo; when sudo wants a password, Serverus asks
  for it once and keeps it until you disconnect. On Windows, sign in as an administrator,
  or run Serverus as one to manage this computer.

**Appearance**
- Dark and light themes, or follow the system. The background tone (emerald, graphite,
  midnight, plum, black) and the accent color are chosen in Settings.

**Tunnels**
- Local port forwarding through any SSH server (`ssh -L`), opened by hand or
  automatically on connect, with live connection counts.

**Snippets**
- Saved commands: run on the current server and see the output, type into its terminal,
  or **run on several servers at once** and compare the results side by side.

**Interface**
- Start at login, straight into the tray. A tray icon opens the window, connects and
  disconnects servers, and quits; minimize to the tray, and on Windows and macOS keep
  running there when the window closes.
- Keyboard shortcuts (listed in Settings): search servers, add a server, settings, a
  new terminal tab, and Ctrl/⌘+1–8 to switch pages.
- Dark and light themes (or follow the system), a custom title bar, and a layout that
  adapts down to phone width (the server list becomes a drawer).

## Licenses

Inter and JetBrains Mono are under the SIL Open Font License (`assets/fonts`); the icons
are Lucide, under the ISC license (`assets/icons/LICENSE.txt`).

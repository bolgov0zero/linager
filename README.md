<div align="center">

<img src="web/public/icon-192.png" alt="Linager" width="96" height="96">

# Linager

**Open-source device management for Debian, Ubuntu and Windows.**
A desktop application, an iPhone client, a server and a lightweight agent on every host: live metrics, terminal, files, services, apt, firewall, Docker, a remote screen (RDP and the Assistant for Windows and Linux), a Console view for many sessions at once, and signed self-updates.

[![Release](https://img.shields.io/github/v/release/bolgov0zero/linager?style=flat-square&color=2f6fed)](https://github.com/bolgov0zero/linager/releases/latest)
[![License](https://img.shields.io/github/license/bolgov0zero/linager?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/bolgov0zero/linager?style=flat-square)](go.mod)
![Platforms](https://img.shields.io/badge/Debian%2012%20%7C%2013%20%C2%B7%20Ubuntu%2022.04%20%7C%2024.04%20%7C%2026.04%20%C2%B7%20Windows%20agent-444?style=flat-square)

**English** · [Русский](README.ru.md)

[**Website**](https://bolgov0zero.github.io/linager/) · [Screenshots](#screenshots) · [Features](#features) · [Install](#install) · [How it works](#how-it-works) · [Documentation](#documentation)

<br>

<img src="docs/screenshots/en/dashboard.png" alt="The Linager dashboard: devices as cards with a tree of folders" width="900">

</div>

## Why Linager

- **One binary, two roles.** `linager` is the server or the agent, picked at install time. No Docker, no Kubernetes, no cloud account. PostgreSQL runs locally next to the server.
- **A native application.** You manage devices from the Linager application for macOS, Windows and Linux (and an iPhone client). It connects to the server over TLS 1.3 and pins the certificate the way SSH pins a host key, so there is no web interface to expose, and no reverse proxy to run.
- **Agents connect out.** The agent dials the server over mutual TLS, so managed hosts need no open inbound port. Every message is signed.
- **Safe by design.** Network and firewall edits are applied with a 30-second rollback timer that lives **on the agent**, so a bad rule that cuts the connection undoes itself. Dangerous actions ask for confirmation, and everything an administrator does lands in an audit log.
- **Small footprint.** The server runs on Debian and Ubuntu (amd64), the agent also on arm64 (Raspberry Pi 4, 64-bit OS).
- **Linux and Windows together.** The Windows agent (10/11, Server 2016+) gives metrics, a terminal, services, users, Windows Update and a **remote desktop in the application**.
- **The screen of a host.** RDP for Windows (nothing to install, port 3389 stays closed) and the **Assistant**: the console of a Windows or Linux (GNOME on Wayland) computer, with the sign-in screen, the lock screen and UAC, with no new session and without pushing the person at the computer out. Everything opens in the **Console** view: the devices on the left, the sessions in tabs.
- **Russian and English**, the themes **Milk** (light) and **Graphite** (dark), the same in the desktop application and on the iPhone.

## Screenshots

The desktop application in the theme Milk (the light one); the screens are made on a test server with simulated hosts.

<table>
<tr>
<td width="50%"><img src="docs/screenshots/en/dashboard.png" alt="The dashboard: cards, a tree of folders, tags"><br><sub>The dashboard: cards, a tree of folders, tags</sub></td>
<td width="50%"><img src="docs/screenshots/en/dashboard-dark.png" alt="The same in Graphite, the dark theme"><br><sub>The same in Graphite, the dark theme</sub></td>
</tr>
<tr>
<td width="50%"><img src="docs/screenshots/en/console.png" alt="The Console: sessions of many devices in tabs"><br><sub>The Console: sessions of many devices in tabs</sub></td>
<td width="50%"><img src="docs/screenshots/en/web.png" alt="Web resources: pages only a device can reach"><br><sub>Web resources: pages only a device can reach</sub></td>
</tr>
<tr>
<td width="50%"><img src="docs/screenshots/en/server-overview.png" alt="A device page with the sections on the left"><br><sub>A device page with the sections on the left</sub></td>
<td width="50%"><img src="docs/screenshots/en/metrics.png" alt="Metrics: charts, events and reboots on the chart"><br><sub>Metrics: charts, events and reboots on the chart</sub></td>
</tr>
<tr>
<td width="50%"><img src="docs/screenshots/en/terminal.png" alt="The terminal through the agent"><br><sub>The terminal through the agent</sub></td>
<td width="50%"><img src="docs/screenshots/en/files.png" alt="Files: a folder tree and a table"><br><sub>Files: a folder tree and a table</sub></td>
</tr>
<tr>
<td width="50%"><img src="docs/screenshots/en/firewall.png" alt="The firewall: a draft with a 30 second rollback"><br><sub>The firewall: a draft with a 30 second rollback</sub></td>
<td width="50%"><img src="docs/screenshots/en/docker.png" alt="Docker: containers, images, compose projects"><br><sub>Docker: containers, images, compose projects</sub></td>
</tr>
<tr>
<td width="50%"><img src="docs/screenshots/en/windows-overview.png" alt="A Windows host in the same application"><br><sub>A Windows host in the same application</sub></td>
<td width="50%"><img src="docs/screenshots/en/add-server.png" alt="Adding a device: by a link, over SSH or a key"><br><sub>Adding a device: by a link, over SSH or a key</sub></td>
</tr>
<tr>
<td width="50%"><img src="docs/screenshots/en/settings-folders.png" alt="Settings: nested folders"><br><sub>Settings: nested folders</sub></td>
<td width="50%"><img src="docs/screenshots/en/settings-devices.png" alt="Settings: clients and their approval"><br><sub>Settings: clients and their approval</sub></td>
</tr>
</table>

## The iPhone application

A native client for iOS 26 (SwiftUI) with the same themes, the same Ubuntu font and the same icons as the desktop application. It shows the dashboard with a tree of folders, the Console (the terminal, RDP, the Assistant and web resources), a device page with the metrics, files, services, processes, Docker, logs, disk and updates, and it opens the key file of the desktop application with Face ID. It is installed without a signature (sideloading): the IPA comes with every release. Details: [docs/en/ios.md](docs/en/ios.md).

<p align="center">
<img src="docs/screenshots/en/ios-servers.png" alt="Devices" width="19%">
<img src="docs/screenshots/en/ios-menu.png" alt="The menu" width="19%">
<img src="docs/screenshots/en/ios-server.png" alt="A device page" width="19%">
<img src="docs/screenshots/en/ios-dark-terminal.png" alt="The terminal in Graphite" width="19%">
<img src="docs/screenshots/en/ios-web.png" alt="A web resource" width="19%">
</p>

<sub>The pictures of the iPhone application are the screens of the design mockup ([docs/design/ios/](docs/design/ios/index.html)); the pictures of the remote screens (the Assistant and RDP) are drawn.</sub>

## Features

| | |
|---|---|
| **Dashboard** | Compact cards or rows, a Linux or Windows badge, a tree of folders, tags, filters, search by name or IP. CPU, RAM, disk, network, uptime, pending updates, reboot needed, failed services at a glance. The view switch, "Add device" and the settings live in the top bar; on a device page the same bar carries its name, state, note, reboot and delete. |
| **Folders and tags** | A device lies in one folder and the folders nest up to 8 levels; tags colour and group devices across folders. Access can be given by a device, a folder or a tag (Settings → Folders, Tags). |
| **Console** | The third view of the dashboard: a list of devices by folder on the left (a switch decides what a click opens: Terminal, RDP or Assistant), the live sessions in tabs on top, the state is remembered. Floating windows (terminals, Files, Dispatcher) stay on top and are listed in the side list. Many devices in one window. |
| **Assistant** | The screen of a computer and its control: the mouse, the keys, the text clipboard, a choice of monitor. **Windows** (Home too): the console or the session of another user, the lock screen, sign-in and UAC, Ctrl+Alt+Del. **Linux** (GNOME on Wayland): the desktop, and below the compositor the GDM sign-in screen, the lock screen and X11. No new session and no question to the person at the computer; every opening goes to the audit log. The picture is set in the "Management" tab: presets, colours, frame rate, traffic limit. |
| **RDP** | A Windows remote desktop in a tab or in a floating window. The client is part of the application (WebAssembly), nothing to install, port 3389 stays closed: the connection goes through the agent. Clipboard both ways, the resolution follows the window, Ctrl+Alt+Del; on a Mac Cmd works as Ctrl. You sign in with a Windows account, the password is not stored. |
| **Dispatcher** | Processes and services in a floating window like the Task Manager, for Windows and Linux: search, sorting, end or force end, start, restart, stop. It opens from a button on the bar of any connection, next to **Files**. |
| **Resources** | A web interface that only a device can reach (Grafana on `127.0.0.1`, a router of the office) opens in a tab of the Console through the Linager server and the agent, with nothing opened on the network. The certificate of an https resource is pinned or verified, operators get resources one by one, and a key of your vault fills the login form. Details: [docs/en/web.md](docs/en/web.md). Besides pages there is the **TCP port**: a port of a device or of a host behind it is opened on your computer for your own program. |
| **Keys** | A personal encrypted file of logins and passwords (Argon2id, AES-256-GCM), made and opened in the application and never stored on the server. Fills the RDP form and the login form of a web resource, and types into the sign-in screen and UAC of the Assistant. Details: [docs/en/keys.md](docs/en/keys.md). |
| **Windows** | An agent for Windows 10/11 and Server 2016+ (MSI, a service): metrics, a PowerShell terminal, **RDP** and the **Assistant** (nothing to install), services, processes, event logs, files, disk, users and sessions, Windows Update, network settings with a rollback. Installed by one PowerShell command from a link. Details: [docs/en/windows.md](docs/en/windows.md). |
| **Metrics** | Live values every 5 seconds and history up to 360 days, charts for CPU, RAM, disk and network, events and reboots on the chart, CSV export, synchronized hover across charts. |
| **Terminal** | A terminal on the host through the agent: floating windows, shared snippets, a command that runs by itself when a terminal opens, start the shell as another user. |
| **Files** | An explorer with a folder tree, multiple selection, copy, move, zip, `chmod` and `chown`, and an editor with syntax highlighting (CodeMirror 6). |
| **Updates (apt)** | Check and install everything or security updates only, per-package status and progress, console output on demand. A closed tab does not interrupt the installation. Single packages can be ignored: they stay in the list but are left out of the counters. |
| **Services and processes** | systemd services (start, stop, restart, autostart), top processes, a live journal. |
| **Network and firewall** | Interfaces, DNS, routes (ifupdown; netplan is view-only) and nftables with address lists, a port overview and a log. Edits pile up in a draft and are applied with an automatic 30-second rollback. |
| **Security** | SSH overview for 7 days, password-guessing attempts, `authorized_keys` audit, fail2ban install and management, ending remote sessions, local accounts of a host. |
| **Docker** | Containers, images, logs, start and stop, "check for newer images", update an image or a whole compose project with a rollback, **edit a container** (name, image, restart policy, command, ports, volumes, variables, limits; what can change in place does, the rest recreates the container with a rollback on failure), ignore updates of single containers. |
| **Disk** | Partitions, a fill-up forecast, what takes the space, safe cleanup (journal, apt cache, unused images, old kernels). |
| **Roles and sign-in** | Administrator, operator (chosen devices, folders, tags, modules and web resources) and auditor (read-only). Password with 2FA (TOTP, recovery codes). A session ends 30 days after the sign-in, and an open terminal or desktop ends with the session that opened it. |
| **Clients** | The applications that sign in to the server are listed with their versions and last address; a new client can wait for an administrator's approval before it works. Details: [docs/en/devices.md](docs/en/devices.md). |
| **Server access control** | A white or black list of the addresses that may connect to the application port, by address, network and DDNS name, and a journal of the connections. |
| **Adding devices** | Three ways: confirm a key shown by the installer, an **install link** (one command on the new host, for Linux and for Windows, the signed release comes from your server, one click or none to approve), or an **install over SSH** from the application (checks, stages, output, rollback on failure). |
| **Self-update** | Signed releases (minisign), a database backup before the update, automatic rollback, staged rollout to agents; the application updates itself from the same signed releases. |
| **iPhone** | A native client for iOS 26 (SwiftUI): the dashboard with a tree of folders, the Console (terminal, RDP, the Assistant, web resources), a device page (overview, metrics, files, services, processes, Docker, logs, disk, updates), the key file and Face ID. Installed without a signature (sideloading). Details: [docs/en/ios.md](docs/en/ios.md). |

Details per module: [docs/en/modules.md](docs/en/modules.md). History of changes: [CHANGELOG.md](CHANGELOG.md).

## Install

**1. The server.** On a clean Debian or Ubuntu server, as root:

```bash
curl -fsSL https://raw.githubusercontent.com/bolgov0zero/linager/main/install.sh | sh
```

The wizard asks **Server** or **Device**, then sets up PostgreSQL, the keys, the administrator account and a systemd service. It shows the address and the port of the application and the **fingerprint of the certificate**. When it ends, the **Linager menu** opens (press Enter): the state of the host and numbered actions, the same as typing `linager` ([docs/en/menu.md](docs/en/menu.md)). Prefer to look first? Download, verify and run it yourself: [docs/en/install.md](docs/en/install.md).

**2. The application.** Download it from the [releases](https://github.com/bolgov0zero/linager/releases): macOS (Apple Silicon), Windows 10/11 x64 (an installer or a portable archive) or Linux x64. Enter the address and the port, compare the fingerprint with the one the installer showed, confirm and sign in. How to open an unsigned build and what each system needs: [docs/en/app.md](docs/en/app.md).

**3. Managed hosts** ("Add device" in the application), three ways:

- **Confirm a key.** Run the same command on the host, pick **Device**, enter the server address. The agent shows a key and a check code; confirm it in the application and the agent receives its certificate.
- **Install by a link.** The application makes a link (lifetime, number of devices, optional networks and folder) and shows a command for the new host. For Linux it runs as root, with no `sudo` and no `curl` needed:

  ```bash
  wget -nv -O- --no-check-certificate --pinnedpubkey 'sha256//…' 'https://server.example.com:9443/v1/join/lk_…' | sh
  ```

  The agent comes from the cached, signed release of **your server** (no GitHub), the key of the server is pinned in the command, and the host appears in the application for one click, or at once when the link approves itself. The name is taken from the agent. For Windows the "Linux / Windows" switch shows a PowerShell command (as administrator): it downloads the MSI from your server, checks it against the signed release and starts the service.
- **Install over SSH.** Enter the address, login and password (or a key) of the new host: the application shows its host key, checks the system, the rights (asks for the `sudo` password when needed) and whether the host can reach the server, installs the agent, shows the stages and the output, and rolls the host back if the agent does not connect. Passwords live only in memory.

After either install the Linager menu opens on the new host. Details and the security notes: [docs/en/install.md](docs/en/install.md).

| | Server | Agent | Application |
|---|---|---|---|
| Debian 12, 13 · Ubuntu 22.04, 24.04, 26.04 | amd64 | amd64, arm64 | |
| Windows 10 / 11, Server 2016+ | — | amd64 (MSI), see [docs/en/windows.md](docs/en/windows.md); no firewall, security or Docker | x64 |
| macOS | — | arm64 (macOS 14+), see [docs/en/macos.md](docs/en/macos.md); no firewall, network, users or Docker | Apple Silicon |
| Linux desktop | — | — | x64 (WebKitGTK 6.0) |
| iOS 26 | — | — | iPhone, see [docs/en/ios.md](docs/en/ios.md) |
| Init system | systemd | systemd (Windows: service, macOS: launchd) | |

The Assistant for Linux needs GNOME on Wayland (the Ubuntu Desktop default) and somebody signed in at the screen or the sign-in screen showing; the Assistant for Windows works on Windows 10/11 and Server, Home included; RDP needs Pro, Enterprise or Server.

## Server access

The application port is a direct TLS connection: open it only to the networks you use. In the application, Settings → **Server access**, pick a **white list** (whatever is not listed is refused) or a **black list** (whatever is not listed is allowed), by address, network or DDNS name. The port is direct, so the address a client names for itself (`X-Forwarded-For` and the like) is dropped and the real address of the connection is judged. The application refuses any setting that would lock you out, and the journal of the connections records sign-ins and refused requests. Locked yourself out anyway? Run `sudo linager access reset` on the server: the restriction goes off, the lists stay. Details: [docs/en/access.md](docs/en/access.md).

## How it works

```mermaid
flowchart LR
    APP["Linager application<br/>(macOS, Windows, Linux, iPhone)"] -->|"TLS 1.3, pinned certificate"| SRV
    subgraph SRV["Linager server"]
      S["Application port + API"]
      D[("PostgreSQL<br/>localhost only")]
      S --- D
    end
    A1["Agent: web-01"] -->|"mTLS, signed messages<br/>(outbound)"| SRV
    A2["Agent: db-01"] -->|mTLS| SRV
    A3["Agent: Raspberry Pi"] -->|mTLS| SRV
```

- The **server** keeps the data in a local PostgreSQL and serves the API to the application on the **application port**. The **agent port** is for agents only. Both are set at install time and can be changed in the application ([docs/en/connection.md](docs/en/connection.md)).
- The **agent** opens an outgoing WSS connection with a certificate issued at pairing, pins the server fingerprint and reconnects by itself. Modules (terminal, files, network and others) can be switched off in `/etc/linager/agent.yaml`.
- Pairing shows a short check code on both sides, so a man-in-the-middle cannot slip in.

## Security

- mTLS between the server and agents; signed messages; the server fingerprint is pinned by the agent and by the application.
- Passwords hashed with Argon2id, optional mandatory 2FA, recovery codes, login rate limits; a session ends after 30 days at the latest, and open terminals and desktops end with their session.
- Dangerous actions need an explicit confirmation on the server; the agent refuses them without it.
- Network and firewall changes roll back on their own unless you confirm them within 30 seconds.
- An audit log of every administrator action, with the address of the connection.
- Releases are signed with minisign, the public key is embedded in the binary; a database copy is made before every update.
- Secrets have permissions 600 (and a key that comes back from a backup with open permissions is closed at start); the service runs as an unprivileged user with systemd sandboxing.

Details and known limits: [docs/en/security.md](docs/en/security.md). To report a vulnerability, see [SECURITY.md](SECURITY.md).

## Documentation

| Topic | English | Русский |
|---|---|---|
| Installation | [install](docs/en/install.md) | [установка](docs/ru/install.md) |
| The application (macOS, Windows, Linux) | [app](docs/en/app.md) | [приложение](docs/ru/app.md) |
| The iPhone application | [ios](docs/en/ios.md) | [iPhone](docs/ru/ios.md) |
| The Android application | [android](docs/en/android.md) | [Android](docs/ru/android.md) |
| Server access | [access](docs/en/access.md) | [доступ к серверу](docs/ru/access.md) |
| Agent and application ports | [connection](docs/en/connection.md) | [подключение](docs/ru/connection.md) |
| Clients | [clients](docs/en/devices.md) | [устройства](docs/ru/devices.md) |
| Agent modules and configuration | [modules](docs/en/modules.md) | [модули](docs/ru/modules.md) |
| Updates, backups, rollback | [updates](docs/en/updates.md) | [обновления](docs/ru/updates.md) |
| Terminal menu (`linager`) | [menu](docs/en/menu.md) | [меню](docs/ru/menu.md) |
| The Console view | [console](docs/en/console.md) | [консоль](docs/ru/console.md) |
| Resources | [web](docs/en/web.md) | [ресурсы](docs/ru/web.md) |
| Keys (a personal encrypted file of logins and passwords) | [keys](docs/en/keys.md) | [ключи](docs/ru/keys.md) |
| Windows agent | [windows](docs/en/windows.md) | [windows](docs/ru/windows.md) |
| macOS agent | [macos](docs/en/macos.md) | [macos](docs/ru/macos.md) |
| Security | [security](docs/en/security.md) | [безопасность](docs/ru/security.md) |
| Architecture | [architecture](docs/en/architecture.md) | [архитектура](docs/architecture.md) |

The documentation is also published as a site: <https://bolgov0zero.github.io/linager/>. The design of the application and its mockups are in [docs/design/](docs/design/).

## Development

```bash
make build                  # the linux/amd64 and linux/arm64 binaries of the server and the agent
make build VP9=1 ARCHES=amd64  # the same with the VP9 encoder of the Assistant (on Linux, needs libvpx-dev), as the releases are built
make test                   # go vet + tests (set LINAGER_TEST_DSN for the PostgreSQL end-to-end tests)
make -C app test            # the tests of the application: its interface and its Go packages
make -C app run             # the window of the application (Go, Node.js; macOS: Xcode Command Line Tools)
make ios-test               # the tests of the iPhone client (on a Mac)
```

Go, a single `linager` binary (`server`, `agent`, `install`, `update`, `backup`, `restore`, `access`), PostgreSQL. The application (`app/`, Wails v3 and Svelte 5) is a separate Go module, so the server and the agent carry no web view. Issues and pull requests are welcome.

## License

[Apache-2.0](LICENSE). The Ubuntu fonts are under the Ubuntu Font Licence 1.0 ([app/frontend/public/fonts/UFL.txt](app/frontend/public/fonts/UFL.txt)).

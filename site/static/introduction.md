# Introduction

Linager is an open-source system for managing Debian, Ubuntu and Windows devices: a desktop application, an iPhone client, a server and lightweight agents on the managed hosts.

## What you get

- Live metrics every 5 seconds and history up to 360 days.
- A terminal, a file manager, systemd services, processes and logs.
- apt updates, network and firewall editing with an automatic rollback, Docker.
- A Windows agent: the same device page with RDP and the Assistant in the application, services, users and Windows Update.
- The **Assistant**: the screen of a Windows or Linux (GNOME on Wayland) computer and its control in the application, with no new session; a Dispatcher for processes and services.
- The **Console** view of the dashboard: a list of devices and live sessions in tabs (terminal, RDP, Assistant), see [the Console view](console).
- **Web resources**: a web interface that only a device can reach (Grafana on `127.0.0.1`, the router of an office) opens in a tab through the device and its agent, with no port opened, see [Web resources](web).
- **Keys**: a personal encrypted file of logins and passwords that never leaves your computer and fills RDP, web forms and the sign-in screen of the Assistant, see [Keys](keys).
- Folders (nested up to 8 levels), colour tags and access by a device, a folder or a tag; the themes Milk and Graphite.
- Editing a Docker container, ignoring single package or container updates.
- A native **iPhone** client (SwiftUI, iOS 26): the dashboard, the Console, a device page, the terminal, RDP, the Assistant and web resources, see [the iPhone application](ios).
- Clients: every application that signs in is listed, and a new one can wait for an administrator's approval, see [Clients](devices).
- Roles, 2FA and an audit log of every administrator action.
- Access control for the server: a white or black list by real client address and DDNS name, and a journal of the connections.

::: tip One binary
The same `linager` binary is the server or the agent. You pick the role during installation.
:::

## How it fits together

The server keeps its data in a local PostgreSQL and serves the application over a direct TLS 1.3 connection with a pinned certificate. Each agent opens an outgoing mutual-TLS connection to the server, so managed hosts need no open inbound port. Network and firewall changes are applied with a 30-second rollback timer that lives on the agent.

### Supported platforms

| System | Server | Agent |
|---|---|---|
| Debian 12, 13 | amd64 | amd64, arm64 |
| Ubuntu 22.04, 24.04, 26.04 | amd64 | amd64, arm64 |
| Windows 10 / 11, Server 2016+ | n/a | amd64 (MSI) |

The agent also runs on a Raspberry Pi 4 with a 64-bit OS. The Windows agent is described in [Windows agent](windows). The Assistant for Linux needs GNOME on Wayland ([Agent modules](modules)).

## Where to go next

Start with [Installation](install): the server first, then [the application](app) on your computer. Add your first device in one of three ways ("Add device" in the application): run the same installer on it, choose **Device**, and confirm the check code; or make an **install link** and run one command on the new host; or let the application install the agent **over SSH**. When an install ends, the Linager menu opens by itself ([the terminal menu](menu)). To restrict who may connect to the server, read [Server access](access).

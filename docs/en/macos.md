# macOS agent

The agent runs on a Mac with Apple silicon and macOS 14 or newer and connects to the Linager server like the Linux agent. **The server stays on Linux.** The macOS agent has only what maps onto macOS without workarounds.

## What works

| Tab | What it does on a Mac |
|---|---|
| Metrics | processor, memory (the "Memory Used" of Activity Monitor), swap, volumes, network interfaces and rates, load average, uptime. |
| Terminal | `zsh` as **root**, like a root shell on Linux. No terminal as another account (`sudo -u name -i` inside). Everything goes to the audit log. |
| Assistant | the screen and the control of the session of the person at the Mac, see below. |
| Services | `launchd` jobs of the system domain: start, stop (unload), restart, enable, disable. The agent, SSH, Tailscale and every `com.apple.*` job ask for a confirmation. A failed service is a daemon of a program (in `/Library/LaunchDaemons`) that is not running and ended with an error. The system's own jobs are protected by SIP: macOS refuses to stop them. |
| Processes | the list of `ps`, end and force end. |
| Logs | the unified log of macOS: the last lines of 5 minutes, then live. The "service" field filters by a program name or a subsystem, "Kernel" shows the kernel, priority 3 and below errors only. |
| Files | the file manager, starting in `/Users`. System folders cannot be renamed, deleted or replaced. |
| Disks | the start disk (shown as `/`) and the volumes of `/Volumes`; a view of what takes the space. Nothing is cleaned on a Mac. |
| Updates | the list of Software Update. **Read only**: on Apple silicon installing needs the password of the owner of the disk and is done at the Mac. |
| Web resources | a Mac can be an intermediary, like a Linux agent. |
| Reboot | `shutdown -r now`, with a confirmation. |

A Mac has no firewall, network, security, users, Docker or virtual machine tabs: the applications do not show them.

## Installation

In the application open "Add device" → "By link", create a link, switch to **macOS** and copy the command. Paste it into Terminal on the Mac:

```bash
curl -fsS --insecure --pinnedpubkey 'sha256//...' 'https://server:port/v1/join/link/macos' | sudo sh
```

`sudo` asks for your password. The permissions window opens after the installation (below). The command checks the key of the server, downloads the agent from it, compares it with the signed release, pairs the Mac and installs the service. To read the script first, run the same command without `| sudo sh`.

What appears on the Mac:

| What | Where |
|---|---|
| program | `/usr/local/bin/linager` |
| service | `/Library/LaunchDaemons/app.linager.agent.plist` |
| configuration | `/Library/Application Support/Linager/agent.yaml` |
| keys and state | `/Library/Application Support/Linager/agent` (root only) |
| log | `/Library/Logs/Linager/agent.log` (rotated by the system) |

Modules are switched off in `agent.yaml`, as on Linux. After a change:

```bash
sudo launchctl kickstart -k system/app.linager.agent
```

### Permissions of macOS

**The permissions window.** After the installation a window opens on the screen of the signed-in person with three rows and "Open settings" buttons: they lead to the right pane and put `linager` into its list, so there is only a switch to turn. The marks appear by themselves; the check button ("Done") becomes active when screen recording and accessibility are on. If nobody was signed in during the installation, the window appears at the next sign-in. It also opens when an operator connects to the screen and the permissions are missing. The language and the theme (light "Milk" or dark "Graphite") follow the Mac; the Ubuntu font is part of the agent (licence in `agent/macfonts/UFL.txt`).

Open the window again and see the state:

```bash
linager agent permissions
```

Check only, without the window (exit status 1 when screen recording or accessibility is missing):

```bash
linager agent permissions --check
```

The signed-in person needs no `sudo`; over SSH under another account use `sudo`. Somebody has to be signed in at the Mac itself.

Only the person at the Mac can give the permissions: System Settings → Privacy & Security. If `linager` is not in a list, add `/usr/local/bin/linager` with "+" (Cmd+Shift+G in the file dialog takes a path).

| Permission | What for |
|---|---|
| Screen & System Audio Recording | show the screen in the Assistant |
| Accessibility | press the mouse and the keys; without it the Assistant only shows the screen |
| Full Disk Access | open Documents, Desktop, Downloads and the other protected folders in files and the disk view; without it not even root reads them |

macOS 15 and newer asks about screen recording again from time to time; the answer is given at the Mac.

**Signature.** The agent of a release is signed with the project's own (self-signed) certificate. It does not make macOS trust the program, but it gives every version the same identity, so the permissions should survive updates. A file built on the spot with `make build-macos` has only a local (ad-hoc) signature: after it is replaced by a released version the permissions have to be given once more.

Switching the permissions on usually needs an administrator password.

## Assistant
It shows the session of the person at the Mac. The service starts a helper in that session with the rights of that person; the picture is taken with ScreenCaptureKit, the input goes as Quartz events.

- The sign-in screen (nobody signed in) is not shown.
- The picture is in points: on a Retina display it is half the physical pixels per side.
- Keys are carried by their place: Command is the Windows key of your keyboard, or your Command when you sit at a Mac. Alt is Option.
- The clipboard (text) works both ways.
- A file can be dropped on the picture: it goes into "Desktop", "Documents" or "Downloads" of the person at the Mac (the window with three folders, as on Windows; see [windows.md](windows.md)). macOS may ask to allow the agent into the Desktop and Documents folders.
- No typing of a password from "Keys" on the sign-in screen and no Ctrl+Alt+Del.
- The person at the Mac is not asked for consent, as on Windows; macOS itself shows the screen recording mark in the menu bar.
- The display does not sleep during a session (`caffeinate`).

## Update and rollback
From the application, like a Linux agent: the signed `linager-agent_macos_arm64` of the release replaces the program, the previous one is kept. A one-shot `launchd` job (`app.linager.agent.rollback`) puts the previous version back when the new one does not connect in time. At the Mac itself:

```bash
sudo linager agent update
```

Installing again on a paired Mac is refused: remove the agent first (below).

## Removal
From the application (delete with removal of the agent) or at the Mac:

```bash
sudo linager agent uninstall --purge
```

The program `/usr/local/bin/linager` stays; remove it with `sudo rm /usr/local/bin/linager`.

## Installing without a release on the server
An agent file built on a Mac can be installed directly (approved by the key, as usual):

```bash
sudo ./linager-agent_macos_arm64 agent install --server host:port
```

It shows the fingerprint of the server and asks whether to trust it; with `--fingerprint SHA256:...` it does not ask.

## Other
- The command `linager` without arguments in the terminal of a Mac opens the menu of the agent: the state of the launchd job, the installation, the update, "Restart" (the job is loaded again) and the log `/Library/Logs/Linager/agent.log`. There is no server on a Mac, so it is not offered.
- If the agent does not come up after an update and the log of launchd (`log show --last 20m --predicate 'process == "launchd"'`) says "Unable to get updated LWCR", load the job again: `sudo launchctl bootout system/app.linager.agent`, then `sudo launchctl bootstrap system /Library/LaunchDaemons/app.linager.agent.plist` (the item "Restart" of the menu does the same). Since 1.19.2 the agent does this by itself when it updates.
- A sleeping Mac is shown as offline. For a server such as a Mac mini switch sleep off: System Settings → Energy.
- There is no install over SSH for a Mac, only by link.
- macOS may not tell a program the real MAC addresses of the interfaces: the field is empty then.

## Building
The agent is built on a Mac only (it needs cgo):

The VP9 encoder needs a library: `brew install libvpx` (it is linked into the agent).

```bash
make build-macos
```

In a release this is the `macos` job of `release.yml`; it signs the agent (`packaging/macos-sign.sh`) and fails without the certificate in the secrets.

### The signing certificate (once)
The owner of the repository runs on their Mac:

```bash
sh packaging/macos-signing-setup.sh
```

The script makes a certificate for 20 years, tries a signature, keeps a copy in `~/.linager-signing` (readable by you only) and writes the secrets `MACOS_SIGN_P12` and `MACOS_SIGN_PASSWORD` into the repository. **Keep the copy:** with another certificate the permissions must be given again on every Mac.

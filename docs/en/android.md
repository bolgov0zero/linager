# Android application

A client for Android that repeats the iOS application ([ios.md](ios.md), mockup `docs/design/ios/`). It connects to a Linager server, shows live data, opens a terminal, the Assistant, Remote Desktop (RDP) and web resources, takes logins from your keys, and manages the devices and the Linager server itself. Since version 1.14.0 the APK (`linager-android.apk`) comes with the releases (see "Installing" and "Signing").

## What is there

- **Connection**: the address and the application port, the fingerprint of the certificate, its pinning. The application accepts no other certificate. The connection uses Conscrypt, bundled with the application, with the hybrid post-quantum key exchange (X25519MLKEM768); the certificate of the server it is shown is the ECDSA one, as on the iPhone.
- **Sign-in**: login and password, a 2FA or a backup code, waiting for the approval of the client ([devices.md](devices.md)), sign-out and "Forget the server".
- **Devices and Console**: cards, folders, filters, search, web resources, the badges of agent updates (for an administrator). In the Console a web resource has its name alone, without the address and the device. A swipe to the left picks a record: open it, add it to the favorites or take it out, go to its page, copy the address or the name, and in Devices an administrator can restart it.
- **The page of a device**: "Overview" (load, disks, the network over the last hour, the system, "needs attention", web resources, tags, the note) and the sections of management, see below.
- Refresh on the events of the server and by pulling down; without a connection the last data stays, marked as such.
- **Terminal**, **Assistant**, **RDP**, **web resources**, **keys** and the sections of the **administrator**: see below.
- The "Milk" and "Graphite" themes, Russian and English, the side menu at the right, swipes, the Android "Back".

## What is missing compared with the iPhone

"Check for updates" of the application itself: a new APK is downloaded from the release by hand. "Background work" on Android uses no location: the process is held by a service with a permanent notification (see "Terminal" and "DDNS").

## Management of a device

The sections are those of the iPhone and open from the side menu on the page of a device. Shown are the ones the agent of the device has and the account has the right to.

- **Metrics**: processor, memory, network and disks over an hour, a day, 7 and 30 days, averages and peaks, events. The chart is the one of the iPhone, and the same one stands on the overview: holding or drawing a finger along it brings up the time and the values, a tap leaves them until the next tap.
- **Services and processes**: start, stop, restart, autostart; ending processes (TERM and KILL). Dangerous actions ask again.
- **Journals** (Linux): the stream of journalctl, narrowed by unit, priority and the kernel.
- **Updates**: checking and installing with apt, package by package; on Windows, Windows Update.
- **Files**: folders, search, hidden files, an editor of texts up to 1 MB (syntax highlighting and a "Wrap lines" button, see below), creating, renaming, moving and copying, deleting, permissions and the owner, uploading from the phone (files, photos and video), opening, "Share" and "Save to the phone". Zip archives: in the action panel (the "more" menu) "Compress to zip" and, for a zip file, "Extract": "Here" or "To “name”" (see [app.md](app.md)).
- **Disk**: file systems, the forecast of filling up, cleanup.
- **Docker**: containers and images, updating images, logs, pulling and removing.
- **Virtual machines** (a Proxmox or Hyper-V host) and **Server health** (Settings, administrators): as on the iPhone.
- **Network** and **firewall**: changes go into a draft, an apply is confirmed within 30 seconds, or the agent returns what was (the agent does the rollback, no connection with the phone is needed for it).
- **Security** (Linux): the checks of SSH, fail2ban with its bans and settings, sign-ins, keys.
- **Users**: the accounts of Linux and Windows, sessions.
- **Management** (Windows): Remote Desktop, Ctrl+Alt+Del for the Assistant, sessions.
- **Restart**: confirmed with a fingerprint or a face, and without them or by choice with the name of the device typed (before Android 11 always with the name).

Picking a record with a swipe to the left and the panel of actions at the bottom work as on the iPhone; in files and updates several can be picked.

Differences from the iPhone:

- A file is not shown inside the application: it is handed to an application of the phone that can open it. The copy lies in the cache of the application and is erased at the next start.
- With the lock on, the application is not closed while the file picker of the system is open; it closes after two minutes away.
- Android cuts the connections of an application in the background: the journal is opened anew on the way back, and the upload of a large file may break. An installation of updates goes on at the device, the page picks it up again.

**The file editor.** Syntax highlighting by the name of the file: shell, nginx, Dockerfile, YAML, JSON, TOML, ini and other settings, PHP, HTML, XML, CSS, JavaScript, TypeScript, Python, SQL, Markdown. It marks comments, strings, numbers, keywords and keys; it does not parse the language. Files longer than 100,000 characters are shown without highlighting. The "Wrap lines" button at the bottom is on by default; with it off long lines scroll sideways; the choice is remembered. The rules are the same as on the iPhone.

## Terminal

Opens from the Console (the "Terminal" mode and favorites) and by the button on the page of a device. As on the iPhone: a head with the device and the account, the choice of the user, copying by a long press and pasting, copying on the request of a program (OSC 52), the size of the letters by a pinch (6–22), a double tap of two fingers brings back 13, "Connection closed" with reconnecting. Links in the output are not opened. "Back" puts the keyboard away, and with the keyboard away minimizes the terminal: a chance gesture ends no session.

**The extra keyboard** repeats iOS (`docs/design/ios/keyboard.md`): a bar of 46 points over the system keyboard with three blocks of four keys and the buttons "all keys" and "hide", the full set in the place of the keyboard and as tall. Ctrl, Alt and Shift hold until the next key, one typed on the system keyboard included. Arrows and the deleting keys repeat while held. The blocks are kept by the server in the account (`api/keyboard`), so they are the same on the iPhone and on Android. The last copy stays on the phone, so the bar is right without a connection too.

**Settings → Keyboard**, as on the iPhone: the three places of the bar, one's own blocks and the presets, a tap puts a block on the chosen place, a preset can be copied, one's own block has an editor (a name of up to 24 characters, 4 keys of the catalog), deleting and returning to the default set with a confirmation. No more than 40 blocks of one's own.

**Snippets** are a button in the head of the terminal: a tap types the command with Enter, a swipe to the left only types it. The server writes the run into the audit log.

The colour of the bar is the one of the iPhone and may not match an Android keyboard.

**Minimized connections.** The "Minimize" button (in the head of a terminal and of a web resource, on the panel of the Assistant and of RDP) puts a connection into a round button at the lower right corner; a tap on it opens the list, a tap on a row brings the terminal back with what was on it, a swipe to the left closes it. There is one terminal, one Assistant and one RDP for a device and one page for a web resource: opening it again brings the minimized one back. The "drop" animation of iOS is a button that turns red here.

**In the background** Android cuts the connections of an application within tens of seconds, so while terminals, sessions of the Assistant or of RDP or web resources are open a service runs with the notification "Open connections: N" (no names of devices: it is seen on a locked phone). The notification goes with the last session. Swiping the application out of the recent ones closes the sessions. A hard battery saver of some phones may still cut the connection.

**Background work** (Settings → "Sessions" → "Background work") is one switch for the connections and for DDNS, on by default. The window shows the state ("On", "Off", "Permission needed": on Android 13 and later the permission for notifications is missing and the service is not seen), two tiles ("Connections: N open" and "DDNS: on") and a few words: no location is needed, the notification names no devices, the battery is used more. The service runs while connections are open or DDNS is on and set up; with the switch off it is off for both.

## DDNS

Settings → "Application" → "DDNS" (and in the side menu). The phone tells DuckDNS its current address, so the name `name.duckdns.org` that is in the list of "Access to the server" (see [access.md](access.md)) always points to it. It looks as on the iPhone ([ios.md](ios.md), the mockup `docs/design/ios/ddns.html`, variant A).

- **Update the address**: the master switch. When it is off nothing is sent and the rest is hidden.
- **The card**: the state ("Working", "Error", "Not set up", "Waiting for an update"), the current address in large type (IPv4, or IPv6 when there is none) and the name with a copy button.
- **Recent updates**: four lines (time, address, cause, a dot where the address changed). The causes: at start, manual, network change, in the background.
- **DuckDNS account**: the name (the whole `name.duckdns.org` may be pasted: the rest is dropped, case does not matter) and the token (hidden, the eye shows it). DuckDNS has no sign-in for applications; the token is taken on duckdns.org. The token lies in the store encrypted with a Keystore key and is never shown or written elsewhere.
- **The bar below**: "N min ago" and "Updated · time" with a round button "Update now".
- **Background work**: a row with the state is shown only when the background is not as it should be (off, or no permission for notifications).

When it updates: at every opening of the application, by the button, when the network changes (after two seconds) and every five minutes while the process lives (with "Background work" on, the service holds it). Calls that nobody asked for are at least 20 seconds apart. The history gets a line for a start and for a press always, and for a network change or the timer only when the address changed; the time of the last update moves with every good call. The call goes straight to `https://www.duckdns.org/update` (system trust), not through the Linager server, with `verbose=true`; DuckDNS detects IPv4 by itself, the application sends no IPv6. "KO" is shown as "The token or the name was not accepted", no connection as "Cannot reach DuckDNS" (a short loss of the network does not turn a page that worked red, except at the button).

Mind CGNAT: a mobile carrier shares one address among many, so a list that holds such an address lets in everyone behind it (the password sign-in remains), and the phone may reach DuckDNS and your server from different addresses.

## Assistant

The screen of the computer on the whole screen of the phone, as on the iPhone ([ios.md](ios.md)). Opens from the Console (the "Assistant" mode and favorites), by the tile on the page of a device and from a Windows session in "Management". Offered for Windows and for Linux with a graphical console. On connecting the phone turns sideways and the system bars are hidden.

- **A file to the computer**, as on the iPhone ([ios.md](ios.md)): a button with an arrow up on the panel of the Assistant, files picked in the system window, a sheet with the three folders of the person signed in to the session. The same: the arrow-up button in the head of the terminal sends files into the folder the shell is in now ([modules.md](modules.md)).
- **The way of the picture and its quality** are in "Settings" → "Assistant", as on the iPhone: tiles or VP9 (the decoder of the system), one setting per account ([windows.md](windows.md)).
- **The panel**: close, minimize, keyboard, keys (Ctrl+Alt+Del, Win, Alt+Tab, task manager, Esc, copy and paste), mouse, zoom, clipboard, monitor, statistics (in the zoom menu), and on a sign-in screen "type on the sign-in screen". It folds into a round button that can be dragged. The panel is smaller than on the iPhone (buttons of 36 points instead of 44).
- **Touches**: a tap is a left click; a long press or a tap of two fingers a right one; a double tap held and moved drags with the button down; two fingers are the wheel; a pinch zooms; three fingers move a picture that does not fit. The modes "direct touch", "touchpad" and "selection".
- **Keyboard**: the one of the system and the same extra bar as in the terminal (with Win). Latin letters and digits go as keys of the US layout, the rest through the clipboard of the computer and Ctrl+V. Keyboards attached to the phone work too.
- The session connects again by itself after a sign-in on the computer and when the connection is lost for a short while. While it is not looked at (minimized, locked, the application in the background) the picture is paused.
- **Quick Support**: its [computers](quicksupport.md) stand as the first group in the "Assistant" and "Favorites" modes, and the button of the menu carries the "QS" mark. Until the person at the computer allows it, the screen says it is waiting.

Differences from the iPhone:

- Choosing the zoom that is already marked in the menu takes away what a pinch has set.
- On some phones a gesture of three fingers takes a screenshot; the picture cannot be moved with it then.

## RDP

The Remote Desktop of Windows, as on the iPhone ([ios.md](ios.md)). Opens from the Console (the "RDP" mode and favorites) and by the tile on the page of a device; Remote Desktop must be on at the computer ([windows.md](windows.md)). First the Windows login, the password and the domain are asked. The login is remembered on the phone for that computer, the password is kept nowhere and lives while the session is open. Then it is the screen of the Assistant: touches, touchpad, zoom, keyboard; Ctrl+Alt+End stands in for Ctrl+Alt+Del. Characters the US layout does not have go as they are (RDP carries them), with no clipboard in between.

"From a key" fills in the login, the domain and the password (see "Keys").

There is no clipboard and no sound (the sound of RDP is only on the iPhone for now: the Rust core for Android was not rebuilt). In the Assistant the panel has two buttons, as on the iPhone: a speaker (the sound of the computer) and a padlock (blocking the keyboard and the mouse, with a confirmation), both off at every connection. The server opens no second RDP to the same computer. Errors of the protocol come from the library in English.

The protocol is handled by the library of the iPhone ([IronRDP](https://github.com/Devolutions/IronRDP), `ios/rdp`); `android/rdp` only connects it to the application.

## Web resources

A web interface that only an agent reaches ([web.md](web.md)) opens inside the application: from the Console (the "Web" mode and favorites) and from the page of a device. The intermediary of the device must be on and the agent connected.

- **The head**: close, minimize, the name and the address (a tap opens the card of the connection), reload, the menu: the scale "− 100% +" (kept for the resource), reload, favorite, copy the link, go to the device. A pinch zooms pages that forbid it too.
- **The certificate** of https is judged on the phone as the administrator has set it: a pinned fingerprint, by the trusted authorities, or not at all. "By the trusted authorities" means those of the system of the phone; authorities installed by the user by hand do not count (on the iPhone those trusted in the settings do).
- **Sign-in** with HTTP Basic and Digest: the "Sign-in needed" window; the name and the password can be taken from a key. What was typed lives while the resource is open.
- **The key** in the head fills in the sign-in form of the page (see "Keys").
- **Links** to the resource itself go through the same channel; going or posting a form to another address is not done. Pictures and scripts of other addresses the page loads directly, as on the iPhone.
- Choosing a file in a form works. The application cannot download files from a page.
- "Back" goes back in the page, and at its beginning minimizes the resource.

**How it works and how it is guarded.** The application listens on a port of the phone itself and carries every connection over the protected channel server → agent → resource. On Android other applications of the phone can reach such a port, so a request is taken only with a secret cookie that the window of the application gets when the resource is opened; without it the answer is "403" and nothing is opened to the server. Every resource has a name of its own (`r<number>.localhost`), so the cookies of resources do not mix. Plain http is allowed to the application only towards the phone itself. Cookies and the data of pages are erased when the last resource is closed and before the first one is opened. Safe Browsing and the metrics of the web view are off: Google learns nothing of the pages.

## Keys

The same personal `.lvault` file as in the desktop application and on the iPhone ([keys.md](keys.md)). Settings → Keys: the file is picked in the window of the system (the storage of the phone or a cloud drive); the phone remembers its place and reads it again at every opening, without copying it into the application. It opens with the passphrase. Keys are made and edited in the desktop application only.

- A list with search and a filter (RDP, UAC, Web, "Any"); a key shows the login, the domain, the password (hidden, shown for 10 seconds), the note and what it is bound to. A copied password is marked as a secret and goes from the clipboard after a minute; if Android has put the application to sleep by then, when it is back. Android gives no way to keep the keyboard of the phone from seeing the clipboard.
- **Assistant**: on a sign-in or lock screen and on a UAC prompt, a button with a key. "Sign in" types the login, Tab, the password, Enter; under "…" the login or the password alone; "Type by hand…" for the rest. The audit log gets the name of the key, no text.
- **RDP** and the "Sign-in needed" window of a web resource: "From a key". **Web resource**: the key in the head fills in the form of the page and presses its sign-in button.
- **Opening with biometrics** (optional, a box at opening): the passphrase is encrypted with a key of the Android Keystore that works only right after the biometrics and is gone when a new finger is added. Android 11 and "strong" biometrics are needed: usually that is the fingerprint; face unlock does not qualify on many phones.
- **Locking**: an open vault is in memory only and is forgotten on leaving the server and after the chosen time in the background (5 minutes by default; at once, 1, 5, 15, 30 minutes or never). With the lock of the application on it is not locked apart. Unlike on the iPhone, the keys do not open by themselves as you get into the application: the fingerprint is asked when they are first needed.

The decryption (Argon2id and AES-256-GCM) is written anew in Kotlin and checked against values and files made by the code of the desktop application.

## Administration

For administrators only: the group "Server" in the side menu of the Settings, as on the iPhone. The same calls as the desktop application makes; a swipe to the left picks a record and brings up the actions. Dots in the menu: on "Clients" when one waits, on "Access to the server" when changes are not applied, on "Updates" when there is something to update.

- **Users**: a filter by role, creating, "Role and access" (devices and folders, tags, web resources, modules, Quick Support, the notice), resetting the password and 2FA, disabling, deleting.
- **Snippets**: adding, editing, deleting, ordering by dragging the handle at the right.
- **Profile** (every user) and **Warnings** (administrators): the same sections as in the desktop application and on the iPhone.
- **Access to the server**: the mode of the application port, lists of addresses, networks and names (DDNS) as a draft, "Name lookup" (how often the server asks DNS about the names: 5, 10, 30 seconds, 1 or 5 minutes; a part of the same draft, a minute by default), checking an address, applying with a confirmation, the log of connections. The server does not let a draft be applied that would lock you out.
- **Clients**: "Approve clients", requests, names, removing. The page asks the server every ten seconds.
- **Updates**: the server (step by step; while it restarts the phone waits and goes on by itself), the agents (all or picked ones, the order and stopping on an error), the cache of releases, the history, the channel.
- **Journal**: what was done on the server, with search and filters, and the details of a record.

## Lock

Settings → Biometric lock. After the background the application is covered by "Linager is locked" and opens with the fingerprint, the face or the code of the phone (before Android 11 with the code screen of the phone). Its content does not appear in the recent applications; before Android 13 screenshots are refused along with that. A screen lock of the phone is needed; if it is removed, the application opens without asking.

The emulator of the terminal is ConnectBot's [termlib](https://github.com/connectbot/termlib) (Apache 2.0, libvterm inside, MIT), pinned to a version.

## Several servers

The phone keeps several servers (each has its own address, pinned certificate, session and its own device), one is open: the list, the console, the resources and the settings show it. It works as on the iPhone ([ios.md](ios.md)): the name of the open server stands as a small line over the title of every screen ("● OFFICE ⌄"; with one server there is none), a tap opens the menu "Servers" (choose another, "Add a server", "Manage servers"). The server tells its own name, without a name the address is shown. A server without a session opens with the sign-in screen. **Add a server:** the address, the check of the certificate and the sign-in, with "Back" at the top (and the back button of Android); the same address is not added twice, it is opened. Settings, Servers (the group "Application" of the side menu): a tap on a server gives the menu "Open", "Sign out of this server", "Forget the server". "Forget" erases the certificate, the session and the client token of that server from the phone (the client stays in Settings, Clients of the server); a forgotten open server is replaced by another one, the last one leads to the connect screen. "Sign out" and "Forget the server" at the foot of the page "Main" are for the open server. The profile of one server from an earlier version is moved by itself. Opened terminals and remote screens are closed when the server is changed. Mockup: `docs/design/mobile-servers/`.

## Connecting to a server

The application port is needed ([connection.md](connection.md)):

```bash
linager server app-port
```

The command prints two fingerprints: "Certificate fingerprint" (Ed25519) and "Fingerprint for iPhone and iPad" (ECDSA). Which of the two the phone gets depends on what its version of Android can verify; usually it is ECDSA. The fingerprint the phone shows must be the same as one of them in full. If after an update of Android the application reports a changed certificate while nothing changed on the server, the new fingerprint must be the other of these two lines.

If the server restricts access by address ([access.md](access.md)), the address of the phone must be allowed.

**Permissions.** Internet access. Notifications (asked with the first terminal; sessions are held without them too), a foreground service and biometrics. On Android 17 and newer, for a server in the local network the system asks for access to nearby devices: without it such a connection is not made.

## What is kept on the phone

The address of the server, the fingerprint, the login, the session, the token of the client and the token of DuckDNS. They are encrypted (AES-GCM) with a key of the Android Keystore that never leaves it. The password is not kept. The settings of the screens are kept unencrypted: themes, scales, the name, the address and the history of DDNS, the switch of the background work, the Windows logins for RDP by computer, the place and the name of the file of keys. What is in the keys is not kept. Backups and moving to another phone are off for the application.

## Building

JDK 17, the Android SDK (platform 37.2, build-tools 37, NDK 28.2) and Rust by rustup (for the RDP library) are needed:

```bash
brew install openjdk@17
```

```bash
brew install --cask android-commandlinetools
```

```bash
/opt/homebrew/share/android-commandlinetools/cmdline-tools/latest/bin/sdkmanager --sdk_root="$HOME/Library/Android/sdk" "platform-tools" "platforms;android-37.2" "build-tools;37.0.0" "ndk;28.2.13676358"
```

`sdkmanager` asks to accept the licence of the Android SDK. The targets of Rust for the processors of the phones:

```bash
rustup target add aarch64-linux-android armv7-linux-androideabi
```

Then:

```bash
make android-apk
```

The command runs the tests and puts the package into `android/dist/`. The job `android-release.yml` of a release builds the APK with the same script: when it fails the release is not published. The build number (`versionCode`) comes from the version: 1.14.0 gives 11400. The tests of the client need `python3` and `openssl`: they start the stand-in server of the iOS tests (`ios/Tests/LinagerKitTests/Fixtures`). The output of Gradle is in `~/.cache/linager-android`, not in the working tree.

## Installing

Download `linager-android.apk` from the release on GitHub (its checksum is in `SHA256SUMS`) or build it yourself.

Copy the APK to the phone (Android 8.0 or newer), open it and allow installing from that source. Or from the computer, with USB debugging on:

```bash
~/Library/Android/sdk/platform-tools/adb install -r android/dist/Linager-1.14.0.apk
```

## Signing

Android installs signed packages only and takes an update only from the same key. The APK of a release is signed with the permanent key of the project, so a new release installs over the earlier one. The releases made before the key existed were signed with debug keys used once: **coming from one of those, the application is removed once** (the address of the server, the sign-in and the settings of the screens go with it) and installed anew.

The owner of the repository makes the key once on their Mac (`gh` signed in and JDK 17 are needed):

```bash
sh packaging/android-signing-setup.sh
```

The script puts the key (RSA 4096) and its password into `~/.linager-signing`, readable by you only, writes them to the GitHub secrets `ANDROID_SIGN_P12` and `ANDROID_SIGN_PASSWORD`, and writes the fingerprint of the certificate to `android/signing-cert.sha256` (public, commit it). **Keep a copy of `linager-android.p12` and `android-password` away from this Mac and from GitHub:** a GitHub secret cannot be read back, and without the key everybody installs the application anew again.

In a release a step of its own (`packaging/android-sign.sh`) signs after the build, so the code of the build and its dependencies never get the key. Without the key, or with another certificate than the one in `android/signing-cert.sha256`, the build fails and the release is not published. A local build on the Mac that holds the key is signed with it too and installs over a release (when its version number is not lower); on another machine the debug key stays, and such a package does not install over a release.

## Layout

Kotlin and Jetpack Compose in `android/`.

- `core/`: the client (OkHttp, certificate pinning), the state model, the answers of the server, the folder tree, the stream of the terminal, the keys and their sequences. A port of `ios/Sources/LinagerKit`; thresholds and rules must stay the same.
- `data/`: the encrypted store, the bridge to the RDP library, the judgement of the system on certificates of web resources.
- `ui/`: the screens. The palette in `ui/Theme.kt` repeats `ios/App/UI/Theme.swift`.
- `rdp/`: a library in Rust over `ios/rdp`; `rdp/build.sh` builds it for arm64 and 32-bit ARM.

Icons, texts, the Ubuntu font and the logo are not copied by hand: `python3 android/tools/gen.py` takes them from `docs/design/icons/icons.json` and the iOS catalogs. Texts only Android has are in `android/tools/strings.json`.

The Ubuntu font is distributed under the Ubuntu Font Licence 1.0, its text is in the package (`assets/UFL.txt`).

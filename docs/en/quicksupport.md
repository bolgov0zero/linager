# Quick Support

Help for a Windows computer or an Android phone without installing an agent: the person starts `Linager_QS.exe` or the application "Linager QS", the device appears in the Console, the operator connects, and the person allows the connection. When the window is closed or the connection is lost, the entry leaves the Console; only a line in the log of the file stays.

The sections below, except [Android](#android), describe Windows. Files, tags, rights, revocation and the log are shared.

It needs Windows 10 1809 or newer (x64) and a way from that computer to the agent port of the server (9443 by default).

## Files and tags (administrators only)

"Settings → Quick Support" in the desktop application.

- **New file**: a name (who it is given to), the server address written into the file (external or local) and tags.
- **Download**: choose **Windows** (`Linager_QS.exe`), **Android: screen only** (`Linager_QS_screen.apk`) or **Android: with control** (`Linager_QS.apk`), see [Android](#android). It is the program of the release of the same version as the server (verified by its signature) with the address, the fingerprint of the server certificate and the secret of the file written after its end. One file can be downloaded any number of times and used on any number of computers.
- **Edit**: the name and the tags can be changed without downloading again.
- **Revoke**: every connection and session of the file ends at once, the program says that access was revoked, and the file never connects again. It cannot be undone.

- **Delete**: a revoked file only, so that it does not stay in the list. It still cannot connect. The log of the file goes with it, the audit records stay.
- **Log** (a button of every file): when somebody connected with this file, from which computer, as whom, from which address and for how long. One line for one run of the program; a break of the connection of up to 5 minutes does not split it. The last 500 lines of a file are kept.

A file does not expire. If the address or the agent port of the server changes, issue the files again.

**Quick Support tags** are a list of their own, apart from the tags of devices; they are created on the same page, with a colour. A file gets tags, and an operator gets access by tags. A file without a tag is seen by administrators only.

## Rights

- An administrator sees every computer.
- An operator gets **Quick Support** and tags in "Settings → Users" (or on the iPhone in "Role and access"). That is enough for Quick Support, and the modules "Assistant", "Files", "Terminal" give no access to it by themselves. An operator is still given at least one way to connect (for example "Assistant: view only").
- An auditor sees none of these computers.

The right "Quick Support" reaches only a computer whose person allowed the connection. Taking the right or the tag away closes the open sessions at once.

## Console

The computers stand in the modes **Assistant** and **Favorites** as the very first group, "Quick Support", by name. Next to the name are the tag badges (first letter). Favorites shows them by itself while the program is open, with the icon of the Assistant at the right edge. The dashboard and the other modes do not list them.

While at least one such computer is connected there is a mark **"QS"**: on the "Assistant" button of the rail and, when the Console is not on the screen, on the "Console" button. The iPhone has the mark on the menu button too: while such a computer is connected it stands in place of the red dot of the devices with problems, and without one the dot shows as before. The frame inside the button blinks until you look at the list (Assistant or Favorites); a new computer starts it again. With reduced motion the frame does not blink.

The toolbar of the Assistant opens the **task manager**: processes (they can be ended) and services (to look at only). It works once the person allowed the connection.

**Terminal** and **Files** are on the toolbar only if the person turned the switch "Terminal and files" on before the start. When either is opened for the first time the program asks once more: meanwhile the toolbar says "Waiting for the terminal and files to be allowed…", and the window opens after "Allow". One answer covers the terminal and the files to the end of the session.

All of this works for the operator who was allowed only. The iPhone has the Assistant only. These computers have no list of Windows sessions: only the session of the person who started the program is seen.

One operator at a time per computer.

## What the person at the computer sees

1. The window `Linager_QS` with a switch **"Terminal and files"** (off by default, under it "The program asks once more before they are opened.") and a button **"Start"**. Nothing connects before it is pressed. To change the switch, close the window and start the program again.
2. "Ready for a connection". Before a connection a question "&lt;name&gt; wants to connect" with "Allow" and "Decline". No answer within a minute is a refusal.
3. During a session the window is minimized and a panel "Connected to you" stands in the lower right corner: who is connected and since when, and **Disconnect**. The "–" button folds the panel into an icon.
4. With the switch on, when the operator opens the terminal or the files the window comes up with "&lt;name&gt; asks for the terminal and files". No answer within a minute is a refusal; after a refusal another request is taken no sooner than 10 seconds later. While the question is on the screen the operator's mouse and keyboard press nothing, so only the person at the computer can answer.
5. The permission lasts while the Assistant is open. The operator closed it (the tab, the window, "Disconnect"): the connection ends at once, the panel goes, the terminal and the files close, and the next connection is asked about again. If the connection to the operator was lost, the same window has 10 seconds: the application (desktop and iPhone) connects by itself with no question; another window or computer, even of the same operator, is asked about again. A silent loss (the network gone, a laptop asleep) is noticed in about 10 seconds, so the panel of the person may then stand for up to 20 seconds. Moving the Assistant from a tab to a window of its own asks nothing. If the program itself broke the connection off, the permission stays 30 seconds for a reconnect. Closing the window of the program ends everything.

## The rights of the program

The program works with the rights of whoever started it: it installs nothing and asks for no administrator rights. Hence the limits:

- the operator does not see UAC windows and the lock screen: while they are open the picture does not change;
- in programs run as administrator the operator's mouse and keyboard do nothing;
- services can only be looked at, and the processes of others cannot be ended.

If the person starts the program "as administrator" themselves, the terminal, the files and the task manager get those rights.

The request for the terminal and the files closes unseen access only: an operator who controls the screen can still open Explorer or a command prompt in plain sight of the person.

## Android

A phone or a tablet with Android 13 or newer (arm64 or 32-bit ARM). No terminal, files, task manager or sound.

**Two applications.**

| | Screen only | With control |
|---|---|---|
| The operator | sees the screen and **points**: a click shows a mark on the phone for 3 seconds (a soft light without words), which does not stop the person's touches | sees the screen, taps and types |
| Permissions | notifications and "Display over other apps" | notifications and an accessibility service |
| Installing from a browser or a messenger | goes through | a phone may block it: Play Protect refuses such applications with accessibility access (not in every country) |

Take "screen only", and "with control" for your own phones and where nothing else will do. Do not ask people to switch Play Protect off: that is what scammers ask.

**How the server makes the file.** It takes `linager-quicksupport_android.apk` from the release of its own version (checked against the signature) and puts the address, the certificate fingerprint and the secret of the file into the APK signing block (for "screen only" the package is `linager-quicksupport_android_view.apk`). The signature of the package does not cover that block, so it stays valid and the server needs no signing key.

**Installing.** Send the person `Linager_QS.apk`. Android asks to allow installs from that source. There is one application on a phone: a new file installs over it and replaces the connection; a file of an older server version does not install over a newer one until the application is removed.

**First start.** A guide that cannot be skipped:

1. **Notifications.**
2. **"Display over other apps"** (screen only) or **control of the phone**, an accessibility service (with control). Android first refuses it to an application from outside a store: the switch is greyed. Then: "App info" → menu ⋮ → **"Allow restricted settings"**, after which it can be switched on. The guide leads through these three steps with buttons; the ⋮ item appears only after the attempt.

If the permission is switched off later, the guide opens again. The names of the settings differ between makers.

**Use.**

- Until "Start" is tapped the application connects nowhere. After it the phone is in the Console (with its name and a phone icon) and a notification offers "Stop".
- Without sessions the access closes by itself after **30 minutes**.
- Every connection is asked about: the question names the operator who "wants to connect"; no answer in a minute is a no. Android then asks about sharing the screen itself; that window cannot be removed.
- During a session a panel "Connected to you: …" with "Disconnect" lies over the screen. It folds into an icon that can be dragged with a finger. The operator sees them too.
- A broken connection: the same operator window may come back within 10 seconds without a question, as on Windows.
- A phone locked with a PIN cannot be unlocked remotely; when Android stops the sharing, the session ends and the next one is asked about again.
- When the help is over, the application is best removed (a button on the screen "The access is closed").

**Control from the desktop application** (the application "with control"; with "screen only" a left click is all that works, and the Assistant bar says "Pointer only"). The left mouse button is a finger (tap, long press, drag), the wheel scrolls. "Back", "Home" and "Recent apps" are buttons of the Assistant bar; the right button and Esc also go back, the middle button and the Windows key go home. The keyboard types **Latin letters** (US layout); paste other text from the clipboard (Ctrl+V). The clipboard of the phone cannot be read.

**From an operator's phone** one can connect, but there are no Android buttons there yet: Back is a right click or Esc, Home the Windows key.

**A server in the local network**: Android 17 asks for access to nearby devices; the application asks only when the connection does not come by itself in a few seconds.

## Old files

The program is downloaded from the release of the server's own version, so after updating the server download `Linager_QS.exe` again and hand it out. Programs downloaded earlier still connect, but with the Assistant and the task manager only, without the terminal and files; their window and buttons stay as they were.

## If the betas 1 to 4 were started

The Quick Support programs of 1.12.0-beta.1 … beta.4 changed the access rights of temporary folders. Delete the old `Linager_QS.exe` files and, on every computer where they were started, run in PowerShell **as administrator**, under the account that started them:

```powershell
icacls "$env:TEMP" /inheritance:e
icacls "$env:TEMP" /reset /t /c /q
icacls C:\Windows\Temp /grant "*S-1-5-32-545:(CI)(S,WD,AD,X)" "*S-1-3-0:(OI)(CI)(IO)(F)"
```

The first two give the temporary folder of the person its usual rights back, the third gives `C:\Windows\Temp` the rights of "Users" and "Creator Owner" back (needed if the program ran with administrator rights). If several people started the program, run the first two for each.

## Protection

- "Permission first", "terminal and files only with the switch and a second permission" and "the own session only" are enforced by the program on the computer, not by the server alone.
- The program trusts only the certificate of its server (the fingerprint is inside the file) and takes commands signed with the key of the server.
- The server does not store the secret of a file: it is derived from the server key.
- At most 50 computers of one file at a time, 200 in all.
- The audit journal records the issue, change, download and revocation of files, the tags, computers connecting and leaving, requests for the terminal and files with the answer, and what the operator does.

**Anyone who has the file can appear in your Console.** Give different people different files and revoke the ones you no longer need.

## Limitations

- **The exe is not signed** with a developer certificate: SmartScreen shows "unknown publisher", and an antivirus or EDR may block the program.
- Ctrl+Alt+Del cannot be sent to such a computer.
- No sound. There is no "watch only" mode: a connection always controls.
- Files cannot be copied directly between such a computer and a device (between it and your computer they can).

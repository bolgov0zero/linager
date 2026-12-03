# Quick Support

Help for a Windows computer without installing the agent: a person runs `Linager_QS.exe`, the computer appears in the Console, an operator connects, and the person at the computer allows the connection. The window is closed or the connection is lost: the record goes away. The server stores nothing about such computers.

It needs Windows 10 1809 or newer (x64) and a way from that computer to the agent port of the server (9443 by default).

## Files and tags (administrators only)

"Settings → Quick Support" in the desktop application.

- **New file**: a name (who it is given to), the server address written into the file (external or local) and tags.
- **Download**: gives `Linager_QS.exe`. It is the program of the release of the same version as the server (verified by its signature) with the address, the fingerprint of the server certificate and the secret of the file written after its end. One file can be downloaded any number of times and used on any number of computers.
- **Edit**: the name and the tags can be changed without downloading again.
- **Revoke**: every connection and session of the file ends at once, the program says that access was revoked, and the file never connects again. It cannot be undone.

- **Delete**: a revoked file only, so that it does not stay in the list. It still cannot connect, and the journal keeps its records.

A file does not expire. If the address or the agent port of the server changes, issue the files again.

**Quick Support tags** are a list of their own, apart from the tags of servers; they are created on the same page, with a colour. A file gets tags, and an operator gets access by tags. A file without a tag is seen by administrators only.

## Rights

- An administrator sees every computer.
- An operator gets **Quick Support** and tags in "Settings → Users" (or on the iPhone in "Role and access"). That is enough: the modules "Assistant", "Files", "Terminal" are not needed, and they give no access to Quick Support by themselves.
- An auditor sees none of these computers.

The right "Quick Support" is full access to a computer whose person allowed the connection. Taking the right or the tag away closes the open sessions at once.

## Console

The computers stand in the modes **Assistant** and **Favorites** as the very first group, "Quick Support", by name. Next to the name are the tag badges (first letter) and a **shield** when the program has administrator rights. Favorites shows them by itself while the program is open, with the icon of the Assistant at the right edge. The dashboard and the other modes do not list them.

While the program has no administrator rights, the toolbar of the Assistant says **"No administrator rights"**.

While at least one such computer is connected there is a mark **"QS"**: on the "Assistant" button of the rail and, when the Console is not on the screen, on the "Console" button. The iPhone has the mark on the menu button too: while such a computer is connected it stands in place of the red dot of the servers with problems, and without one the dot shows as before. The frame inside the button blinks until you look at the list (Assistant or Favorites); a new computer starts it again. With reduced motion the frame does not blink.

The toolbar of the Assistant opens the **Terminal**, **Files** and the **task manager**: they appear once the person allowed the connection and work for that operator only. The iPhone has the Assistant only.

One operator at a time per computer.

## What the person at the computer sees

1. The program starts at once, without asking for rights. The window `Linager_QS`: "Ready for a connection" and a button **Full access** (beside it: "An antivirus may block full access").
2. Before a connection a question "<name> wants to connect" with "Allow" and "Decline". No answer within a minute is a refusal.
3. During a session the window is minimized and a panel "Connected to you" stands in the lower right corner: who is connected and since when, **Disconnect** and, without administrator rights, **Full access**. The "–" button folds the panel into an icon.
4. The permission lasts while the Assistant is open and 30 seconds after (a reconnect when Windows signs in). Closing the window of the program ends everything.

### Full access

The button brings the question of Windows (UAC). Only the person at the computer can answer it: an operator in limited mode neither sees it nor can press anything in it. If the account is not an administrator, the administrator password is typed at that computer.

After "Yes" the program starts again with the rights and makes a temporary service: the Assistant sees the lock screen and UAC windows, the terminal runs as SYSTEM, and the Console shows a shield. The record and the tab stay, the application connects again by itself, and the operator who was connected when the button was pressed is not asked about again (open terminals are opened anew). If the new copy has not connected within 90 seconds the record goes away. After "No" everything stays as it was.

On exit (also when the window is killed) the temporary service stops and is removed with its copy of the program in `Program Files\Linager Quick Support`; only the log of the service, `service.log`, stays there. After a sudden power-off the record of the service is removed by the next start of the program.

## If the betas 1 to 4 were started

The Quick Support programs of 1.12.0-beta.1 … beta.4 changed the access rights of temporary folders. Delete the old `Linager_QS.exe` files and, on every computer where they were started, run in PowerShell **as administrator**, under the account that started them:

```powershell
icacls "$env:TEMP" /inheritance:e
icacls "$env:TEMP" /reset /t /c /q
icacls C:\Windows\Temp /grant "*S-1-5-32-545:(CI)(S,WD,AD,X)" "*S-1-3-0:(OI)(CI)(IO)(F)"
```

The first two give the temporary folder of the person its usual rights back, the third gives `C:\Windows\Temp` the rights of "Users" and "Creator Owner" back (needed if the program ran with administrator rights). If several people started the program, run the first two for each.

## Protection

- "Permission first" is enforced by the program on the computer, not by the server alone: before the answer neither the screen nor the files nor the terminal work.
- The program trusts only the certificate of its server (the fingerprint is inside the file) and takes commands signed with the key of the server.
- The server does not store the secret of a file: it is derived from the server key.
- At most 50 computers of one file at a time, 200 in all.
- The audit journal records the issue, change, download and revocation of files, the tags, computers connecting and leaving, and what the operator does.

**Anyone who has the file can appear in your Console.** Give different people different files and revoke the ones you no longer need.

## Limitations

- **The exe is not signed** with a developer certificate: SmartScreen shows "unknown publisher", and an antivirus or EDR may block the program, especially in full access mode.
- Ctrl+Alt+Del arrives only if the policy "Software SAS generation" is already allowed on the computer.
- No sound. There is no "watch only" mode: a connection always controls.
- Files cannot be copied directly between such a computer and a server (between it and your computer they can).

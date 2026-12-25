# Changelog

## 1.26.4

**Update the server, then the agents and the computer application.** The phones only learn the name of the new entry of the journal.

- New (computer): **the path line of "Files" is a field as well**. A click beside the path (or Ctrl+L, Cmd+L) lets a path be typed or pasted; folders are offered while it is typed, the arrow at its end lists the recent paths, a path of a file opens its folder and marks the file. It works with an old server and old agents too.
- New (server, agents, computer): **the history of commands in the terminal**. The clock button on the bar (or Ctrl+Shift+H) opens a window over the terminal with a search; the chosen command is typed into the line and runs only on Enter. It is the history of the account the terminal is opened as, on Linux and macOS (not on Windows). Opening it is written to the journal. It needs a server and an agent of this version.

## 1.26.3

**Update the server, then the agents, the computer application and the phones.**

- Removed (agents, server, computer, phones): **the sound of the computer (in the Assistant and in RDP) and the block of its keyboard and mouse**, which came with 1.26.0. Windows Defender took the agent with them for unwanted software on a Hyper-V Server and did not let the service start. If an agent of 1.26.x did not install or does not run, install this one. The rest of 1.26.x stays.

## 1.26.2

**Update the agents.** Nothing else changes: the server, the computer application and the phones stay as they are.

- Fix (agents): **coarse squares that stayed on a quiet screen in the VP9 way of the Assistant when "lower the quality by itself" is on.** The limit the network had shown during a busy moment kept holding the bit rate down, and since a quiet screen sends nothing, nothing ever showed that the line was free again. Now the frames that sharpen a quiet screen get the whole bit rate of the settings, and a limit that was measured goes up again while nothing is sent.

## 1.26.1

**Update the agents.** Nothing else changes: the server, the computer application and the phones stay as they are.

- Change (agents): **a sharper picture in the VP9 way of the Assistant.** The encoder now looks only at the parts of the screen that changed (with a margin of 8 pixels, so no seams show) and leaves the rest as it was; a part that changed is then sharpened again and again while the screen is quiet, until it cannot get better. The coarsest quantizer now follows the bit rate (the more the line carries, the sharper the picture may stay), the loop filter that smeared the edges of windows and text is off, and key frames are encoded more carefully. The tiles way is not changed.

## 1.26.0

**Update the server, then the agents, the computer application and the phones.** Sound and the lock of the keyboard and the mouse in the Assistant are for Windows with a new agent.

- New (agents, server, computer, phones): **sound of the computer in the Assistant** (Windows). A speaker button on the bar; one click turns it on, another turns it off. It is off at every connection and nothing is sent until it is turned on (about 96 kbit/s while it plays; silence is not sent).
- New (agents, server, computer, phones): **blocking the keyboard and the mouse of the computer from the Assistant** (Windows): a padlock button. The person at the computer cannot use them, the operators can, Ctrl+Alt+Del stays with the person. Off at every connection; asks for a confirmation; any operator can free it; it ends when the last operator leaves. The computer shows "Keyboard and mouse are off" in its notice; the audit journal has `assistant.block`.
- New (computer, iPhone): **sound in the remote desktop (RDP)**: a box "Sound" in the sign-in form (before connecting, off every time) and a button that mutes it. Not yet in the Android application.
- New (computer): **the tray with several servers** shows the connections of all of them in the menu and the warnings as one submenu with a submenu per server.
- Fix (computer): **coming back to the list of devices from a device of another server** showed another folder (the list read the saved folder, layout and closed folders of the server of the device just left, not of the server of the window).
- Fix (macOS, computer): **a window opened while the main window was on the full screen could not go to the full screen itself**: "Full screen" in the Assistant (or the remote desktop) of such a window only moved its panel. The window now goes to the full screen of its own when it is asked to.

## 1.26.0-beta.2

**A beta** (beta.1 was tagged but did not build: the Android RDP library missed a new field). Update the server, then the agents, the computer application and the phones. The Windows parts (the sound and the lock) are new code that has not been tried on a real Windows computer yet.

- New (agents, server, computer, phones): **sound of the computer in the Assistant** (Windows). A speaker button on the bar; one click turns it on, another turns it off. It is off at every connection and nothing is sent until it is turned on (about 96 kbit/s while it plays; silence is not sent).
- New (agents, server, computer, phones): **blocking the keyboard and the mouse of the computer from the Assistant** (Windows): a padlock button. The person at the computer cannot use them, the operators can, Ctrl+Alt+Del stays with the person. Off at every connection; asks for a confirmation; any operator can free it; it ends when the last operator leaves. The computer shows "Keyboard and mouse are off" in its notice; the audit journal has `assistant.block`.
- New (computer, iPhone): **sound in the remote desktop (RDP)**: a box "Sound" in the sign-in form (before connecting, off every time) and a button that mutes it. Not yet in the Android application.
- New (computer): **the tray with several servers** shows the connections of all of them in the menu and the warnings as one submenu with a submenu per server.
- Fix (computer): **coming back to the list of devices from a device of another server** showed another folder (the list read the saved folder, layout and closed folders of the server of the device just left, not of the server of the window).

## 1.25.3

**Update the server, then the agents, the computer application and the phones.**

- New (agents, server, computer): **a file dropped on a terminal** goes into the folder the shell is in now. Drop a file, several files or a folder anywhere on the terminal; a small window shows the folder and the account the shell runs as, and closes by itself after the transfer. The agent finds the folder itself (Linux and macOS: the working folder of what holds the terminal now; Windows: PowerShell reports it through its prompt, the folder of the process otherwise), writes as the account the shell runs as and replaces nothing (a taken name gets a number). It needs the rights "Terminal" and "Files"; each transfer is in the audit log as `terminal.drop`. On a computer of Quick Support it works when the person turned the terminal and the files on. Agents 1.25.3 or newer. The terminal gets a mark when it is opened (`tid` of the stream); the routes are `GET` and `POST /api/servers/{id}/terminal/drop`.
- New (phones): **"Send a file to the folder of the terminal"**: an arrow-up button in the head of the terminal (iPhone and Android), then a sheet with the folder.
- Change (agents): on Windows the terminal starts PowerShell with a wrapped prompt that writes its folder into a file of the terminal (removed when the terminal closes); what the person sees does not change.

## 1.25.2

**Update the computer application and the phones.** The server and the agents do not change.

- Change (computer, phones): **the window of a file sent to the computer closes a second after the transfer.** When the name was taken and the file got a number, the computer application keeps the window for four seconds, the phones until it is closed, so the warning can be read.
- Fix (iPhone, Android, computer): **the field "Name" in the profile showed the login** on a server where no name had been given (the server answers with the login then). The field is empty now until a name is given.

## 1.25.1

**Update the server, then the agents, the computer application and the phones.**

- New (agents, server, computer): **a file dropped on the picture of the Assistant** goes to the computer. A small window shows whose folders they are (the person signed in to that session) and three of them, "Desktop", "Documents" and "Downloads"; drop the file on one. Several files and whole folders go too. The computer finds the folders itself (on Windows the real ones of that user, also in OneDrive), the file is written as that user, and nothing is replaced: a taken name gets a number. It needs the rights "Assistant" and "Files"; each transfer is in the audit log as `assistant.drop`. Not for Quick Support, and not in "Watch" mode. Agents 1.25.1 or newer.
- New (phones): **"Send a file to the computer"** on the panel of the Assistant (iPhone and Android): pick files, then a sheet with the same three folders.
- Fix (iPhone): the demo mode builds again (its Assistant stub lacked the `resume` argument).

## 1.25.0

**Update the server, then the agents, the computer application and the phones.** The database of the server gets one column. The picture settings of the Assistant kept per computer are replaced by one setting per account, which starts at "Standard" with tiles.

- New (agent, server, computer, phones): **VP9 in the Assistant**, a second way to carry the screen beside the tiles, chosen by the person. It needs much less traffic for video, scrolling and weak lines. The agents for Windows, Linux and macOS encode it; the computer application, Android and iPhones with iOS 26.2 or later show it. Where one side cannot, tiles are used.
- New (all): **the client confirms the pictures it has shown,** and the computer makes no new one while the network is behind: the delay no longer piles up on a slow line. With "Lower the quality by itself" the quality follows the speed of the network, also without a traffic limit.
- Change (all): **one picture setting per account** for all devices and clients, with three levels (Performance, Standard, Quality). On a computer it is a menu on the bar of the Assistant, on a phone the page "Assistant" of the Settings.
- New (agent for Windows, computer, phones): **your pointer takes the shape of the pointer of the computer** (text, resize, wait), without delay.
- New (agent for Windows, server, computer, phones): **"Switch off the wallpaper and effects"** of the computer while it is looked at. Off by default; what was switched off comes back when the Assistant ends.
- Change (agents): **text is sent without loss** in "Tiles" with full colour, where it costs about no more than JPEG.
- Change (agents, server): **the output of a stream goes to the server in binary,** not in base64: about a quarter less traffic from the computer, for the Assistant, files and the terminal alike. Earlier agents and servers work as before.
- Change (build): the agents are built with libvpx (BSD licence) and cgo; the Linux binary stays static. See NOTICE.

## 1.25.0-beta.3

**Update the server, the agents and the computer application.** The phones do not change.

- Removed (computer, agents, server): **making the picture as small as the window** that shows it. It made the picture much worse; the computer sends its whole screen again.

## 1.25.0-beta.2

**Update the server, the agents, the computer application and the phones.**

- New (agent for Windows, computer, phones): **your pointer takes the shape of the pointer of the computer** (text, resize, wait), without delay.
- New (agents, computer): **the picture is made as small as the window** that shows it, when that window is clearly smaller than the screen.
- Change (agents): **text is sent without loss** in "Tiles" with full colour, where it costs about no more than JPEG.
- Change (agents, server): **the output of a stream goes to the server in binary,** not in base64: about a quarter less traffic from the computer, for the Assistant, files and the terminal alike. Earlier agents and servers work as before.
- New (agent for Windows, server, computer, phones): **"Switch off the wallpaper and effects"** beside the pointer in the picture settings of the Assistant. Off by default; what was switched off comes back when the Assistant ends.
- Change (computer): **the picture settings of the Assistant open from the button on the bar only;** the item of the menu "…" and the button of the information line are gone.

## 1.25.0-beta.1

**Update the server, then the agents, the computer application and the phones.** The database of the server gets one column. The picture settings of the Assistant kept per computer are replaced by one setting per account, which starts at "Standard" with tiles.

- New (agent, server, computer, phones): **VP9 in the Assistant**, a second way to carry the screen beside the tiles, chosen by the person. It needs much less traffic for video, scrolling and weak lines. The agents for Windows, Linux and macOS encode it; the computer application, Android and iPhones with iOS 26.2 or later show it. Where one side cannot, tiles are used.
- New (all): **the client confirms the pictures it has shown,** and the computer makes no new one while the network is behind: the delay no longer piles up on a slow line. With "Lower the quality by itself" the quality follows the speed of the network, also without a traffic limit.
- Change (all): **one picture setting per account** for all devices and clients, with three levels (Performance, Standard, Quality). On a computer it is a menu on the bar of the Assistant, on a phone the page "Assistant" of the Settings; the quality button left the panel of the screen of the phone.
- Change (build): the agents are built with libvpx (BSD licence) and cgo; the Linux binary stays static. See NOTICE.

## 1.24.3

**Update the computer application.** The server, the agents and the phones do not change.

- Fix (computer): **a finished copy of one device stayed in the window "Files" of every other device.** A window shows the transfers of its own device only; one that ended well or was stopped before the window was opened is not shown, a failed one stays until it is removed.
- Fix (macOS): **the file editor opened on the full screen** when the main window was on the full screen. It opens as a usual window over it, as "Files" and the manager do.
- Fix (computer): **with several servers the name of the server pushed the name of the device out of a tab** of the Console. The tab has the name of the device, the server is in its hint.
- Change (computer): **the names of the menu rows are shorter** ("Send clipboard", "Device page", "RDP", "Watch").
- Change (computer): **the menus of actions have icons,** and the lists of choices and of keys ("View", "Keys", "Sort") have no empty place for them.
- Fix (computer): in the Console "Delete" of a web resource is red and stands apart, and "Open the device page" has the same icon as in the Devices.

## 1.24.2

**Update the server and the computer application.**

- Fix (computer): **with several servers the view of a device was forgotten** when it was opened from the Console: the mode of the picture of the Assistant, the scale and resolution of RDP and its login. The picture settings of the Assistant did not open from there either.
- New (computer): **the Assistant remembers the chosen monitor** of each computer. The wrapping of lines in the editor is remembered too.
- Change (computer): **with several servers the choice of the server in Settings stands above the search,** at the top of the list of the sections, and does not scroll with it. Its menu closes on a press outside and on Escape.
- Fix (server): **a migration skipped a device for good as "waits for the confirmation of the network or firewall"** after a change that was never confirmed and was rolled back by the agent.

## 1.24.1

**Update the server and the computer application, both:** an older application would say that subfolders move up, while the new server deletes them. The agents and the phones do not change.

- Fix (computer): **the progress bar in the Updates of a device stood in the middle of an empty area** during a check or an installation, and pushed the list of packages down.
- Fix (computer): **"Check for updates" of the application and of the server looked like a plain text:** the button has its frame back.
- Fix (computer): **"Sign in" stood outside the card** of the sign-in of a second server. "Back to …" moved to the top of the card.
- Fix (computer): **with several servers the choice of the server in Settings covered the buttons of the head** of a section (Snippets, Users, Folders and others).
- Fix (computer): **the warning about the Linager server on the Devices stuck to the tiles below it,** and with several servers there was no space after the name of the server.
- Fix (computer): **with several servers a device of a server that is not the current one was lost when its section was changed:** "Device not found", and Network and Firewall did not load. The notice itself now stands in the middle.
- Change (server, computer): **a folder is deleted with all the folders inside it.** Before, they moved one level up. The devices of the whole tree move to the folder above, no device is deleted; the question before the delete says how many folders go.

## 1.24.0

**Update the server, then the agents, and the computer application.** Devices can be moved to another Linager server without touching them; both servers and the agents must be 1.24.0. The database of the server gets two tables. The phones only learn the names of the new journal entries.

- New (server, agent, computer): **migration of devices to another server.** Choose devices, "Migration", the target server, the external or local address of it and a folder. The agents register at the target with their own keys and switch only after a trial connection; any failure leaves a device where it was. The name, note, folder, tags, the intermediary with its web resources, ignored services, the terminal autorun, the history of the load and the events move; users, access rights and the audit log do not. A device that is offline moves when it connects (30 days); a move can be canceled, one or all, until the device switches. See docs/ru/migration.md.
- New (computer): **several devices at once on the Devices.** Cmd or Ctrl with a click, Shift for a range, the header of a folder for the whole folder, Cmd+A, Escape. A bar at the bottom moves them to a folder (showing whose access changes), deletes them or migrates them.
- Change (computer): **the buttons of the rows, headers and sections are flat,** as in the bar of a connection: icons with a hint instead of framed buttons and words in the tables.
- Fix (computer): **"To folder" in the menu of a device did nothing.**
- Fix (computer): **the folded panel of the full screen was not square and unfolded to the right.** It folds and unfolds around its own middle; dragging the folded button no longer unfolds it.
- Fix (computer): **rows of the agents showed between the controls and the head of the table** in Settings, Updates.

## 1.23.2

**Update the iPhone and Android applications.** The server and the computer application do not change.

- New (iPhone, Android): **several servers on one phone.** The phone keeps any number of servers, each with its own address, pinned certificate, session and device; one is open at a time and the list, the console, the resources and the settings show it. The name of the open server stands as a small line over the title of every screen ("● OFFICE ⌄", only when there are several servers); a tap opens the list "Servers" in the popover of the application: choose another server, "Add a server", "Manage servers". The dot is amber when the open server does not answer or another one asks for the sign-in. The name comes from the server itself (Settings, Connection); without one the address is shown.
- New (iPhone, Android): **adding a server.** The address, the check of the certificate and the sign-in are the screens of the first launch, with "Back" at the top. The same address is not added twice: that server is opened. Back from the sign-in of a server that was just added drops it and returns to the one that was open.
- New (iPhone, Android): **the page "Servers" in the Settings** (the group "Application" of the side menu). A tap on a server gives the menu: open, sign out of it, forget it. "Forget" erases the pinned certificate, the session, the cached list and the client token of that server from the phone; the client stays in Settings, Clients of the server. A forgotten open server is replaced by another one, the last one leads to the connect screen. "Sign out" and "Forget the server" on the page "Main" are for the open server, as before.
- Change (iPhone, Android): a phone that had one server keeps it: its profile is moved into the list by itself. Opened terminals and remote screens are closed when the server is changed. The names of servers and the new texts are in both languages.
- Change (iPhone): the cached list of devices is kept for every server, so a server opened again shows its last data at once while it answers.


## 1.23.1

**Update the server and the computer application.** The update of the server gets a stop button for the rollout of the agents; the phones and the agents do not change.

- Change (computer): **the update of the server has no dialog and no list of steps.** The progress is a line inside the block under the version: a running bar, the time that has passed and a word ("the server is updating", "the server is restarting, this takes up to a minute"). During the update the buttons and the channel stand dim. The end is told in the block and by a notice; a failed update shows the reason and the button "Retry".
- Change (computer): **the update of the application is the same block as the one of the server.** The same head and buttons, three cells (the channel, the size of the download, what happens after), the same line: it fills with a percent while the file is downloaded and runs while it is installed and while the application restarts. Only the auto-check and the GitHub token stay its own rows.
- Change (computer): **the page "Updates" has the server and the agents on two tabs.** The tables of the agents, the cache and the history take the height of the window and scroll inside it; what is above and below them stays in place.
- New (server, computer): **a button "Stop" for the rollout of the agents.** While a rollout runs, an icon button next to "All" takes the agents that still wait out of the queue (`POST /api/updates/agents/stop`, the journal says `update.agents.stop`). An agent that was already told to update finishes by itself. The iPhone and Android journals know the new action.
- Fix (computer): **the head of the tables "Cache" and "History" was transparent and the tables were small.** The rows showed through the head when scrolled. The head is filled now, in every table of the Settings.
- Fix (computer): **a server that was forgotten in the Settings stayed in the top bar** until the application was started again. The window of the Settings now tells the main window, and the main window also reads the list when it is brought to the front; if the forgotten server was the one it showed, it moves to another open server or to the connection screen.
- Fix (computer): **the arrow between the versions had no spaces** in the update blocks.

## 1.23.0

**Update the server and the computer application.** Several Linager servers in one application are for the computer application; a server gets a name and an id for it. The phones and the agents do not change.

- New (computer): **the application is connected to several servers at once.** Every server keeps its own sign-in, certificate pin and device; the servers know nothing of each other. The button "Servers" of the top bar (instead of the name badge and the red "Sign out") lists them with their state, signs out of one or of all, and adds one. A server that is not signed in, does not answer or has another certificate shows its state in its own row and does not stop the others. The application opens at start every server whose sign-in is kept.
- New (computer): **a server is the top of the tree in the Devices, the Console and the Resources.** Its folders and devices stand under it, the tiles of the Devices count all of them, the list is split by server, and the tabs and the windows of a device say which server it is of ("Office · web-01"). With one server nothing changes. The page of a device, its terminals, remote desktops, the Assistant, web resources and TCP ports, the file manager and the favourites belong to the server of the device. A local port of a TCP resource that is held by a resource of another server says so. The choice of a folder and the folded folders that were kept before are made anew once.
- New (computer): **the window "Add device" and the Settings choose their server.** In "Add device" the server is named in the head; the servers where you are not an administrator are not offered at all, one that is not signed in is dimmed. In the Settings "This computer: Application" stands apart, and the button at the right of the head of a page chooses the server of the sections below, which are the ones your role on it has. The last block of "Application" is "Servers": the order (drag a row), sign out, forget.
- New (computer): **files between machines of different servers.** The left panel of the file manager offers the machines of every open server under the name of their server; a file between two servers passes this computer and uses the sign-in of each side. Inside one server the relay of the server works as before.
- New (computer): **the tray has a menu of each server** when several are open, with its state and the connections chosen for it.
- New (server): **the name of the server.** An administrator gives it in Settings, Connection (up to 40 characters); every client shows it in its lists. The server also has a stable id that never changes: the application knows by it a server that it already has under another address and offers to replace the address instead of making a second entry. `GET /api/me` carries both (`server`: `{id, name}`), `GET /api/server/identity` and `PUT /api/server/name` are for administrators; a change is written to the journal ("Connection: server name changed"). No migration of the database.

## 1.22.3

**Update the computer application.**

- Fix (computer): **in "Users" of the Settings the name of a person could not be read.** The columns of the table took the width and left the name about 90 px. The role, the protection and the access are narrower now, and the date, the access and the protection leave by the width of the page, the name always gets what is left. The window "Settings" opens 1120 px wide (a size set earlier is kept).

## 1.22.2

**Update the computer application.**

- Change (computer): **the window "Settings" is redone.** A search of the sections at the top of the list, counters of the clients that wait for an approval and of an update of the server, the list turns into a column of icons in a window narrower than 900 px and into a strip in one narrower than 600 px. Every page has a head that stays at the top (the title, a line under it and the main buttons) and groups: a small caption and a card of rows. The same sizes everywhere (fields and buttons 32 and 28 high, rows from 56, spaces of 16), switches instead of boxes, a number with a minus and a plus for the limits, the days of the metrics and the thresholds, the roles in colour (administrator blue, operator teal, auditor violet). What is not applied yet (the ports, the periods of the metrics, the thresholds, the access, the warnings) is a bar at the foot of the window with what will happen and the buttons. The search of the list also finds a section by the name of a setting in it.
- Change (computer): **the pages of the Settings.** "Clients" is a table with a note about the ones that wait; "Server access" has the mode as a switch and folds with an icon; "Warnings" has tiles and a card for each group; "Server" has small charts in the tiles and two charts in a row; "Updates" has the tabs on top and the server, the steps of an update and the agents in cards (the order of a rollout is a switch, the states are badges, the column of progress); "Audit" has the search, the name and the result in one line; "Tags" has all the colours in the card of a new tag; "Folders" show who got access from a folder.
- Change (computer): **the window "Add device" in the same look.** The three ways at the left with a hint what to choose, a head and two columns (what to enter, what comes of it; one column in a narrow window), a form in a card with its button at its foot. A request to confirm is one card with the code and the key, the install link shows its command in a box, a question of the check over SSH (the key of the host, sudo, the address, a re-install) is a card with a yellow head. The number of devices of a link is 1, 3, 10 or no limit.

## 1.22.1

**Update the computer application.**

- Fix (computer): **the window "Files" fits its width.** The bar of commands did not fit a window narrower than about 950 px (1080 with two panels): the ends of it (the first and the last buttons, the search) were cut off with no way to reach them. Now it gives up its labels step by step, and in a very narrow window sort, view and the transfer between the panels go into "..." (it fits the narrowest window, 560 px, with one panel and with two).
- Fix (computer): **with two panels, the frame of the active panel moved the interface.** The class of the frame clashed with the badge of a firewall action and gave the panel its side margins and bold type; the active panel no longer changes its size or its type.
- Fix (computer): **the button that checks the resources** (by the title of the list) was drawn with a frame; it is a flat icon like the other buttons.

## 1.22.0

**Update the computer application.**

- Change (computer): **the main window in the look of the one bar.** Sign out is a red icon without a frame, and the top bar has lines between its groups (the language button no longer goes empty in a window narrower than 1100 px). The rail of the Console modes is grey, the mode that is on has the colour of its mode on a light fill. On "Devices" the filters look like the sections of the top bar, "Add" is the one main button (the same on "Resources"), and the buttons of a row are flat icons. On "Resources" the check is an icon by the title of the list, "Open" is an icon (the plug for a TCP tunnel), and the search field no longer runs into the button next to it.
- Change (computer): **one bar in every mode and in two windows.** The terminal, the remote desktop (RDP), the Assistant, a web resource, a TCP tunnel and the windows "Manager" and "Editor" have the same bar, 38 px high, with flat icon buttons and the same places: the state dot and the context on the left, then the groups "Session", "Server" and "Window" and "..." on the right. Labels stay only where a button shows a value (the session, the user of the terminal, the scale) and on "Connect again". "In a window of its own" is now the icon of a window (the arrow outward stays for "Open in the browser"), "View" is the scale icon, Ctrl+Alt+Del and the key combinations are one menu "Keys", the clipboard and "Disconnect" are in "...". The name of the computer is shown only on the full screen. In a narrow window the words of the badges go and "Files" and "Manager" move into "...". The Manager has its tabs and the tools of a tab in one row and the counts in a status line; the Editor has the word wrap as an icon switch (the new icon `wrap-text`). The window "Files" is as it was.
- Change (computer): **the window "Files" is laid out as the Explorer of Windows 11.** One bar of commands on top (new folder or text document, cut, copy, paste, rename, delete, upload, download, sort, view, two panels), an address row of its own under it for each panel (back, forward, up, the way as buttons, refresh, search), a status line, a column "Type", sorting by a click on a column, and a list of names alone ("View"). The folders are amber. The context menu is the same.
- Change (computer): **the two panels.** There is no folder tree with two panels; the right panel is always the device of the window, the left one chooses its place (this computer or another device) from the arrow of its address; the earlier parts of a long path fold under "…"; the active panel has a thin grey frame; the buttons of the bar work on it. Between the panels are arrows that copy, and the bar has "Copy" and "Move" (the originals are removed only after a transfer that ended well and skipped nothing, after a question). On the disk of this computer the buttons that it cannot do (cut, paste, rename, delete, upload, download, properties) are disabled.

## 1.21.4

**Update the computer application.**

- Fix (computer, macOS): **after a window was closed on the full screen it left the full screen but stayed, and its close button did nothing.** The window now waits until the system says it has left the full screen, then hides in the tray; if it stayed on the screen after that, it is shown again, so that the close button answers (this was the cause: a window marked as hidden ignores the button). Update the application.

## 1.21.3

**Update the server and the computer application.**

- Fix (computer, server): **a resource that was taken away stayed in the favourites** until the next reading of the list (up to a minute). The server now tells the clients when a resource is added, changed (its operators too) or deleted, and the lists follow at once.
- Fix (computer): **much less network traffic with many devices.** The Console and the page of a device no longer read the whole list of devices at every measurement of every server: a measurement goes into its card from the event itself, and the page of a device ignores the events of other devices. A hidden or minimised window stops its polls and reads everything again when it is back; the tray reads the state by itself, so the warnings in the tray go on as before.
- Fix (computer): **a tab that comes to the screen has the keyboard at once**: the terminal, the remote desktop, the Assistant and a web resource.
- Fix (computer): **the terminal fills the height with whole rows.** The size of the text moves by a few percent to the one with which no strip is left below the last row (it showed on programs with a background of their own); the line spacing stays.
- Fix (computer, macOS): **closing the window on the full screen left a dark window** that could not be closed; the window now leaves the full screen first and then hides in the tray.
- Fix (computer): **the turning icon of a package update is centred** (14 px in the square).
- Change (computer): **the charts of a device have a vertical scale** (0, 25, 50, 75, 100% and a round scale for the network), and the gridlines stand where the marks are; before, they did not fit the data.
- Fix (Windows): **the installer also puts a shortcut on the desktop**, not only in the Start menu (on a computer installed earlier it appears with a new run of the MSI).

## 1.21.2

**Update the agents.**

- New (Windows agent): **`linager` without arguments opens a menu**, as on Linux and macOS, in Russian or English: the state of the agent, connect to a server, update, restart, log, removal. The actions need PowerShell run as administrator.
- Fix (Windows agent): **the command `linager` was not found in PowerShell.** The package now adds its folder to `PATH`; on computers installed earlier the agent adds it itself after the update, and new windows have it after the next sign-in or restart.
- Fix (Windows agent): **an update or a restart started from the Linager terminal could leave the service stopped** until the automatic rollback, because the terminal closes with the service.

## 1.21.1

- Fix (computer): **the application did not load its Ubuntu font** and drew everything in the font of the system.

## 1.21.0

**Update the server, the agents and all applications.** Replacing the server certificate (below) works only for agents and applications of this version or newer.

- New: **a section "Certificates"** (Settings, for administrators): the server certificates and the CA of the agents with their fingerprints and dates, the certificate of every agent with "Reissue", and who is not ready or has not moved yet.
- New: **the server certificate can be replaced without pairing anything again.** The new one carries the signature of the one before it and is used at once; agents, the applications for computers, iPhone and Android and Quick Support check it and move by themselves, also if they were away. There is no way back, and install commands issued earlier stop working.
- New: **the CA of the agents can be replaced**: connected agents get new certificates at once, the others when they connect; the previous CA stays trusted until it is removed.
- Change (computer): **the side bar of Settings is in groups** (Personal, Security, Devices, System); the copyright and "About" no longer scroll; the window is a little taller and its title is in the language of the application.
- Change (computer): **the virtual machines are cards** under three tiles of the host: running machines, processor and who holds how much memory. The memory of a Hyper-V machine is shown as assigned, no longer as a full red bar.
- Change (computer): **a new window of a machine**: actions in one row on top (the rare and dangerous ones under "More"), three tiles instead of rings, no empty fields.
- Fix (iPhone): **the page "Warnings" showed names such as "warn.group.res" instead of the texts** of the groups and the kinds; VoiceOver now reads the names of the terminal keys too.

## 1.20.5

- Fix (Windows agent): **Ctrl+Alt+Del in the Assistant did nothing on Hyper-V Server and Server Core**, which come without `sas.dll`; the agent now asks Windows directly there, and writes to its log when the keys could not be sent. Update the agent.
- Fix (server, all applications): **an operator or an auditor no longer sees empty folders**: only the folders that hold a device or a resource of theirs and the ones above them, also inside a folder that was given as a whole. A folder known only for a web resource is shown in the Console (mode "Resources") and not among the devices. Update the server and the applications together.

## 1.20.4

- Change (all applications): **a new card of a user** (Settings, Users): what they may reach as a line for each step of "Role and access", which opens at that step, the numbers of devices, modules and resources, what needs a look, and the sign-in and the account beside it (on the computer in two columns).
- Update the server and the applications together: the rights reach an open application only with both.
- New (all applications): **the marks of tags can be hidden**: a switch in the settings of the application, next to the one of the operating systems; on by default. The filters and the page of a device keep the tags.
- Fix (computer): **a switch that was turned on at once still looked off** ("Devices" and "Quick Support" in "Role and access").
- Fix (all applications): **a change of the role or the access works at once**: menu items, buttons, sections and connection modes follow without a restart of the application. The server tells the user that the access changed, and the applications also ask again when the connection comes back and when they are returned to.
- Change (all applications): **a connection mode of the Console with nothing to list is hidden**: no device that opens that way (there are none, or the right to it is not given), no web resource. The favourites stay.

## 1.20.3

- Change (all applications): **role and access of a user are set step by step**: user, sections, devices, modules, resources, Quick Support and a check of everything, with a summary of every step and warnings about what is empty. A new user goes through the steps; an existing one opens at the check.
- New: **an operator has the Console always and the section "Devices" only when it is given.** Without it there is no list of devices, no page of a device and no "Open the device page" anywhere, no history of metrics, and only the modules reachable from the Console are offered. The operators that exist keep the section.
- New: **at least one way to connect is required** for an operator (Terminal, RDP, Assistant or view only). An operator saved earlier without one works as before; it is asked for at the next change.
- Change: **the devices are chosen as a tree of folders and subfolders**, folded at first, also on the phones; a folder shows how much of it is visible, and a device says whether it is there by a folder or a tag.
- Change: the section "Resources" is the administrator's; an operator opens the resources given in the Console. An auditor sees only the section "Devices".
- Change (computer): "Files" and "Manager" in the menus of a device are there only with their modules; the tab "Users" of the manager on Linux is open with the module "Users", as on Windows.
- New (computer): in "Files" **rows are selected with the mouse** (a drag that starts beside a name draws a box), in both panels; with one panel a file or a folder is **moved by dragging** it onto a folder of the list or the tree, a part of the path or "up", after a confirmation.
- Change (computer): the properties window of a file is one compact column with the dates of creation and change, r w x buttons and one "Apply"; the buttons of the bar of "Files" are icons.
- Update the server and the applications together: only the new applications hide the sections that are not given.

## 1.20.2

- New (computer): **a device can have a name of its own**: the gear on the page of the device → "Name" (an administrator). Every user sees that name in every application; the name of the computer stays on the device page under the name of the system, a search finds the device by both, and an empty field brings it back. The change is written to the audit log.
- Change (all applications): **devices stand by name**, numbers in names compared as numbers. The "Edit" button of the Devices section, arranging by hand, taking a device off the list and sorting by a column are gone. Moving to a folder and deleting stay in the menu of a right click.
- New (computer): **the Devices section is split by folders**, the table and the cards, and a folder folds. Everywhere, on the phones too, the subfolders now stand before the devices of their folder.
- New (iPhone, Android): **Settings → Profile** (name, notice on the computers, password, two-factor authentication, recovery codes) and **Settings → Warnings**, as in the desktop application.
- **On the update of the server** the former order of the cards and the list of devices taken off are removed: a device that was taken off shows again. **Update the server, the desktop application and the phone applications together.**

## 1.20.1

- New (computer): **Settings → Warnings**: an administrator chooses with check boxes which problems put a device among the "Problem" ones (processor, memory, disk, services, reboot, updates, Docker images, the agent, no connection). One setting of the server, the same in the application, the tray, on the iPhone and on Android. The server sends every card the list `problems`; by default the same six problems count as always, "no connection" is off. The change is written to the audit log. **Update the server, the desktop application and the phone applications.**

## 1.20.0

- Fix (security): **the queue of enrollment requests can no longer be filled by strangers**. Before, a hundred requests without any link (signed by keys made up on the spot, from a few addresses or one IPv6 /64) stopped every new host, even one with a valid install link. Now a request with a valid link counts in the queue of its link only (20 waiting), and requests without a link are held to 3 per network (/24, /64) and 30 in all. **Update the server.**
- Fix (security): **a stranger can no longer lock the administrator out**. Failed sign-ins used to lock the account itself, so anybody who knew the login kept the owner out with one wrong password every 15 minutes. Now a pause (1 to 15 minutes after five failures in a row) is given to the pair "login and network" only; a device the user has signed in from before is never stopped by it; while a login is being guessed from everywhere, only such devices may try it. A login that does not exist is locked the same way, so the answer no longer tells which logins exist. **Update the server.**
- New (computer): **the filter of the Console is a panel with check boxes and numbers**, with a funnel icon. "Open now", status, system and **tags**; several tags combine as "any" or "all at once"; the number beside a choice is how many devices stay with it on. The old choice (one system, one state) is read and carried over. **Update the desktop application.**
- New (computer): **an open session is marked in the list**: a thin bar of the colour of its mode (terminal, RDP, Assistant, web resource) at the left of the row, and a bolder name. Before, only the row of the tab on the screen was highlighted.

## 1.19.2

- Change (Android, Quick Support "screen only"): the mark where the helper clicked is a soft light that breathes, without words and much smaller than the ring with "Tap here". **Update the application on the phone.**
- Fix (agent): the agent gives a connection up when the server has said nothing for 45 seconds and connects again. Before, a server that was restarted behind a device that keeps the connection open (a proxy, a port forwarding) left the agent attached to a connection that was dead, and it never came back. **Update the agents.**
- Fix (Mac): `linager` without arguments on a Mac finds the agent, shows its state from launchd and offers its installation only (no server); "Restart" loads the job again, "Logs" shows the log file.
- Fix (Mac agent): after a self-update the job of the agent is loaded again instead of being kicked. Before, launchd could keep a record of the old program and refuse to start the new one ("Unable to get updated LWCR", status 78), so the agent did not come back. **Update the Mac agents by the 1.19.2 binary; the update of the agents that are older than 1.19.2 may still need `sudo launchctl bootout` and `bootstrap` once (docs/ru/macos.md).**
- Fix (computer): in the rows of the settings ("Application", the update of the application) the link "What's new" stands in the middle of the row with the buttons, not at the top.

## 1.19.1

- Change (all clients): the section "Resources" has a general icon (connected points). A web page keeps the globe and a TCP port the cable: the icon marks the kind of a record, in the Console too.
- Fix (iPhone, Android): in the compact menu of a device the rows with a number (updates, Docker images) have a dot, as in the whole menu.

## 1.19.0

- New: **TCP port resources**. A port of a device, or of any host the device can reach (a database, SSH, VNC, a printer, a camera), is opened on this computer at `127.0.0.1`; the tab shows the way, the traffic, the speed and the connections. Only the desktop application opens them; TCP only. **Update the server, the agents and the desktop application.**
- Change (all clients): the section "Web" is now **"Resources"** and has a new icon.
- Change (computer): who may open a resource is chosen in the window of a user only; the form of a resource no longer has it.
- New (computer, Windows devices): **a message on the screen** from the Assistant: a message with "OK" or a question with "Yes" and "No"; the answer comes back and is written to the journal. Update the agent.
- Fix (agent): a tunnel (web resource, TCP port, RDP) whose other side stopped reading is closed; before, a piece of the data could be dropped silently.

## 1.18.0

- New: **Quick Support for Android** (13 and newer): help a person with a phone without installing an agent. They install the application, tap "Start" and allow every connection; the access closes after 30 minutes without a helper. No files and no terminal. **Update the server and the desktop application.**
- New: two Android applications to choose from in "Settings → Quick Support → Download". **Screen only**: you see the screen and point with a click, a "Tap here" ring appears on the phone; it installs from a browser or a messenger. **With control**: you tap and type; a phone may block it when installed that way (Play Protect).
- New (computer): "Back", "Home" and "Recent apps" in the Assistant of a phone with control; a mark of Android in the lists (computer, iPhone, Android).
- Change (computer): in "Files" the messages and the progress of uploading and compressing float at the bottom of the panel, so the list no longer jumps.
- Fix (computer): after a cancelled packing or extraction the list no longer shows what the device has already removed.

## 1.18.0-beta.1

- New: **Quick Support for Android** (13 and newer). "Settings → Quick Support → Download" offers Windows or Android; the server writes the connection into the APK. The person installs it, goes through the permissions, taps "Start" and allows every connection. Screen and control only: no files, no terminal. The access closes after 30 minutes without a helper. **Update the server and the desktop application.**
- New (computer): "Back", "Home" and "Recent apps" in the Assistant of an Android phone.
- Change (computer): in "Files" the messages and the progress of uploading and compressing float at the bottom of the panel, so the list no longer jumps.
- Fix (computer): after a cancelled packing or extraction the list no longer shows what the device has already removed.

## 1.17.1

- New (computer): **folders can be uploaded** by dragging them onto the files of a device; an upload can be cancelled.
- New (computer, iPhone, Android): **zip archives in "Files"**: compress files and folders, extract "here" or into a folder named after the archive. The work is done on the device. **Update the server and the agents.**

## 1.17.0

- New: **agent for macOS** (Apple silicon, macOS 14 or newer), installed by one command from a link, with a terminal, services, processes, logs, files, disks, web proxy and update with rollback, and **the Assistant for a Mac**; a window leads through the permissions of macOS.
- New (security): **releases carry a second, post-quantum signature** (SLH-DSA) beside the Ed25519 one; from this version on the server, the agents and the desktop application install a release only when both are good. **Update the server first, then the agents.** Releases older than 1.17.0-beta.4 can no longer be installed by `--allow-downgrade`.
- New (security): **hybrid post-quantum key exchange** on Android too, and **the mode of the connection** in the block "Agent" of a device and in Settings → Clients. It tells about the encryption of the traffic, not about the certificates.
- Change (Android): the APK is signed with the permanent key of the project. **Remove the application once and install this version anew**; later versions install over it.
- New: **marks of the operating systems** instead of the letters L, W and M; they can be switched off.
- New (computer): "About the application" in the settings; the sections "Application" and the update of the server are laid out in rows.
- Fix: the generation of a Hyper-V virtual machine is shown (update the agent of the Hyper-V host).

## 1.17.0-beta.4

- New (security): **releases carry a second, post-quantum signature** (SLH-DSA, minisign 2) beside the Ed25519 one. The server, the agents and the desktop application of this version install a release only when both are good. Earlier versions update to this one as before. Update the server first, then the agents. Releases older than this one can no longer be installed by `--allow-downgrade`.
- New (security, Android): the connections to the server use the **hybrid post-quantum key exchange** (X25519MLKEM768), as the agents, the desktop and the iPhone applications do.
- New: **the mode of the connection** is shown: in the block "Agent" of a device and in Settings → Clients (computer, iPhone, Android), "ML-KEM" for the hybrid exchange, the name of a classical one marked yellow. It tells about the encryption of the traffic, not about the certificates.
- Change (Android): the APK is signed with **the permanent key of the project**. **Remove the application once and install this version anew** (enter the address of the server again); later versions install over it.

## 1.17.0-beta.3

- Fix: **the generation of a Hyper-V virtual machine** is shown in its window (computer, iPhone, Android) and, on the computer, in a column of the list. Update the agent of the Hyper-V host.
- Change (computer): in the list of virtual machines the badge of the kind (VM, LXC) stands right after the name.
- New: **marks of the operating systems** (Linux, Windows, macOS) instead of the letters L, W and M beside the names of devices in the computer, iPhone and Android applications; they can be switched off (computer: Settings → Application → View; phones: Settings, the block of the look).
- New (computer): **"About the application"** at the foot of the settings: version, source code, what is new, licences. It replaces the line about the font licence.
- Change (computer): the section "Application" of the settings is made of rows, with the updates of the application laid out anew.
- Change (computer): the block of the update of the server (Settings → Updates) is laid out in the same rows; "Check" stands in the block, the channel is a switch.
- Fix (server): **the macOS agent could not be installed (error 404)** on a server that was updated from a version without it: the file of the release is now fetched when a Mac asks for it.

## 1.17.0-beta.2

- New (macOS agent): **a window that leads through the permissions** of macOS (screen recording, accessibility, full disk access) with buttons to the right panes of System Settings. It opens after the installation (or at the next sign-in), and when an operator connects and a permission is missing.
- New (macOS agent): `linager agent permissions` opens the window again and prints the state; `--check` only checks.
- Change (macOS agent): screen recording and accessibility are asked for together, at the first connection too.

## 1.17.0-beta.1

- New: **agent for macOS** (Apple silicon, macOS 14 or newer), installed by one command from a link: metrics, a terminal, the services of launchd, processes, the unified log, files, disks, the list of software updates (read only), web proxy, reboot, update with rollback. The Mac has the badge "M" in the computer, iPhone and Android applications.
- New: **the Assistant for a Mac**: the screen and the control of the session of the person at the Mac, after "Screen & System Audio Recording" and "Accessibility" are switched on there. Update the server and the applications together with it.
- The release gets one more file, `linager-agent_macos_arm64`, signed with the project's own certificate so that the permissions given on a Mac survive the updates of the agent.

## 1.16.1

- Fix (Windows agent): **the free Hyper-V Server was shown as Linux** (the badge "L", and the server treated it so): its name does not say "Windows", which is now put in front. Update the agent of such a host.
- Android: a unit test that failed now and then in the release builds is made steady (no change of the application).

## 1.16.0

- New: **virtual machines of Proxmox VE and Hyper-V** (computer, iPhone and Android): the machines by node (QEMU and LXC), start, shutdown, restart, stop, reset (Hyper-V also pause and save), properties, and the tree of snapshots (checkpoints). What stops or restarts a machine asks first; everything goes to the audit log; an operator needs the module "Virtual machines". Update the agents of the hypervisor hosts.
- New: **health of the Linager server itself** (Settings → Server, administrators): processor, memory, disks, database, connection pools and the process, a day of history with charts, and limits that put problems on the dashboard, in the tray and in the audit log.
- Change: **the managed machines are now called "devices"** (they are servers and workstations alike), with a new icon of the section; "server" means the Linager server itself. The section "Devices" of the settings (approved applications) is now **"Clients"**. Only the words changed: the API, the database, the audit codes, `agent.yaml` and the commands are as before.
- Change (desktop application): **the updates of Windows look like those of Linux**; "Devices" gives back the device you were on after the Console or Web.
- Change (iPhone and Android applications): a web resource in the Console has its name alone.
- Fix (desktop application): the progress bar of the updates of Linux was not seen.
- Not checked live yet: a real Proxmox cluster (the forced stop during a shutdown in particular), any Hyper-V host, the new screens on phones, the updates page against a real Windows. The screenshots of the README and the site still show the old names.

## 1.16.0-beta.2

- Change (all applications, server menu and installer, documentation): **the managed machines are now called "devices"** (Russian: «устройства»), as they are servers and workstations alike; the section of the top bar and of the phones has a new icon. "Server" keeps meaning the Linager server itself.
- Change: the section "Devices" of the settings (the applications that are approved to sign in) is now **"Clients"** (Russian: «Клиенты»).
- The places where the agents were called "clients" (the server menu and the installer: the client port and so on) say "device" now.
- Only the visible words changed: the API, the database, the audit event codes, `agent.yaml` and the commands (`linager server devices`) are as before, so older agents and applications keep working.
- Not checked live yet: the new texts in the running applications; the screenshots of the README and the site still show the old names.

## 1.16.0-beta.1

- New: **virtual machines of Proxmox VE and Hyper-V** (agent module `virt`, a section of a server on the computer, iPhone and Android): the machines by node (QEMU and LXC), start, shutdown, restart, stop, reset (Hyper-V also pause and save), properties, and the tree of snapshots (checkpoints) with create, roll back and delete. What stops or restarts a machine asks first; everything goes to the audit log; an operator needs the module "Virtual machines". See docs/ru/virtualization.md.
- New: **health of the Linager server itself** (Settings → Server, administrators; computer, iPhone and Android): processor, memory, disks, database, connection pools and the process, a day of history with charts, and limits that put problems on the dashboard, in the tray and in the audit log.
- Change (desktop application): **the updates of Windows look like those of Linux**: one table with the same buttons, filter and marks, every update marked at first, the state of each one during the installation instead of the log.
- Change (desktop application): **"Servers" gives back the server you were on** after the Console or Web; "← Servers" or a second press leads to the list.
- Change (iPhone and Android applications): **a web resource in the Console has its name alone**, without the address and the server.
- Fix (desktop application): the progress bar of the updates of Linux was not seen (it had no colour).
- The agents get the module `virt` appended to `agent.yaml`; it works only on a hypervisor host.
- Not checked live yet: a real Proxmox node or cluster (the forced stop during a shutdown in particular), any Hyper-V host, the new screens on an iPhone and an Android phone, the new updates page against a real Windows, and the return to the last server in the running desktop application.

## 1.15.0

- New (iPhone and Android applications): **Settings → DDNS** keeps a DuckDNS name pointing at the phone. Enter the name and the token (DuckDNS has no sign-in for applications: the token is copied from its site), switch it on, and the address is updated at the start of the application, by the button, when the network changes and, while the application is kept alive, every five minutes. The page shows the state, the current IP, the time of the last update and the last four updates. The token never leaves the phone except in the request to DuckDNS.
- Change (iPhone and Android applications): **"Work in the background" is one shared switch** for the connections and for DDNS. With DDNS on, the application is kept alive all the time (on the iPhone: the location indicator and a higher battery use; on Android: a notification), not only while connections are open.
- New (server, desktop, iPhone and Android applications): **the interval of the lookups of the host names (DDNS) in "Server access"**: 5 s, 10 s, 30 s, 1 min (as before) or 5 min. It is part of the same draft as the lists and takes effect at once. A new address still arrives no faster than the TTL of the record in the DNS cache.
- Not checked live yet: DDNS on a phone (the background on iOS and Android, a real DuckDNS name), the shorter interval against a real DDNS name.

## 1.14.0

- New: **an application for Android** (`linager-android.apk`, Android 8.0 and newer), repeating the iPhone one: servers and the Console, server management, terminal, Assistant, RDP, web resources, keys, administration. No signing key of our own: an APK of a new release does not install over an earlier one (remove the application first).
- New (desktop, iPhone and Android applications): **syntax highlighting and a "Wrap lines" button in the file editor** (they were lost with the web panel).
- Fix (desktop application): **the left panel of the file manager** has all the buttons, the full context menu and a clickable path line, as the right one; the two panels are laid out alike, and the "Transfer" item names the panel the files go to.
- Not checked live yet: the editors on the desktop and on the phones, the file panels against a real server, the Android application's keys with biometrics and its administration pages.

## 1.13.2

- Fix (agent): **an LXC container (Proxmox) showed the CPU load of its host.** CPU is now read from the cgroup of the container, 100% being all its cores (update the agents). A `cpulimit` lower than the number of cores cannot be seen from inside.
- Change (agent, server, desktop and iPhone applications): in an LXC container whose load average is the host's, the Overview says so ("host load average"); the number of processes is counted in the container. The server and the applications have to be updated for the mark.
- Not checked live yet: a real LXC container on Proxmox.

## 1.13.1

- New (server, desktop application): **Settings → Metrics**: how long the rolled-up metrics are kept (every layer from 1 minute to 1 hour, with the sets Compact, Standard and Maximum), what they take and will take, the free space of the database disk, what the charts will show. A shorter retention asks for a confirmation and applies without a restart. Chart periods no layer covers are hidden; a period whose usual layer is gone is read from a coarser one.
- New (server): **disk guard**. Below 5% free the oldest metrics are deleted (detailed ones first, never within the shortest retention) and the new ones keep being written; writing pauses only when nothing is left to delete and the disk is nearly full. It is **on by default**: a server whose disk is already almost full loses old metrics right after the update.
- Fix (agent): **more file systems are listed**: `/boot/efi` and other vfat, NTFS/exFAT through FUSE, NFS, CIFS, mergerfs, sshfs and others. Network shares do not count into the disk percentage of a server, and a hung one can no longer stop the metrics (update the agents).
- Fix (desktop and iPhone applications): the Overview of a server lists all its disks (it showed two, one on the iPhone).
- Fix (iPhone application): **the swipe back** shows where it goes to and takes the page all the way off, without the bounce.
- Change (iPhone application): the compact menu opens at once; the whole one has to be pulled to 90% with clicks that grow. The Settings have a compact menu too.
- Change (iPhone application): the way of connecting and "Show" stand above the sections; the Favorites of the Console show statistics instead of the tree of folders.
- Not checked live yet: a real server with its disk, real agents with the added file systems, the iPhone (the gestures and the haptics).

## 1.13.0

- Change (server): **three pools of database connections** instead of one: the interface, the agents and the maintenance no longer take each other's connections. Commits of what the agents send do not wait for the disk (`synchronous_commit=off` on their pool). `pool_max_conns` in the DSN no longer changes the size. A pool that ran short is written to the log.
- Fix (server): the state of a server is read from the database outside the common lock, so the dashboard does not queue behind it after a restart.
- Change (server): **the roll-up of metrics writes far less**: every minute only the newest buckets, every ten minutes the wide windows, and a row only when it got more samples. Samples that came late show in the longer charts within ten minutes.
- New (server, desktop application): **Settings → Connection → Connection limits**: terminals, remote desktops (RDP) and operators in one Assistant session, 1 to 4 each. Terminals are 4 by default (was 3). Quick Support is not affected.
- Fix (agent): the fourth operator of the Assistant was refused by the agent; it takes 16 Assistant windows and 4 remote desktops per computer now (update the agents).
- New (desktop application, Console): **Duplicate** in the menu of a terminal tab.
- New (desktop application, Console): **terminal tabs are joined by dragging one onto another**, up to four terminals of any servers (side by side, two over one, a 2×2 grid); the tiles are swapped by dragging their heads, "Split apart" undoes it.
- New (desktop application, Console): **broadcast**: what is typed in one terminal of a tab goes to all of them.
- Change (desktop application): "in a separate window" of a terminal always opens a new window.
- Change (iPhone application): the refusals of RDP and the Assistant say that the limit is reached.
- Change (iPhone application): **the menu is at the right**, opens by a swipe to the left and takes 70% of the width; its button is at the right end of the header.
- Change (iPhone application): **no back buttons: a swipe to the right goes back.**
- New (iPhone application): the menu of a server opens by a short swipe as **icons alone** and by a long one as a whole.
- Not checked live yet: PostgreSQL under a large number of agents, real agents and Windows computers, the built desktop application, the iPhone.

## 1.12.7

- Change (desktop application, audit log): **the table scrolls on its own** under a fixed head; a record is two lines at most; actions have a badge with an icon, the person and the address share a column, the kind of an object is named in words, the refusals read as "denied" instead of their codes.
- Change (desktop application, Settings): **the tags of the servers and of Quick Support** are a table with a search; a tag is made in its first line, changed and removed in the line itself, with no dialogs.
- Change (desktop application, keys): **the window of a closed vault is one narrow column**: the file and the passphrase with an arrow; "Another file" and "Forget the file" are in a menu; the new vault and the explanation are folded.
- Change (desktop application, keys): **an open vault is a list with the chosen key beside it**: the login and the password are copied or shown there, a key is added, changed and removed in the same window (a binding is picked in the form), the uses have coloured badges; the lock time and the notes are behind "i".
- Fix (desktop application): in Settings → Updates **the tables of the agents, the cache and the history scroll on their own**.
- Fix (desktop application): **the icons of a web resource are no longer cut** by the scrollbar.
- Fix (desktop application): **the tables of Windows** (people signed in, updates) are framed as the others.
- Fix (desktop application): **the bar of a terminal follows the theme**; on the light one its icons could not be seen.
- Not checked live yet: the built desktop application.

## 1.12.6

- Change (desktop application, terminal): **no space between the text and the edges of the window**; the black frame around the terminal is gone, and what is left over from the whole rows has the colour of the terminal, also when a program changes it (OSC 11). Cells that a program paints itself do not reach into that remainder.
- Change (iPhone application): in the list of web resources **the status dot stands at the left**, as with the other ways to connect; the answer time stays at the right.
- New (iPhone application): **Settings → Check for updates** asks GitHub for a newer release and shows its version and description; nothing is downloaded or installed.
- Change (iPhone application): a local build is numbered after the newest release instead of 0.1.0.
- Not checked live yet: the terminal in the built desktop application (the rounded corners of a separate window on macOS), the new screens on an iPhone.

## 1.12.5

- Fix (desktop application): **the interfaces on the Overview of a server scroll** when there are many.
- Fix (desktop application): **the list of existing tags** of the settings of a server was drawn under the dialog and could not be seen; the cross of a tag stands at its right border.
- Change (desktop application): tags of an operator and of a Quick Support file are **chosen with a click**, without checkboxes; the rows of the Quick Support files have one style; **Settings → Connection** is laid out anew; the badge of a server among the web resources is less round.
- Change (desktop application): in a terminal **the user and the snippets are icon buttons** at the right of the bar; on the Updates tab **the marks of a package are icons**, security first.
- Fix (desktop application, terminal): **a text can be selected when the program on the server takes the mouse** (tmux, editors): Option+drag on a Mac, Shift+drag elsewhere; it is copied when the button goes up. On a Mac, Option no longer makes a rectangular selection.
- New (desktop application, terminal): **OSC 52**: tmux, neovim and the like can copy to the clipboard of this computer (writing only, from the terminal in focus, with a notice).
- New (iPhone application, administrators): **Settings → Audit log** with a search, filters by result, group of actions and person, and the details of a record.
- Fix (iPhone application): the status dot on the page of a server stands in the middle of the line of its name.
- Not checked yet: the built application with the real clipboard and tmux, an iPhone.

## 1.12.4

- Change (Quick Support): **closing the Assistant ends the connection at once**: the person's panel goes, the terminal and the files close, and the next connection is asked about again (before it stayed for 30 seconds). Moving the Assistant to a window of its own asks nothing.
- New (Quick Support): **a lost connection has 10 seconds to come back without a question**, and only from the same window: the desktop and iPhone applications connect by themselves. The server checks that the operator is still there, so that a silent loss of the network is noticed. Download `Linager_QS.exe` again: older programs keep their 30 seconds.
- Not checked live yet: a real loss of the network, the program on a real Windows computer, an iPhone.

## 1.12.3

- Fix (desktop application, macOS): over a full screen Assistant of a Quick Support computer **the terminal and the files no longer open on the full screen**: their window waits for the answer of the person and is opened while the Assistant is in focus.
- Not confirmed on a Mac yet: the cause was found in the code, not reproduced.

## 1.12.2

- Change (Quick Support): **no more "Full access"**: the program installs no temporary service and asks Windows for nothing. It works with the rights of the person: no UAC windows or lock screen for the operator, services can only be looked at.
- New (Quick Support program): before it connects it shows the switch **"Terminal and files"** (off) and a "Start" button. With the switch off there is no terminal and no files; with it on the program asks once more when the operator first opens either. The server enforces the same. While that question is on the screen the operator's mouse and keyboard press nothing.
- Change (Quick Support): only the Windows session of the person who started the program is seen; there is no list of sessions and no Ctrl+Alt+Del.
- Change (Quick Support program): the window and the corner panel are light.
- New (desktop application, administrators): **a log of every Quick Support file**: when, which computer and person, from which address, for how long. Deleting a file deletes its log; the audit log stays.
- Fix (security): **a user without a role no longer counts as an administrator**: such an account has no right at all. The update writes the missing roles as "admin" (what those accounts were) and records each in the audit log. A user is now created with the role and the access in one transaction.
- The server has database migrations (00038, 00039). Download `Linager_QS.exe` again after the update: older programs keep working without the terminal and files.
- Not checked on a real Windows computer yet: the new window, the corner panel and the two questions.

## 1.12.1

- Fix (desktop application): **no blue frame around the screen of a remote desktop (RDP)**: the client drew a line of 1 px over the edge of the remote picture while it took the input.

## 1.12.0

- New: **Quick Support**: help for a Windows computer without installing the agent (docs/ru/quicksupport.md). A person runs `Linager_QS.exe`, the computer appears in the Console, and every connection is allowed on that computer first. Closing the program takes the record away.
- New (desktop application, administrators): **Settings → Quick Support**: files with the address of the server inside, downloaded again at any time and revoked for good (their connections end at once); a revoked file can be deleted; tags of Quick Support of their own, with colours.
- New: **the operator right "Quick Support"** with its own tags: the Assistant, files, terminal and task manager of those computers.
- New (Quick Support program): it starts without administrator rights; the button **"Full access"** asks Windows for them and makes a temporary service, so that the operator sees the lock screen and UAC. A shield marks such a computer.
- New (desktop and iPhone applications): connected computers are the first group of the mode "Assistant" and of Favorites, with a mark **"QS"** that blinks until the list is looked at. The iPhone has the Assistant only.
- New (iPhone application): **one more swipe to the right** over the menu of a server opens the menu of the application.
- The server has a database migration (00037). The desktop application and the iPhone application need this version to see Quick Support.
- The exe is not signed: Windows warns about an unknown publisher, and an antivirus may block the program, especially full access.
- **If the betas 1 to 4 of 1.12.0 were started on a computer**, its temporary folders have to be restored by hand (docs/ru/quicksupport.md, "Если запускались беты 1–4").
- Fixed since beta.5 (iPhone application): no button responded to a tap while a Quick Support computer was connected and its list had not been looked at.

## 1.12.0-beta.5

- **Fix (Quick Support program), important: the betas 1 to 4 changed the access rights of the temporary folders** of a computer where the program was started (the temporary folder of the person, and with full access `C:\Windows\Temp`): only SYSTEM and administrators were left. Because of it "Full access" failed with code 5, and other programs of that computer may fail too. The new program changes no rights; **the folders that were already changed have to be restored by hand** (docs/ru/quicksupport.md, "Если запускались беты 1–4"). Delete the old `Linager_QS.exe` files.
- Change (Quick Support program): the temporary service is removed when it ends, not marked for deletion right after its start (a behaviour antivirus programs watch for).
- Fix (desktop application): **the settings of Quick Support did not refresh after an action**, and other requests could stall: every part of the interface held its own stream of events, and together they took all the connections of the window to the application. A window now keeps one.

## 1.12.0-beta.4

- Fix (Quick Support program): **the button "Full access" did nothing**: the question of Windows is now asked by the window itself, and a refusal of Windows is shown with its code. The button is blue, not grey.
- Fix (Quick Support program): **the button disappeared after an operator disconnected**: the window came back at the size of another page.
- New (desktop and iPhone applications): **a mark "QS"** inside the button of the Assistant mode and of the Console (on the iPhone also of the menu) while a Quick Support computer is connected; its frame blinks until the list is looked at.

## 1.12.0-beta.3

- Change (Quick Support program): **it starts without asking for administrator rights** and has a button "Full access". The record in the Console and the open tab stay while the program starts again with the rights, and the connection comes back by itself.
- Change (Quick Support program): **the panel of a connection is the one of the agent**: in the corner, folds into an icon, with "Disconnect" (and "Full access" without the rights). Shorter texts, easier to read.
- New (desktop application): **a revoked Quick Support file can be deleted**; the Assistant says when a computer has no administrator rights; Settings warn that antivirus programs may block full access.
- Change: Quick Support computers are controlled only; the unused "watch" mode is gone.
- New (iPhone application): **one more swipe to the right** over the menu of a server opens the menu of the application.

## 1.12.0-beta.2

- Fix (server): **the Quick Support program could not be downloaded after an update from an earlier version.** The release had been fetched by the version that did the update, which did not know the new file. The server now fetches a missing file of its release and checks it against the signed manifest.

## 1.12.0-beta.1

- New: **Quick Support**: help for a Windows computer without installing the agent (docs/ru/quicksupport.md). A person runs `Linager_QS.exe`, the computer appears in the Console in the mode "Assistant" as the first group, and every connection is allowed on that computer first. Closing the program takes the record away.
- New (desktop application, administrators): **Settings → Quick Support**: files with the address of the server inside, downloaded again at any time, and revoked for good (their connections end at once); tags of Quick Support of their own, with colours.
- New: **the operator right "Quick Support"** with its own tags: the Assistant, files, terminal and task manager of those computers. A shield marks a computer where the program has administrator rights.
- New (iPhone application): the Quick Support computers in the Console (the Assistant only), and the right with its tags in "Role and access".
- The server has a database migration (00037). The desktop application and the iPhone application need this version to see Quick Support.
- Not checked on a real Windows computer yet: the window, the elevation, the temporary service. The exe is not signed.

## 1.11.4

- New (desktop application): **the connections in the tray menu are grouped by folder**, a nested folder by its path; servers with no folder come last. Headings are native on macOS, elsewhere they are greyed rows.
- New (desktop application): **the line of the state in the tray menu opens a submenu** with what is wrong: the servers that need a look, those with no connection and the agents that wait for approval. A click on a server opens its page, on an agent the window "Add server".

## 1.11.3

- Fix (desktop application): **a deleted server stayed in the tray menu**: its connections are now removed, at once when it is deleted in this application and within half a minute otherwise. A server the account can no longer see is removed the same way.
- Fix (iPhone application): **the progress of a server update showed the previous run first** (all steps ticked), then started over: the server takes a moment to begin, and the sheet now waits for the new run with all steps not started. If it does not begin in about a minute, the page says so.

## 1.11.2

- Change (desktop application): **more compact cards in a row**: a card is narrower (three in a row in the smallest window with the folders open, where there were two).

## 1.11.1

- Change (desktop application): **the compact cards were redone**: CPU, RAM and disk are three rings at the right of the card; the name has a line of its own, with the badge of the system, the tags and the address under it, then the state and the connection buttons.
- Change (desktop application): **the view "Rows" was redone**: the tags stand next to the badge of the system (their column is gone), the columns are as wide as their values and the connection buttons keep their places.
- Fix (desktop application): **the view "Rows" cut the names of the servers** and hid the badge of the system: it took the fixed columns of the tables of a server page.
- Fix (server and desktop application): **a new release is found even when GitHub's list of releases lags behind**: the latest release is asked for as well as the list. On the day of 1.11.0 the list did not have it while GitHub already named it the latest one.
- Fix (desktop application): **the logo in the top bar and on the sign-in screens** came out uneven (its squares of different sizes) and unlike the launcher icon; it is now drawn at a multiple of its pixel grid.
- Fix (desktop application): **the bar of the dashboard has one height**: the search and the view switch were higher than the buttons beside them.

## 1.11.0

- Change (desktop application): **the window "Add server" was redone**: the ways at the left and two columns for each (mockup `docs/design/addserver.html`). Requests are a list with the picked one beside it; the code to compare is large and the key is typed into eight boxes; the address and the fingerprint for a manual install have copy buttons.
- Change (desktop application): **an install link is no longer shown**: "External install" and "Local install" each have a "Copy" button, with what the link is good for (time left, servers joined, approval, folder, networks) and the active links under them. The button "Show script" is gone.
- Change (desktop application): **install over SSH shows what will be checked before it starts**, with the stages in a column of their own; a check can be cancelled.
- Fix (desktop application): **the output of an install over SSH** came out as dashes.
- New (iPhone application): **connections can be minimized.** The terminal, RDP, the Assistant and web resources go into a button at the lower right corner and keep running; the button opens a list of them, a tap brings one back, a swipe to the left closes it (mockup `docs/design/ios/minimize.html`).
- Change (iPhone application): **the round connect button of the server page is gone**; the ways to connect are the tiles of the overview and the Console.
- New (iPhone application): **work in the background** (Settings → Sessions). With the location allowed, iOS does not suspend the application and the connections live on after leaving it. Positions are not saved or sent anywhere.
- Change (iPhone application): **the page "About" was rebuilt**, with the licences of what the application is made of.
- Fix (iPhone application): **the screen of a terminal, a remote screen or a web resource is covered by the Face ID lock** too; before, it stayed on top of the lock.

## 1.10.1

- New (iPhone application): **a web resource that asks for a name and a password itself (HTTP Basic or Digest) can be signed in to.** A sheet asks for them, typed or taken from a key of the vault; they are not kept on the phone and last while the screen of the resource is open. Before, the page showed the bare "Unauthorized". NTLM and Negotiate are not supported.
- Fix (server): **Windows PowerShell and Apple's TLS can connect by any address or domain of the server.** With a name that the certificate does not list, the server gave them the Ed25519 certificate and the connection failed, so an install link with such an external name did not work from Windows. The certificate is now chosen by what the client can verify, on the agent port and on the application port.
- Fix (server): **an install link on a Windows computer that already had the agent replaces it.** The earlier registration stayed, the script said "Done", the service connected with the old identity, was told it had been removed and stopped. The script now stops the service, removes the earlier package, registration and stored address, and installs anew (the server is enough to update; agents need no update).

## 1.10.0

- New (iPhone application): **the pages of a server for Network, Firewall, Security, Users, Docker and, on Windows, Management**, in the side menu under the groups of the desktop application. Rules of the firewall are added and edited, the draft is applied with the rollback of 30 seconds; interfaces and DNS are set the same way; accounts are created, edited and deleted; fail2ban, SSH sessions and keys are managed; containers are updated and images removed (mockup `docs/design/ios/manage.html`).
- Change (iPhone application): **the records of the Console and the Servers stand on soft tiles**, moved in with their folder; the highlight of a swipe and of a picked record is the same shape as the tile.
- Change (iPhone application): **the panel of a swiped record has icons only**, in every list; the page of Docker was rebuilt.
- Change (desktop and iPhone applications): **a "Done" button is a check mark** everywhere.
- Change (release): **a release is published only when every build succeeded** and all its files are there; before, a release came out without the file of a build that failed.
- Change (desktop application): **Network** (Linux and Windows) opens with the passport of the main connection; the other interfaces are a table, an interface opens in a dialog, routes and configuration are folded.
- Change (desktop application): **Firewall** shows the three chains together with cards for ports, journal, address lists and nftables. New: **a rule can be edited** in its dialog (as a line of nft when the form cannot hold it).
- Change (desktop application): **Security** is four cards with dialogs, the SSH sessions and the sign-ins.
- Change (desktop application): **Docker** has a card for each compose project and a dialog for a container. New: **"Remove the unused" images**.
- Change (desktop application): **the users of the settings are a table**, and a user is opened in a dialog (access by name, password, 2FA, notice, disable, delete); the form of a new user has the roles as three cards.
- Change (desktop application): **the accounts of a server look the same on Linux and Windows**: who is signed in now on top, a table without a sideways scroll, the accounts of the system behind a filter, an account in a dialog with its actions.
- Change (desktop application, agent, server): **services are grouped by state** (failed, running, stopped) and a service opens in a dialog; the agent tells its PID, start time and memory (`services.info`, `GET /api/servers/{id}/services/{unit}/info`; an older agent shows the dialog without them).
- Change (desktop application): **processes are grouped by program** with the sums of CPU and memory; a process opens in a dialog with its command. All processes are read, the choice of how many is gone.
- Change (desktop application): **Management of Windows** is two tiles with switches and the list of sessions; **the block "System" of the overview** is a compact passport of the server at the top.
- Fix (desktop application): Escape closes only the topmost dialog (it closed the one under it too); the box "force" of the dialog that ends a Windows process had no text; the question that ends the sessions of a Linux user showed "{n}" instead of their number.
- Fix (desktop application): **the audit journal names the actions with web resources** (added, changed, deleted, moved, opened), the settings of web access through an agent and the command of a terminal on open; they were shown as keys such as `web.open`. The filter by group has "Web resources".

## 1.9.2

- Fix (desktop application): **the icons in the menu of the tray** (the menu at the icon of the application in the menu bar of macOS and in the notification area of Windows and Linux) are the ones of the rest of the application and of the iPhone application: the terminal is `terminal` (it was `square-terminal`) and the Assistant is `life-buoy` (it was `app-window`); the remote desktop is `monitor` as before. The pictures are made by `app/build/tray/make-icons.py`.

## 1.9.1

- Fix (iPhone application, build): the release of 1.9.0 had no IPA, because a test of the model of the keyboard failed on the build server: the tests shared the copy of the keyboard that the model keeps in the defaults of the phone. The copy is kept in defaults that a test replaces now (`AppModel(keyboardCache:)`); the application itself is as in 1.9.0.

## 1.9.0

- New (iPhone application, server): **the extra keyboard of the terminal, the Assistant and RDP.** The menu of the Settings has "Keyboard": three blocks of 4 keys stand on the bar over the keyboard, chosen from 17 presets and from the blocks of the person (up to 40, a name and 4 keys); held upright two blocks are seen and the third scrolls sideways, held sideways all three are seen, and the two buttons of the bar stand still. The button of the bar opens the full set of the keys (by groups, scrolling) in the place of the keyboard of the system, and the same button brings the keyboard back. New keys: Enter and Backspace, Copy and Paste (from the clipboard), sticky Alt and Shift, Shift+Tab, the combinations `^R ^W ^K ^B ^X ^O` and `M-b`, `M-f`, and the signs `( ) ? , .`. The blocks and the choice belong to the account: the server keeps them (`GET` and `PUT /api/keyboard`, the table `user_keyboard`, migration 00036, no entry in the audit journal), and every phone of the person shows the same; a copy on the phone keeps the bar right without the server. The Assistant and RDP have the same bar and the same full set instead of their own key bar (the keys go as keys of Windows, `^C` and `M-b` as Ctrl+C and Alt+B, "Copy" and "Paste" as Ctrl+C and Ctrl+V; Win and Ins are in the catalog). The server takes a document with up to three places on the bar (two of the earlier build are still taken). LinagerKit: `Keyboard.swift` (`KeyboardCatalog`, `KeyboardDoc`, `KeyboardSet`), two calls of `LinagerAPI`. Two icons are added to `icons.json` (`corner-down-left`, `delete`).
- Fix (desktop application): **the badges of the tags are the size of the badge of the system** in the lists of the Console and the Servers (18 px, a letter in the mono type, the corner of 4 px); they were 20 px, and the letter beside the "L" or "W" of the system looked larger.
- Fix (iPhone application): **the bar of keys over the keyboard has its own background** (the colour of the system keyboard, `Theme.keyboard`) in the terminal, the Assistant and RDP, over the whole width, and it is the colour of the backing behind the rounded corners of the keyboard: the seam at the corners does not show. In the Assistant and RDP the bar had no background of its own.

## 1.8.1

- Fix (iPhone application): **the updates of the agents.** An agent whose last update failed can be updated again (by the button of its card, by "Update all" and by the select mode with a swipe to the left); one agent is updated at once, without the order and the stop of a rollout; the rollout shows "done/all" and a bar that fills, an agent in progress has a turning mark until the server tells its steps, and an agent in the queue has one too.
- Change (iPhone application): the line "Swipe a record to the left to pick it" is gone from all the lists (services, processes, Docker, the users, the snippets, server access, the devices); the swipe itself is as it was.
- Fix (iPhone application): **two fingers in the Assistant and the remote desktop are the wheel of the mouse, always, and the pointer does not move.** A picture that was zoomed and larger than the screen was moved by two fingers (the pointer went with it, and the page did not scroll); now two fingers only scroll the page of the computer, and a picture that does not fit is moved with three fingers. The wheel goes as far as the fingers whatever the scale of the picture (it was about a third of it when the desktop was shrunk to the phone), a quick swipe goes farther than a slow one, an up and down swipe does not scroll sideways. If the first finger had moved the pointer before the second came down, the pointer goes back to where it stood.

## 1.8.0

- New (iPhone application): **the sections of the server in the menu of the Settings: Users, Snippets, Server access, Devices** (administrators only; the order is Users, Snippets, Server access, Devices, Updates; the main page of the Settings no longer lists the sections, only the menu does, with a dot at Devices when a device waits, at Server access when a draft is not applied, and at Updates). The same calls as the desktop application (`LinagerKit/Admin.swift`: `UserRow`, `UserAccess`, `AppAccessConfig`, `AppAccessState`, `AppAccessCheck`, `DevicesState` and the 25 calls of `LinagerAPI`). Users: filter by role, create, role and access (servers, folders, tags, web resources, modules), reset of the password and of the 2FA, disable, delete. Snippets: add, edit, delete, and the order changed by dragging a handle (a tick at each step). Server access: the mode and the lists as a draft that the server checks (lock-out, empty white list, name unknown to DNS), apply with a confirmation, check of an address, the journal with filters. Devices: the confirmation switch with the choice for open sessions, requests with Approve and Deny, names, delete. The mockup is `docs/design/ios/settings-sections.md`; the demo build (`LINAGER_DEMO=1`) has sample data for all four.
- New (iPhone application): **updates of the server and of the agents** (the menu of the Settings, the group Server; administrators only), after the mockup `docs/design/ios/updates.md`. The card of the server (version, channel, last check, signature, migrations; update, check, release notes), the sheets "Update the server?" and the live progress of the update (the phone waits while the server restarts), the agents (filter, update all, select several with a swipe, order of the rollout, stop on the first error, steps of an agent), the cache (download, delete the old ones) and the history. The page asks the server every two seconds while something is going on. LinagerKit: `UpdatesInfo` and its parts (`Updates.swift`), seven calls of `LinagerAPI`; the demo build has sample data.
- Fix (iPhone application): the filter of the keys shows the Web chip and names every type (`RDP`, `UAC`, `Web`, "Any") instead of the raw keys of the strings and "Any" for all.
- Change (desktop application): the two panels of the Files window are told apart by a gutter and a line on each side.
- Change (desktop application, iPhone application): **"Use for" of a key can be several uses.** RDP, UAC and Web are switches now (at least one stays), and with all three on, "Any" turns on by itself ("Any" turns all three on). A key for two of the three is kept in the file as an "any" key with the list `uses` (`["rdp", "uac"]`); a key for one use or for all three is kept as before, and the Web-only key as "any" with the mark `web`, so an older application or the iPhone application of an earlier build still opens the file and sees an "any" key. The forms offer the keys that are marked for them (a plain RDP key is still offered to the login of a web resource), the binding dialog shows the servers that fit at least one of the uses, the list shows "RDP · UAC". The iPhone application reads `uses` (`VaultEntry.fits`) and shows the same labels.
- Change (desktop application, iPhone application): **the same icon on the same element in both applications, the iPhone application is the model.** In the desktop application the terminal is `terminal` (it was `square-terminal`), the Assistant is `life-buoy` (it was `app-window`; the button "in a window" keeps its own), the settings of the application are `sliders-horizontal` (a gear before), and on the page of a server the overview is `activity`, the metrics `chart-line`, the files `file`, the services `settings-2`, the logs `align-left` and Docker `box`; the profile is `circle-user-round`, the snippets `code`, "Server page" in a menu is `server`.
- Change (desktop application): **the list of the Console is as on the iPhone**: the badge of the system and the letter badges of the tags stand beside the name, the way of connecting (an icon) is at the right edge and only in the Favorites, the gold star of a favorite is gone from the other modes, and a folder has the icon of a folder before its name. The rows of the web resources are as they were.
- Change (iPhone application): **a web resource shows the icon chosen for it** instead of the letter in a tile (`WebIcon`: the pack of the resources, 91 icons, is in the assets as `wi-<name>`, made from `docs/design/icons/icons.json` (the list `web`) by `gen.py`; a name the application does not have is a globe).
- New (iPhone application): **touch feedback** (`UI/Haptics.swift`: one set of generators, woken when a swipe begins). The swipe of the menu ticks when it passes the middle (and again when the finger goes back over it) and settles with a soft tap when the menu has opened or closed; the swipe of a record ticks at its threshold, as before, and taps softly when its action has started. A click of selection on the switches of the mode (Console), the section, the filter (Servers), the theme and the language (the menu and Settings, every `ChoiceRow`). The system turns it all off when the vibration is off.
- Fix (iPhone application): **the scale of a web resource** ("-" and "+" in the menu of the page) **is no longer lost.** It was the zoom of the scroll view of the web view, which WebKit forgets whenever the view changes its size (a menu, a bar, the keyboard, a turn): the page jumped and went back to its size. It is the CSS property `zoom` of the page now, kept in the page and set again before each new page is drawn (`WebLogin.install`): it does not depend on the size of the view, it lays the page out again to the width of the screen with no sideways scroll, and it scales sizes in `vw` too. The pinch is a separate zoom, as before.
- Fix (iPhone application): **a swipe that opens or closes the menu stops the scroll of the lists under the finger.** The swipe ran beside the scroll of the main block on purpose, so the block went up and down while it was pulled aside; when the swipe begins, the scroll recognizers under the finger are cancelled now (`HPan` with `exclusive`, used by the menu only; the swipe of a row is as it was).
- Fix (iPhone application): **two fingers that go side by side scroll the remote screen and no longer zoom it** (the Assistant and the remote desktop). The recognizer of the pinch began at the first point of a scroll, because the fingers never go exactly in parallel, and the picture was scaled as the page was scrolled. The whole gesture is judged now (`TwoFingerArbiter` in LinagerKit): after about 8 points of the move the choice is made once, a scroll when the centre of the fingers moved more than the distance between them changed and a zoom otherwise, and it stays until the fingers are lifted. The zoom itself is as it was (a pinch, the scale from 'fit the screen' to 8 times).

## 1.7.0

- Change (desktop application): **the look of the iPhone application**: the themes are now "Milk" (light) and "Graphite" (dark) with the same palette (`app/frontend/src/app.css` and `ios/App/UI/Theme.swift` hold the same numbers), the buttons of the accent are flat, and the terminal stays dark in the graphite of the phone. The accent in the dark theme is the lighter blue with dark text on it.
- Change (desktop application, iPhone application): **the typeface is Ubuntu** (Ubuntu and Ubuntu Mono, Ubuntu Font Licence 1.0) instead of Medeo Sans and Medeo Mono; the fonts are kept in the application with the text of the licence (`app/frontend/public/fonts/UFL.txt`), and Settings of the desktop application name the licence under the copyright in the sidebar. The Medeo fonts are removed from the application.
- Change (desktop application, iPhone application): **one file of icons for both**: `docs/design/icons/icons.json` (Lucide, ISC) with the glyphs of the iPhone application as the model, and the generator `docs/design/icons/gen.py` that writes `app/frontend/src/lib/icons.ts` and the asset set of the iPhone application (`ios/tools/gen_icons.py` calls it). The stroke of the desktop icons is 1.8 like on the phone; the 5 icons of the desktop that kept a nested `<svg>` are cleaned.
- Fix (iPhone application): the menus of the snippets and of the keys are as tall as their content (they were stretched); the bar of keys over the keyboard takes the backdrop of the system keyboard and the keyboard follows the theme of the application; in Files a tap opens the editor only for a file that can be text (archives, pictures, programs, files above 1 MiB are downloaded and shown), several files can be picked, and the hint of the swipe is gone; the charts keep the line and the grid inside the frame; a swipe on the path of the files no longer drags the page; "All servers" in the menu of a page stays on top of the sections and keeps the menu open; the folders open in the menu are remembered.

## 1.6.0

The stable release of the 1.6.0 line: it gathers everything of 1.6.0-beta.1 to beta.6 (see the sections below) and the new iPhone application.

- Change (iPhone application): **a new design from scratch**, after the mockup `docs/design/ios/index.html`: the light theme "Milk" and the dark "Graphite", the Ubuntu font (kept in the application with its licence text, `ios/App/Fonts/UFL.txt`), its own set of icons, smooth spring motion. A menu opens from the left under the main block, which slides aside; the sections are Console, Servers and Settings (with "About"); there are no "+" buttons and no separators in the lists. A swipe to the left on a record turns on the select mode: one record in the Console and the Servers, several in Files and Updates, with a capsule of actions at the bottom. The badges of the system and of the tags are the same size as on the desktop.
- New (iPhone application): **web resources open in the application** through the server and its agent (a tunnel on the loopback, the `Host` of the resource set), also with **https**: the phone encrypts the connection itself and judges the certificate as the desktop application does (the pinned fingerprint, the check by trusted authorities, or no check). The lock in front of the address opens the card of the connection and the certificate; the key button opens the key file (the keys of the web, "any" and RDP; "Sign in" fills the form of the page with the same script as the desktop one, or only the login or only the password); the menu has the scale of the page (50 to 300 %). Web resources can be favorites; in the favorites every record has the icon of its connection at the right edge.
- Change (iPhone application): **the page of a server** in three groups of sections (the overview, the metrics, the files; the services, the processes, Docker, the logs; the disk, the updates), a round button to connect (the menu of the ways when there are several), the charts in cards with a tooltip, the files open in the editor with a tap, the actions of the files in icons.
- Change (iPhone application): the key file opens as a menu (not a window) in the Assistant, the remote desktop and the web resource; a key of the web is no longer offered for the Assistant and the remote desktop. The panel of the Assistant and of the remote desktop gathers into its button and opens from it; the bar of keys is filled under the rounded corners of the keyboard.
- Fix (iPhone application): the swipe of a record no longer opens it, the main block does not answer while the menu is dragged, the buttons of the menu answer, the snippets of the terminal no longer crash the application, the folders opened in the menu are remembered.

## 1.6.0-beta.6

- Fix (desktop application): the small buttons (copy, show) of the key panel were pressed to the left of their boxes; the choice of the number of operators in Settings was stretched over the whole width with four buttons and is as wide as its buttons now.

## 1.6.0-beta.5

- Fix (desktop application): **the key file is open in all windows**: unlocked in the main window, it was locked in a terminal, RDP or Assistant opened in a window of its own. The application now keeps the open vault in its memory (`GET/PUT/DELETE /app/vault/live`, never on the disk), the windows follow it, and a lock in one window locks all; the auto-lock counts from the last use anywhere.
- Fix (desktop application): **pasting files into RDP with the mouse** (the context menu of the remote desktop, the button "Paste" there) pasted the old clipboard of the remote computer: the files are now offered to it when the window gets the focus or is clicked and the clipboard of this computer holds new files (up to 32 MB, once, never the files that came from the remote computer; `own` in `POST /app/clipfiles/read`). The reading of the clipboard on macOS is one call now.
- Fix (desktop application): a paste of files into RDP that came without the key (the menu, the context menu) did nothing; it is the same paste now, and the menu "More" has an item "Paste the files of this computer", which says when the clipboard holds no files.

## 1.6.0-beta.4

- Change (desktop application, server, agent): **the files through the clipboard of the Assistant are removed** (the frames 9 to 11 and 24 to 28, the helper code, the audit entry `assistant.files`); they stay in the remote desktop (RDP) and in the file manager. The text clipboard of the Assistant is as it was.
- Fix (desktop application): pasting files into RDP sent the paste key after a fixed 200 ms, which could be before the remote computer had the list of the files; now it is sent when the remote computer has accepted the list (the answer of RDP).

## 1.6.0-beta.3

- Change (desktop application): **one key panel** in the web resource, in the remote desktop (RDP) and in the Assistant (`keys/KeyPanel.svelte`; the list `KeyPicker` is removed): the button is active at any moment, the panel has the keys that fit and the card with the login and the password to copy, and the buttons that fill the form or type the text (RDP: the sign-in form before the connection; Assistant: the sign-in and UAC screens). In "Files" with two panels the other computer is on the left, the server of the window on the right.
- Fix (desktop application): drop-down lists no longer open past the edge of the window (they choose down or up by the room, and scroll when it is short); with two panels in "Files" each list scrolls; "Assistant: watch" from the context menu of the dashboard and of the Console opens as a tab of the Console (with an eye icon), not as a separate window.
- Fix (desktop application): **files through the clipboard did not work on a Mac**: the files from the computer were put on the clipboard as an AppleScript list, which Finder does not paste (now file addresses of `NSPasteboard`), and the files copied in Finder were not always seen by the page in the paste event. Now the application reads the clipboard of the system itself (macOS, Windows, Linux; `POST /app/clipfiles/read`, `GET /app/clipfiles/out/{id}/{index}`) at Cmd+V in the RDP and Assistant windows, and the paste event is the second way.

## 1.6.0-beta.2

- New (desktop application, server, agent): **files through the clipboard of the Assistant** (Windows computers, the modules "Assistant" and "Files"), with no menu: Cmd+V of files copied in Finder or Explorer puts them on the clipboard of the computer and pastes them there; Cmd+C of files copied on the computer offers them to the application, which puts them on the clipboard of this computer. New frame types 9, 10, 11 and 24 to 28 (`internal/assist/files.go`), the helper writes the pasted files under `ProgramData\Linager\paste` and uses the clipboard format of Explorer (`agent/assist_files_windows.go`). The panel passes these frames only for who has the module "Files" and counts the bytes against what was announced; every finished batch is in the audit log (`assistant.files`). 512 MB and 2000 files at most; 32 MB are taken at once, more after a question.
- New (desktop application, server): **files go through the clipboard of the remote desktop (RDP)**, with no menu: Cmd+V / Ctrl+V of files copied in Finder or Explorer sends them to the remote computer, and files copied in the remote Explorer are put on the clipboard of this computer to be pasted into a folder (new package `app/internal/clipfiles`; AppleScript on macOS, PowerShell on Windows, `wl-copy` or `xclip` on Linux). It needs the module "Files"; 32 MB are taken at once, up to 512 MB after a question, over 512 MB or 2000 files not at all. The application reports the transfers to the audit log (`desktop.files`, `POST /api/servers/{id}/desktop/files`). The IronRDP library is raised to 0.8.0 (client) and 0.12.0 (core).
- New (desktop application, server): **two panels in the file manager**: the second one shows the disk of this computer or another server; files and folders go between them by dragging or with "Transfer to the other panel". The application does the copying (new package `app/internal/xfer`: streamed, with a progress bar and "Cancel", a question when a name is already there with the choice to answer for all the rest, and a file is written whole or not at all). Two servers copy through the Linager server, not through the computer of the person (`POST /api/files/relay`, the module "Files" and both servers, `files.relay` in the audit log). New local calls `/app/fs/*` (the disk, absolute paths only) and `/app/xfer*`. Not done yet: copying files into the Assistant and RDP windows.
- Fix (CI): the linter of the CI was red since 1.5.4 (a test file with open permissions on purpose, one unused function, one unchecked error in a test); all five are fixed.
- Change (agent, Windows): **the notice on the computer shows the logo of Linager** (the pixel one) in its head, and the folded square is the logo with the number of the connected on a badge and a green dot, instead of a drawn monitor.

## 1.6.0-beta.1

- New (desktop application, server): **a user can be turned off without being deleted** (Settings → Users, "Turn off", confirmed): nobody can sign in with the account, its sessions and open connections end at once, and its role, access, keys and history stay; "Turn on" brings it back. Your own account and the last administrator who can sign in cannot be turned off. The sign-in says the account is turned off (only after a right password). `user.disable`, `user.enable`, migration `00035`.
- New (desktop application, server, agent): **the notice on the computer**: a user's option "Notice on the computer" (Settings → Users; an administrator's own in Settings → Profile, where the name can be changed too). While such a user is connected to a Windows computer through the Assistant, a window in the bottom right corner of its screen says "Connected to you" with the names, the mode (control or watch) and the time; it cannot be closed, it folds into a square with a monitor and unfolds with a click. One window per session even with several Assistants. New frame type `TypeNotice`. Windows only. The window can be looked at without a server with the hidden command `linager agent notice-demo`.
- Change (desktop application): **the key panel of a web resource**: the key button of the route is always active (it was grey while the page had no login form) and opens under itself a list of keys with the card of the chosen one: the login and the password with copy buttons (the password is hidden, an eye shows it), the note, and the buttons "Login only", "Password only" and "Sign in", which are off when the page has no form. A copied login or password is taken out of the clipboard after 30 seconds, unless the clipboard holds another text by then. A locked vault shows the window of unlocking the other lists have.
- New (desktop application, server): **web resources have folders**: the field "Folder" in the window of a resource (by default the folder of its server, as before), and in Settings → Folders the resources lie in the tree beside the servers and are moved with the mouse or the menu (`PUT /api/web/resources/{id}/folder`, `web.move`, migration `00034`). A folder only orders the list: the access is still given to the resource itself. A deleted folder gives its resources to its parent.
- New (desktop application): **a click on the key of the route of a web resource opens the card of its certificate**: how it is judged, to whom and by whom it was issued, until when, the fingerprint with a copy button, and whether the fingerprint is the pinned one.
- New (desktop application, server): **a user has a name next to the login**: it is asked for when a user is made (Settings → Users), shown in the list and changed with "Role and access" (`PUT /api/users/{id}/name`, an administrator, `user.rename` in the audit log; migration `00033`). Users made before it keep an empty name and are shown by the login. The name is for the places where a login says little (the notice on the computer that somebody is connected, which is still to be done).
- New (desktop application, server): **the Assistant can be opened to watch only**: the item "Assistant: watch" in the menu of a server shows the picture and the pointer of the computer, and nothing of what the person does reaches it (the mouse, the keys, the typing of a key of the vault, the clipboard); the server drops such frames itself. A new module of an operator, `assistant_view` ("Assistant: watch"), is given in the access editor next to `assistant` (control); an administrator has both. The window counts in the limit of operators; `assistant.open` has `watch`.
- Change (desktop application): **the state badge "no issues" is "OK"** (in Russian "ОК").
- Fix (desktop application): **the badges of the list of servers looked unlike those of the cards**: the icon of a state (a reboot, updates, images, a failure) was grey and shifted in the rows, and the badge of the system (L, W) was stretched sideways. They are the same as on a card now; the icons of the web resources in the list of the Web are in the middle of their tiles.
- Change (desktop application, server): **"Operators in one session" of the Assistant is one setting of the whole system** (Settings → Connection, an administrator), not a setting of each computer. The values that were set per computer are reset to one (migration `00032`); the change is recorded in the audit log (`assistant.operators`). The block "Assistant picture" is gone from the tab "Management": the picture is set in the window of the Assistant.

## 1.5.6

- Fix (desktop application): **the terminal copied only a word, never a long selection**, from the menu or with the shortcut. The selection of the terminal is its own (xterm keeps it), and the page selected the text of the rows as well and copied that. The rows are not selectable as the text of the page any more, Cmd+C (Ctrl+Shift+C off a Mac) copies the selection of the terminal whole, and the right button opens a menu of the terminal (Copy, Paste, Select all) that does not touch the selection.
- Fix (server): **a download, a zip or an upload of files went on after the sign-in that began it was gone** (a person who was signed out, or whose device was refused, kept receiving the file). Transfers are tied to their session like a terminal, and are closed at once or within five seconds; an upload gets "unauthorized".
- Fix (desktop application): **the secret of the address of a web resource could reach the resource in the `Referer`** of a request whose page was named by the address it was opened with. The proxy now takes the secret out of the `Referer` it passes on, by name and by value.
- Fix (agent, tests): **`go test ./agent/` restarted the live agent** installed on the same machine (and stopped its timers). Everything that reaches the init system (the restart of the service, the timer of the rollback) is behind a hook that `TestMain` turns off for the whole package.

## 1.5.5

- New (desktop application): **the sidebars of the Console, of the Servers and of the Web can be made wider or narrower with the mouse**: drag the right edge (180 to 520 pixels, and the page on the right always keeps its room); what is on the right changes with the sidebar at once, also over a page of a web resource. The arrows move the edge by 16 pixels, a double click puts the width back; it is one width for the three sidebars and is remembered.
- Change (desktop application): **the badge of the system is one letter, L or W,** in the Console, on the dashboard (cards and rows), on the page of a server and in the folders of the settings; the full name is in the tooltip.
- Change (desktop application): **a web resource in the sidebar of the Console no longer names its server** (it took a lot of room); the server is in the tooltip next to the address.

## 1.5.4

- Change (iOS): **the page of a server has no bar at the bottom.** The sections (Overview, Metrics, Files, the pages of management) and the ways to connect are the icons of a narrow panel under the page, opened by a swipe from the left edge to the right or by the button next to the cross; the icons of Updates and Docker have a badge with the number of packages and images to update. Inside a folder of the Files the swipe goes back one folder as before. The placeholders "Network", "Firewall", "Security" and "Users" ("soon") are gone from the page until the sections come.
- Fix (iOS): **the phone put more load on the server than the desktop application.** The page of a server asked for the detail and the last hour of the metrics every 5 seconds and again at every refresh of the dashboard; the dashboard asked for the flags of the agents (an administrator's call that an operator got refused) with every live event. Now the overview is read every 15 seconds and on the news of the dashboard (not more often than every 5 seconds), the chart of the last hour once a minute and only while the overview is shown, the tab Metrics every 30 seconds, the list of files every 15 seconds, the flags of the agents every 30 seconds and only for an administrator.
- Fix (server, desktop application): **a terminal, a remote desktop, the Assistant, a tunnel of a web resource and the stream of events kept working after the sign-in that opened them was gone.** An administrator who signed a person out, refused or removed their device, removed them, reset their password or took a module away still saw them at work in a terminal. These connections are now tied to their session: a sign-out, a new or reset password, a removed user and a refused or removed device close them at once, and every five seconds each of them asks whether its session stands and whether the role, the server, the module or the web resource it needs is still given (a change nobody announced is found in five seconds). An error of the database never closes a connection.
- Change (server): **a session ends 30 days after the sign-in, however often it is used.** The sliding seven days stay; the renewal no longer goes past the 30 days (no new column, the age comes from `created_at`), and the sessions that are older are deleted by the nightly clean-up. A stolen token does not work for ever any more.
- Fix (desktop application): **another resource that is open could send requests to a web resource with its cookie.** The cookie of the gate of a resource goes with every request to its address, and a browser does not tell the ports of a host apart, so a form or a script of another open resource could post to it; the proxy even replaced the `Origin` by its own. The gate now lets in only what the page itself or the application sends (`Sec-Fetch-*`, and `Origin` where the web view has none).
- Change (desktop application): **the cookies of a web resource are kept apart from those of the other resources.** A cookie that the page may read gets a prefix of its resource, a script puts the page's `document.cookie` right (the prefix is hidden), and the resource gets only the cookies with its own prefix; the cookies it may not read still never reach the page. The asynchronous `cookieStore` is not offered to such a page.
- New (server, agent, desktop application): **the certificate of an https web resource is checked.** The dialog of a resource has "Pin the certificate" (the default for a new one: only the fingerprint that was accepted gets requests; the button "Check" shows the certificate the agent reads, with who it was issued to, by whom, until when), "Verify against trusted authorities" and "Do not check (unsafe)". Resources that were saved before keep "Do not check", with an amber badge on the route, until an administrator changes them. A certificate that is not the accepted one is refused by the check of the agent (`cert_changed`, `cert_untrusted`) and by the application, with a screen that says why. Migration `00031`.
- Fix (agent): **the one-time code of an install link was handed to any server by a Windows agent installed without `FINGERPRINT`.** Without a fingerprint the service has nobody to compare the server with, so it keeps the code in its file and the computer is confirmed with the key and the check code, as before.
- Fix (server): **the private keys and `server.yaml` that came back with open permissions** (from a backup, a copy by hand) **were used as they were.** At start the server closes them to 0600 and says so in its log.
- Change (server): **an operator and an auditor get only the folders that concern them** (the ones they were given, the ones their servers and web resources stand in, and the ones above those), not the names of all the folders.
- Docs: **the documentation has no trace of the web interface any more.** The README and the site (the landing, the introduction, the sidebar) tell about the application; the page on a reverse proxy is gone; the security page no longer promises headers and an `X-Forwarded-For` address that the server does not send, and lists the known limits; the architecture is brought to the present state. The screenshots of the old interface are still on the landing page.

## 1.5.3

- New (desktop application, server): **the web resources of an operator are given in the form of the user**: next to "Servers", "Tags" and "Modules" there is the button "Web resources" with a window of choice (name, icon, server; a search for a long list). It is the same list that the window of a resource keeps, so a change in either place shows in the other; an application of an older version that does not send the list leaves the resources as they are, an empty list takes them off, and a user who becomes an auditor loses them. The audit entry of the user has the number of resources.
- Change (desktop application, server): **the autorun command of the terminal has a switch of its own.** The switch off: the command stays saved (it comes back when the switch is turned on) and the terminal opens without it; before, the only way to turn it off was to empty the field. A server that has a command keeps running it. The audit entry `server.autorun` has `enabled`; an older application that sends only the command turns the switch on with a command and off with an empty one.
- Fix (agent): **tmux, screen and everything the person left running in a terminal were ended by a restart of the agent** (an update, `systemctl restart linager-agent`), because they lived in the control group of the service. The shell of a terminal is now started in a systemd scope of its own, so a restart closes the windows (as the loss of any connection does) but leaves `tmux attach` the sessions. Where `systemd-run` is not usable the shell starts as before. A reboot of the host still ends everything. Several terminals of one server (up to 3, from any clients) were possible already; they are separate shells, and `tmux` is how to share one screen (docs/en/modules.md).
- Fix (desktop application, macOS): **a window opened from a window on the full screen** (the terminal, the files, the manager, the editor, the settings, the note, the remote desktop, the Assistant) **was itself opened on the full screen** (in a Space of its own). It is now an auxiliary window of the full-screen one: it opens at its usual size, over it. Opened from a window that is not on the full screen, a window is as before. The remote desktop and the Assistant opened from a full-screen window cannot take the whole screen by themselves (the picture still fills the window).
- New (agent, server, desktop application): **the intermediary for Windows servers.** The agent module `proxy` is on the Windows agent too (the stream and the check of an address are the same; the answers "connection refused", "no route to host" and the like are told from the words of Windows too), the settings of a Windows server have the section **Intermediary**, and its resources can be added and opened as those of a Linux server. The Windows agent must be updated (the settings say so while it is old).

## 1.5.2

- Change (desktop application): **the binding of a key shows only what its type fits**: "RDP" the servers with RDP, "UAC" the servers with the Assistant (Windows and Linux with a graphical console), "Web" only the web resources (a key can now be bound to a resource and is offered first in its login form), "Any" every server; the folders are all shown. A change of the type takes off the bindings that the new type does not fit.

## 1.5.1

- New (desktop application): **a link of a web resource that asks for a new tab** (`target="_blank"`, Ctrl/Cmd or the middle click, a GET form with such a target, `window.open` after a click) **opens a new tab of the Console of the same resource** with that page; before, a window of its own had no way to the resource. A link to another site goes to the browser of the system. The proxy of a resource serves all its tabs and stops with the last one; the button "Refresh" of a tab reloads the page that tab is on (also a route of a single-page interface), not the first page of the resource.

## 1.5.0

- New (server, agent, desktop application): **web resources through an intermediary** ([docs/en/web.md](docs/en/web.md)). A web interface that only one server can reach (Grafana on `127.0.0.1`, Portainer, a router of the office) is opened from the application through the Linager server and the agent of that server, with nothing opened on the network. The section **Web**, the mode **Web** of the Console with the route of the connection, favorites, the key type **Web** and the key button for the login form, zoom and "Fit to width", 90+ icons, the badge of the scheme, "Open in the browser" for pages that need the whole window. The access is given to each resource separately (only administrators add and change them); the agent module `proxy` (Linux) with an optional list of allowed addresses; the settings of a server are a window with a sidebar (Tags, Autorun command, Tray, Intermediary).
- New (desktop application): **sign-in of a web resource in the frame**: HTTP Basic and Digest (MD5, SHA-256) are asked by a form of the proxy (the web view has no window for it), the form is filled with a key like any login form; a redirect from http to https gets a page with the address to put into the resource.
- New (desktop application, server): **several operators in one session of the Assistant (Windows)**: "Operators in one session" (1–4) on the tab Management; everybody sees and controls, every window shows "Also in the session".
- Change (desktop application): **the dashboard has the tree of folders** on the left (the select of a folder and the view "Cards" are gone: compact cards and rows are left); the sidebars of the Servers and of the Web look as the sidebar of the Console; the empty Console says what each mode opens.
- Change (desktop application): **the blocks of updates in Settings never wrap** (the application, the server, the agents); the table of the agents has fixed columns and four states with a mark (in progress, up to date, an error, an update to take).
- Fix (desktop application, server): **a device removed from the trusted ones (or refused) signs the open application out at once** (the event `signedout` on the live stream, and any 401 in an open application leads to the sign-in screen).
- Fix (desktop application): the button "Fit to width" after a change of the scale; pages of old devices that did not open (cookies that their own pages set); the dialog of a resource that did not enable "Add".

The details of every step are in the sections 1.5.0-beta.1 … 1.5.0-beta.9 below.

## 1.5.0-beta.9

- New (desktop application, server): **several operators in one session of the Assistant (Windows).** The tab "Management" has "Operators in one session" (1–4, one by default and always one on Linux). Everybody sees the screen and everybody may control it; each has a stream and a helper of their own (their own picture; the load and the traffic grow with the number of windows). Every window shows "Also in the session: logins". Without the setting a second window is refused as before. Settings `sessions`, the frame `Peers` (8), audit `assistant.open` has `others`.
- Fix (desktop application, server): **a device removed from the trusted ones (or refused) did not sign the desktop application out**: the sessions were deleted on the server, but an open application only found it out when a request failed, and then showed an empty page. The server now says so on the live stream (`signedout`, only to that device) and the application goes to the sign-in screen at once with the reason; a 401 (or `device_denied`) of any request in an open application does the same.

## 1.5.0-beta.8

- New (desktop application): **HTTP Digest sign-in of a web resource** (Apache with `mod_auth_digest`, many devices): the page ended as the bare "Unauthorized" because the proxy knew only Basic. The same form (with the key button) now serves Digest too; the proxy signs every request (MD5, SHA-256, `qop=auth`) and signs again when the nonce has run out. NTLM and Negotiate are not supported.
- Fix (desktop application): **the form of the Basic sign-in** is shown also when the web view sends no `Sec-Fetch-*` headers: a request that asks for HTML is taken for a page.
- Fix (desktop application): **a resource that redirects from http to https** (or to another port of the same host) went round in a circle: the redirect came back to the proxy. The proxy now shows a page with the address to put into the resource.
- Change (desktop application): **the sidebars of the Servers and of the Web look as the sidebar of the Console**: the same width, header, rows and folders (the header of a group with a chevron and the number), and flush with the edges of the window.
- Change (desktop application): **the table of the agents in Settings**: the marks of the states are plain icons without a frame (a check, a cross) and stand straight; the new state **"Update available"** (a triangle with "!", orange); the button "Update" no longer carries dots after it (its column was too narrow).

## 1.5.0-beta.7

- Fix (desktop application): **a web resource with HTTP Basic sign-in** ended as the bare "Unauthorized": the web view does not show its window for a name and a password in a frame. The intermediary now shows its own form ("Sign-in needed", in the language of the system) in place of the answer 401, keeps the name and the password in memory while the resource is open and sends them with every request. The key button of the resource works on this form like on any other (Keys, "Use for" Web or Any): the login, the password, or both and the button. A wrong password brings the form back with a note. Digest and NTLM are not supported.

## 1.5.0-beta.6

- Change (desktop application): **the dashboard has the tree of folders on the left** ("All servers" on top, the folders with the number of servers, "No folder" at the end; folded folders are remembered; no tree when there are no folders). **The select of a folder above the servers is gone, and so is the view "Cards"**: what is left is the compact cards and the rows (the old choice opens the compact cards).
- Change (desktop application): **the blocks of updates in Settings are compact and never wrap.** The application, the server and the agents have one line per row at any width of the window: a long text has a short twin, the less important facts go away in the order of their weight, the rest is cut with dots. The controls of the agents are one compact line with a gap above the table. The table of the agents has fixed columns and three states with a mark (in progress, done with a check, error with a cross) instead of the words and the steps; the details are in the hint over the state.
- Change (desktop application): **the empty Console says what the mode opens**, with the icon of the mode (it was one text about a server and a terminal for all): the terminal, the remote desktop of a Windows computer, the Assistant, a web resource; the favorites have a universal text ("Pick a record from the favorites").
- Fix (desktop application): **the button "Fit to width" stopped working after a change of the scale.** It computed the width from what the page said at the current scale, and at another scale that is not the width of the page (at 50% the window of the page is twice as wide and nothing overflows). Now the button always fits again: the scale goes to 100%, the page is asked to measure itself (a new message `measure`; the page also reports a change of its window at once, it waited for a timer before) and is fitted by that. It no longer switches the mode off when it is pressed twice.

## 1.5.0-beta.5

- Fix (desktop application): **the buttons "edit" and "delete" of a resource** were not centred vertically in the row of the list.
- New (desktop application): **"Fit to width", on by default.** The page tells how wide it needs to be, and a page that scrolls sideways is made smaller until it does not (down to 25%), whenever it says so. A scale chosen by hand (−, +, 100%) turns it off; the button (it shows when it is on) turns it on again and fits the page at once.
- New (desktop application, server): **more than 90 icons for a resource** (it was 24), and the block of icons in the dialog scrolls (the list is the same in the application and on the server).
- New (desktop application): **the badge of the scheme** to the right of the globe in the route of a resource: a key and a dot, **green for https and red for http** (with http a password goes unencrypted from the server to the resource).
- New (desktop application): **"Open in the browser"** in the route of a web resource: the same page in the browser of the system, for a page that does not work in a frame.
- Fix (desktop application): **pages of old devices (a Cisco switch) that did not open** ("blank blue page"). The proxy did not pass on the cookies that a page sets itself by a script, and kept from the page the cookies that its scripts read; now a cookie that is not HttpOnly goes to the page too (without the domain and Secure), the cookies of the page go on to the resource, and the proxy opens at most 6 connections at once, as a browser does, because a small web server of a device does not take more. This is a guess at the cause: if the page still does not open, try "Open in the browser" and tell what you see.

## 1.5.0-beta.4

- Fix (desktop application): **the folder in the badge of a server in the section Web** had a frame around its name (its class `.fp` is the bordered box of a fingerprint); it is plain text next to the name of the server now.

## 1.5.0-beta.3

- New (desktop application): **the key type "Web".** A key can be made for the login form of a web resource (Keys, "Use for": RDP, UAC, **Web**, Any); the key button of a Web tab offers the keys Web, Any and RDP, and a Web key is not offered for the remote desktop or a prompt. In the file a Web key is written as an ordinary "any" key with the mark `web` (the version of the file stays 1), so **the iPhone application and older versions still open the file** and show it as "Any" (an older desktop application saves it back as "Any" without the mark).

## 1.5.0-beta.2

- New (desktop application): **the login form and the key in a web resource.** The proxy puts a small script into the HTML pages of a resource; it finds the field of the password, the field of the login before it and the button that signs in (also a form that appears later), and says to the application whether a form is there. Then the **key** button at the right edge of the route (grey while there is no form) opens the list of the keys of the open vault and for each key **login**, **password** and **sign in**; the values go in as a person's typing (forms of Vue, React and Angular see them). Nothing is bound to a record, so every user uses their own vault, and nothing about the form or the key is kept on the server. Web keys are the types *Any* and *RDP*. The pages are changed in nothing else (only HTML pages that come unpacked and are smaller than 4 MB get the script); the script is served from the address of the resource itself, so the policy `script-src 'self'` of a page lets it run.
- New (desktop application): **zoom of the page of a web resource**: **−**, the scale (a click returns 100%) and **+** next to Refresh, from 50% to 200%, kept for each resource.
- Fix (desktop application): **the dialog of a resource did not enable "Add"** when the server looked chosen: the list showed its first item while the value was empty. An empty choice has its own item ("Choose a server") now, and a single server is chosen at once.

## 1.5.0-beta.1

- New (server, agent, desktop application): **web resources through an intermediary** ([docs/en/web.md](docs/en/web.md)). A web interface that only one server can reach (Grafana on `127.0.0.1`, Portainer, a router of the office) is opened from the application through the Linager server and the agent of that server, with nothing opened on the network. A new section **Web** in the top bar: on the left the servers whose intermediary is on, in their folders; on the right the resources (name, icon of the Lucide set, server, address, availability), with **Add**, **Edit**, **Delete** and **Check** (administrators add and change). Migration 00029 (`servers.proxy_enabled`, `proxy_allow`, `web_resources`, `web_resource_access`, `web_favorites`).
- New (desktop application): **the mode "Web" of the Console** is on (it was a grey placeholder): the resources stand in the folders of their servers, a click opens a tab with the icon of the resource, and under the tab **the route of the connection**: this computer, the server as a badge, the resource, with dashes that move while it connects and reloads, a line that breaks where the way is closed, and the button **Refresh** at the right edge. The page is a frame on a local address of the application behind a small proxy (Host, redirects, cookies kept outside the page, `X-Frame-Options` and `frame-ancestors` taken off); the bytes go through a tunnel (`stream` "proxy" of the agent) and the pages are not changed.
- New (server): **the access to a resource is given to each resource separately**: only administrators add, change and remove resources; an operator opens the ones it was given by a list of operators in the resource (the access to a server neither gives nor needs it; with nobody marked only administrators see it). Every opening and change is in the audit journal. **Availability**: the agent makes a GET (command `proxy.check`), once a minute, when a resource is opened and by the button; 2xx and 3xx is "available", any other code is shown as it is.
- New (agent): **the module `proxy`** (Linux; on in `agent.yaml` by default; up to 64 streams at once): a TCP connection to the address of a resource, and the check. An **optional list of the allowed addresses** per server (`host:port`, `host`, an address or a network): by default there is none and every address is allowed; the agent refuses what is not in the list (`proxy_denied`) and connects to the address it has checked. The address always comes from the record of the resource on the server, never from a client.
- New (desktop application): **the settings of a server are a window with a sidebar**: Tags, Autorun command, Tray and **Intermediary** (the switch, the resources that go through the server, the optional "Limit the addresses"). The intermediary is not offered for Windows servers.
- New (desktop application, server): **web resources in the Favorites** (`PUT /api/web/resources/{id}/favorite`): a resource is marked in the menu of its row, the mode Favorites lists them with the records of the other modes.
- Change (CI): the tests of the web resources (`src/lib/web/`) run in the workflow of the application.

## 1.4.0

- New (desktop application): **the rail of the modes in the Console.** A vertical block to the left of the list, icons only (the name and the number of the records are in the tip on hover): Favorites (gold star), Terminal, RDP, Assistant and Web (a red globe, not active yet). It replaces the switch with numbers at the top of the list.
- New (desktop application, server): **favorites.** "Favorite" in the menu of a record of the Console (a chosen one is highlighted) marks a server in a mode; the Favorites mode of the rail lists the marked records, the other modes mark them with a small star. They are kept on the server for the user (migration 00027, `GET /api/favorites`, `PUT` and `DELETE /api/servers/{id}/favorites/{mode}`), so every client of the user shows the same ones.
- Change (desktop application): **the section "Dashboard" is called "Servers"** (with the server icon).
- New (server, desktop application): **"Autorun command" in the settings of a server** (administrators). The server types it into the shell (Linux) or PowerShell (Windows) as soon as a terminal of the server opens, on every client (migration 00028, `PUT /api/servers/{id}/terminal-autorun`). It is in the audit log as `server.autorun`.
- Change (desktop application): **the folder chosen on the Servers page is kept** when you go to the Console and back (and after a restart); it is forgotten when the folder is deleted.
- Fix (desktop application): the labels of the network chart showed `srv.chart.rx` and `srv.chart.tx` instead of text; the first row of its statistics had no name, the "avg" and "max" of its header were not translated.
- Fix (desktop application): **the last line of the terminal is no longer cut** (FitAddon takes off the padding of the `.xterm` element only, and the padding was on its parent, so it counted a row too many).
- Fix (CI): the tests of the Console (`src/lib/console/`) were not run by `make test` and the app workflow; they are now.

## 1.3.0

- New (iOS): **the sections of a server for Windows computers**: Services, Processes, Disk and Updates (Windows Update), the ones the Windows agent has (Docker and the journal are Linux only). Processes are named by their `.exe` (a Windows command line has spaces and backslashes), "End" ends one process and "End with its children" the whole tree, the disk cleaning knows the Windows kinds (temporary files, the cache of Windows Update, the Recycle Bin, Delivery Optimization, dumps, Windows.old). Windows Update searches for minutes (the phone waits as long) and installs with a mark of the state on every update, read from the lines of the installation log (`WinUpdateStreamParser`; the same marks as the packages of apt). Tests: `WinUpdateStreamTests`, `ServerManageConnectionTests`.
- Change (iOS): **updating the packages has no window with the output of the terminal**: every package shows its own state as an app does in the App Store (waiting, updating, a tick when done, a cross on an error), over them a bar "Downloading" or "Installing" with the percent and a count, and the result when it ends. The states come from the events of the agent that the desktop application uses too (`AptStreamParser`, tests `AptStreamTests`); a job that was started earlier is picked up when the page is opened.
- Change (iOS): the state badges of the header of a server stand on a line of their own under "Online", the tags under them; the sections of "More" are in named groups (System; Care and upkeep; Network and security). On the page of a server the button at the top left is a cross ("Close") on every tab: it closes the page; inside the folders of the Files tab the arrow of the system goes up one folder, with the name of the folder above on it, so the two no longer look alike. (An attempt to open the page of a server as a pushed page with the back swipe of the system was taken back: it closed the page when the Files tab was opened and, in one build, crashed. The page is a full-screen cover as before.)
- Change (desktop application): **Settings → Devices is a list of compact rows**, not a table that was wider than the window: the device and its badges on the first line, the user, the versions, the IP and the time under it, the buttons ("Approve", "Deny", name, remove) always in view; a device that waits is highlighted and stands first.
- New (iOS): **restart and remove the server** in the "…" menu of the page (administrators). Face ID or Touch ID is asked at once when the phone has them; without them (or with "Type the name of the server") the name of the server is typed, as in the desktop application. A removal asks whether the agent is removed from the computer too.
- New (iOS): **the sections Services, Processes, Docker, Journal, Disk and Updates** on the page of a server (More), for the modules the agent has and the rights of the account: the lists refresh every 5 seconds, the actions are confirmed where they are dangerous, the journal and the jobs of the updates run as live streams. Tests: `ServerManageModelTests`, `ServerManageConnectionTests`, `LogStreamTests`.
- Change (iOS): **the minimum iOS is 26.0** (it was 27.0). The application uses nothing that only iOS 27 has, so it is built with Xcode 26 too: the macOS runner of GitHub has Xcode 26.6, and the release workflow can now build the IPA there. The look is the same (the glass of iOS 26); it was tried on iOS 27 only.

## 1.2.0

- New (server): **devices and their confirmation** ([docs/en/devices.md](docs/en/devices.md)). Every application that signs in (the desktop application, the iPhone application, later Android) has a device with a secret token of its own (`X-Linager-Device`, only the hash is kept) and says what it is (`X-Linager-Client`: platform, version of the application and of the OS, model); the server lists them with the last IP taken from the requests. An administrator may turn on the confirmation (`PUT /api/devices/gate`, off after the install): then every new device waits (`approval_pending`; it may only ask who it is and sign out) until an administrator approves it (`/api/devices/{id}/approve`, `deny`, `DELETE`, a name by `PUT`), a refused one cannot sign in, a client with no device cannot sign in at all, and the cookie of a session works only together with the token of its device. It is turned on only from a device that is approved by that very request, with the choice to keep the open sessions or sign everybody else out. The way back for a lost device: `linager server devices list|approve <id>|off` (no restart). Everything goes to the audit log (`device.*`). Migration `00026`. Tests: `TestDevicesConfirmation`, `TestDevicesGateKeepsOrCutsOpenSessions` and the unit tests of `devices_internal_test.go`. The desktop application and the iPhone application get their part in the next stages.
- New (desktop application): **Settings → Devices** and the device of the application. The application makes a token of the device at its first connection to a server (the key store of the system, one per server; a file with the rights 600 where there is none) and sends it with every request together with its platform, version, the version of the system and the name of the computer; the interface page never sees it. The section shows the table of the devices (the device and its own name, the user, the versions, the last IP, the last activity, the state) with the switch of the confirmation, "Approve", "Deny" and "Remove"; a dot on the gear and a toast tell of a new device. A device that is not approved yet gets the screen "Waiting for approval" after the sign-in (it goes on by itself), a refused one is told so at the sign-in. Tests: `TestDeviceTokenIsMadeOnceAndKept`, `TestDeviceHeadersGoWithEveryRequest`, `TestTheApplicationIsADeviceOfTheServer` and `devices.test.mjs`.
- New (release): **the IPA of the iPhone application is part of a release.** The workflow `ios-release.yml` (called by `release.yml`, a macOS runner) runs the tests of the logic, builds the RDP core and the application without a signature and attaches `linager-ios_arm64.ipa` to the release, with its line in `SHA256SUMS` (signed with the other files). The version of the application is the number of the tag without the pre-release part, the build number is the number of the run (`IOS_MARKETING_VERSION` and `IOS_BUILD_NUMBER` of `ios/build-ipa.sh`). The job checks that the runner has the iOS 27 SDK and says so plainly when it has not; a failure of it does not stop the release (like the Windows agent and the desktop application). The manifest of the server is not changed: the phone does not update itself.
- New (iOS): **the device and the waiting screen.** The application makes a secret token of the device for each server (Keychain, this device only, erased with "Forget server") and sends it with every request and every WebSocket together with what it is (the platform, the version and build, the version of iOS, the model). When an administrator has turned on the confirmation of devices, a phone that signs in sees "Waiting for approval" (it asks "who am I" every three seconds and goes on by itself when approved, also after a restart); a refused or removed device goes back to the sign-in with the reason. Tests: `DeviceModelTests`, `DeviceConnectionTests` (the headers on requests and sockets, the pending and refused devices over a real TLS connection) and `AppModelDeviceTests`. The test of the live events no longer depends on how fast the machine is.
- New (iOS): **file operations on the page of a server.** In Files: a text editor (up to 1 MB; the save sends the time of the version that was read, a file changed on the server meanwhile is not wiped silently: overwrite or reload), new file and new folder, upload of files from the Files app and of photos and videos from the library (with progress, up to 512 MB), rename, copy and move into a chosen folder (a taken name: keep both or replace), delete with a confirmation, permissions (a grid of nine bits, setuid, setgid, sticky, the octal number, the owner and the group, recursive for folders, system folders read only). The data of the server page (overview, metrics, files) is refreshed every 5 seconds. No change of the server. Tests: `FileOperationsConnectionTests`, `FileModeTests`.
- New (iOS): **the Console mode and the mode bar.** The system tab bar at the bottom (Console, Dashboard; remembered). The Console is a tree of folders (any depth, fold by a tap, counts) with servers as a state dot and a Windows/Linux badge; a switch of the connection kind on top (Terminal, RDP grey until it is built, Assistant) decides which servers and folders are shown, with the rules of the desktop application; the "…" menu filters by system and status. Everything is remembered. Tests: `ConsoleTests`. Mockup `docs/design/ios/console.html`.
- Change (iOS): **the Assistant opens in order**: the phone turns to landscape first (a black screen with the name of the computer), then the connection starts, and the picture comes out of a soft blur and fades in as the black cover fades out.
- New (iOS): **the page of a server, the first stage (read only).** A tap on a row of the Dashboard (or "Server page" in the long-press menu of the Console) opens it with the system tab bar: Overview, Metrics, Files, More. Overview (state, rings, the network with a chart of the last hour, the network with a chart of the last hour, what needs attention, the system), Metrics (periods and charts from `api/servers/{id}/metrics`, a tooltip on a tap that the charts share or not, as the menu "…" says), Files (a page: folders as a stack, the way to the folder as chips, the order, hidden files, a search, quick places, the last folder remembered; a tap downloads and shows the file, a swipe or the menu of a row shares it or copies its path), More (the buttons to connect and the sections of the next stages). The page keeps itself fresh (every few seconds and on the news of the live stream), the note is Markdown, the events of the history are in the language of the phone. No change of the server. Tests: `ServerPageTests`.
- Change (iOS): **RDP asks for compressed pictures** like the browser client of the desktop application: 16 bits with lossy compression, the codecs of the server and the graphics pipeline (EGFX), instead of plain 32-bit bitmaps, which cost several times the traffic and the work of the computer and the server.
- Change (iOS): **the switch of the kind of connection in the Console and the filter of the Dashboard are drawn by the application in the glass of iOS 26** (a capsule of glass with a drop of glass that flows from one kind to the next, the bar rises while it is touched and the drop follows the finger; 44 pt tall, as the field of search; the same switch is the filter of the Keys) and scroll with the list and, reaching the header, stay under it, with no backing; the edge under the header is soft (no light border). The two buttons of the bar are one glass capsule. One set of sizes on every screen: cards rounded by 26 pt, boxes by 16, rows at least 48 pt (the sizes of the system apps of iOS 26). The large title that folds when scrolling stays. For that the two screens are drawn on a `ScrollView` (a `List` cannot pin a header in a grouped style) in the same look of cards. The sign-in button of the remote desktop is the large prominent button like the other forms.
- New (iOS): **the remote desktop (RDP).** The kind "RDP" of the Console (Windows with the remote desktop on): a sign-in form (login, password, domain, or a key of the vault of the type RDP or Any), then the screen of the Assistant with a native RDP client: IronRDP written in Rust (`ios/rdp`, pinned to a commit, a small C interface), RDCleanPath over the pinned WebSocket `api/servers/{id}/desktop`, NLA by NTLM. The picture, the mouse and touchpad, the keyboard (text of other alphabets as characters, Ctrl+Alt+End as Ctrl+Alt+Del). The build needs rustup (`brew install rustup`, the target `aarch64-apple-ios`). Not in the first version: the clipboard, sound, the change of the resolution. Tests: `RdpTests` (a real WebSocket over TLS with a stand-in core), the Rust tests of `ios/rdp`.
- Change (iOS): **the menus of the Assistant panel open in one place**: a glass sheet right under the capsule, as wide as the capsule, between the close and the fold buttons (not where a system menu puts itself). Every row has a symbol and the chosen one a check mark; a tap beside the menu closes it.
- New (iOS): **scrolling at the edges with the keyboard up.** The keyboard goes over the picture; the picture no longer follows the pointer (it moved all the time) but stands still, and when the pointer (the touchpad pointer, or a finger held in the zone) comes to the edge of what is seen above the keyboard, it scrolls that way, faster at the edge itself, as the "scroll at the edges" of the desktop application. Two fingers still move it by hand. Tests: `EdgeScrollTests`.
- New (iOS): **a theme of your choice** in "Account": system, light or dark.
- New (iOS): **a native iPhone application with the dashboard** (`ios/`, SwiftUI, iOS 27, portrait; read-only). Connect with the certificate pinned on the first connection, sign in with TOTP, the dashboard with the summary tiles, folders, filters, search, rows and cards, the compact state badges and the letter tags as in the desktop application, live data, the last data without a connection, a Face ID lock. It is built without a signature (`make ios-ipa`, `ios/build/Linager.ipa`) and installed with a sideloading tool; nothing is published. Tests: `make ios-test` (56 tests of `LinagerKit`, among them a real TLS connection). See [docs/en/ios.md](docs/en/ios.md).
- New (iOS): **the Keys and signing in with a key.** "Account" → "Keys": the personal `.lvault` file of the desktop application, picked in Files (read again at every opening, so the changes of the computer are seen), opened with the passphrase or behind Face ID, read only; the Argon2id and the file format are written anew in Swift and checked against files made by the desktop code. In the Assistant a sign-in, lock or UAC screen gets a key button with the keys of this server, its folder and all (Login, Password, Sign in), and after the sign-in the Assistant connects again by itself. Tests: `Argon2Tests`, `VaultTests`, `VaultKeysTests` (files and vectors made by the desktop's own crypto).
- New (iOS): **the Assistant.** Long-press a server row → "Assistant" (Windows, and Linux with a graphical console): the screen of the computer in landscape (the phone turns by itself and back), a glass panel with the keyboard, keys, mouse, scale, clipboard, monitor and quality that folds into a button that can be dragged, touches as a mouse (direct touch or touchpad, right click, drag, wheel, pinch), a glass key bar over the keyboard, the text of other alphabets through the clipboard, typing on the sign-in screen. The console session only. Tests: `AssistantTests` (the protocol, the scan codes, the tiles put together into a picture, a real WebSocket over TLS).
- New (iOS): **the terminal.** Long-press a server row → "Terminal": a full-screen shell (SwiftTerm, pinned at 1.99.4), an own key bar as a floating glass capsule with a round "hide the keyboard" capsule beside it (sticky Ctrl, repeating arrows, signs, Home/End/PgUp/PgDn, F1–F10), a pinch for the font size, "Connect again" after the connection closed, 30 seconds of grace in the background. For an administrator and an operator with the module "terminal"; the rights, the limit and the audit are the server's. Tests: `TerminalTests` (a real WebSocket over TLS). The top bar of the terminal has **snippets** (a tap types and runs, a swipe types only; the run is audited) and **a shell as another account** (the people of the server and root).
- New (server): **the second certificate fingerprint.** The server has an Ed25519 and an ECDSA certificate and a client gets the one it can verify; an iPhone (Apple's TLS) and Windows PowerShell get the ECDSA one, so their fingerprint was not the one the server showed. `linager server app-port` prints the line `Fingerprint for iPhone and iPad` and `GET /api/connection` returns `fingerprint_alt`. Tests: `TestKeysFingerprints`, `TestConnectionPortsAndMove` (the new field; needs PostgreSQL).

## 1.1.11

- New (application): **a folded sidebar of a server page marks with dots** the entries that need a look: updates of packages and Docker images (amber) and failed services (red), the colour of the counters that the open sidebar shows. A hover tells what it is ("Updates available: 12"). The counter of the updates has the same hint now.
- New (application): **a button "Copy" next to the name of the server in the dialog of a reboot**, so the name that must be typed to confirm can be copied. It is a small component (`CopyButton`) for other places too.

## 1.1.10

- New (application): **the Keys save by themselves.** Every change of a key is written into the open file half a second later, with no dialog and no "Save" button (the window says "saving…" and "saved"). The application writes through a temporary file and keeps the previous content beside the file as `<file>.bak`, and refuses to overwrite a file that was changed on the disk since it was read (it asks: overwrite, or save as another file). When a write fails the window says so and shows "Save the file". The auto-lock writes what is not written yet before it closes. The new endpoint is `PUT /app/vault/write`; the answers of open, last and save carry the fingerprint `sum` of the file. A browser in development keeps the button. Tests: `TestVaultWriteInPlace`, `autosave.test.mjs`.
- Change (application): **the settings sidebar, the sidebar of "Add server" and the list of the folders have icons**, the folders list as in the settings (a folder, an open one when something lies in it, "all folders"). The chosen entry of the lists is shown by the highlight, not by a tick.
- Fix (application): **the letter of a tag badge is centred for real.** The 1.1.9 fix moved it by a fixed pixel, which is right for one engine only; the web views of the system keep a different room above and below the baseline. Now the box of the letter is cut to the height of the capitals (`text-box: trim-both cap alphabetic`), so it is centred by the letter itself in any engine that supports it (Safari 18.2+, Chromium 133+).
- New (application): **the application remembers the mode of the picture for each server.** The Assistant (fit the window, stretch, 100%) and the remote desktop (the scale, and "change the resolution to the window") open each server the way it was left. It is kept in the preferences of the application, not on the Linager server. The remote desktop applies the remembered scale to a new connection, which used to start as "fit" every time.
- New (application): **the sidebar of the page of a server is remembered for all the servers.** Fold it on one and it is folded on every page of a server (and open again the same way). Also only in the application. Tests: `display-pref.test.mjs`.
- Fix (application): **"Window fits the picture" takes away the black bars** instead of growing the window to the real size of the screen. The bars are the room above and below (or at the sides) that the picture, kept in its proportions, does not take; the window shrinks (or grows) by exactly that, and the picture keeps the scale it had. With no bars the entry does nothing.

## 1.1.9

- Fix (application): **the letter of a tag badge was a pixel too high** in the badges of the cards and of the rows: the font keeps more room under the baseline than above the capitals, so the letter is centred on its ink now.

## 1.1.8

- Fix (application): **in the tab "Updates" the buttons of the agents wrapped one by one** ("Update all" fell to the next line alone, under the field "Order"). The two buttons are one group now: they stand in the line, or wrap together to the right.
- Change (application): **the fact "DB backup" is gone from the card of the server** in the tab "Updates": there is no such backup, so the fact was always empty.
- Fix (application): **the channel of the server updates is named in the language of the interface** ("Стабильный", "Бета"), as in the settings of the application; it showed the raw "stable" and "beta" in the tab "Updates" (the choice and the line "channel: ..." in the header).
- Fix (application): **the number of a session in the menu "Session" stood too high.** The row took the margin of the global class `.lead`; the number has its own class now and no margin.
- Note: **the tags on the dashboard come from the server** (the cards carry `tag_items` since 1.1.7). With an application 1.1.7 and a server that is older, the tags are not drawn: update the server (Settings → Updates) first.

## 1.1.7

- Change (application): **the tab "Updates" of the settings is redone** (the variant "summary and tabs", chosen from mockups at three window sizes). Up top the card of the server: the version, what is available, "Release notes" and "Update to X", and the facts as small chips (checked, migrations, backup, source, channel). Under it the tabs "Agents", "Cache", "History", "Terminal": one section at a time, no long scroll and no folds. "Check" is in the header. In a narrow window (container query) the less important chips fold under "Details" and the table of agents drops the column "Version" (it moves under the name).
- Change (application): **the tab "Application" has no explaining paragraphs** (the variant "two cards"). The card of the updates is the version, the badge "available · size" and one button, "What's new" folded, the channel as a switch, "Check" and the automatic check; the GitHub token is one folded line; the launch and the tray is one line. What the paragraphs said is in the "?" (hover or focus). A check that GitHub refuses and a failed update still show their messages.
- Change (application): **the tab "Profile" is compact** (the variant "rows that open in place"). One line of who you are, then three rows of 46 px: the password, the two-factor protection, the recovery codes, each with its status and one button. The form opens under its row, the three fields of the new password stand in one line; the codes (shown once) go in a grid of five columns. The closed page is about 170 px high instead of 700. Tests: `updates-layout.test.mjs`, `app-tab.test.mjs`, `profile-tab.test.mjs`.
- Change (application): **the menus of the Assistant and of the remote desktop are redone.** "Display": an icon on every entry, the mode in force is shown by the highlight of the row (no tick), the full screen stands last. "More": icons, the shortcuts (Ctrl+Shift+Esc, Win+L, Win+R, Alt+Tab) in grey at the end of the row, "Information" and the chosen monitor are highlighted, "Disconnect" is red in a group of its own. "Session": a row is the number, the user without the computer or the domain, the address of the RDP client under it, and the kind (RDP, console) as a badge; a session without a screen is dimmed with the badge "no screen". The menu component takes `selected`, `hint`, `lead`, `sub` and `badge` for that. The variants were chosen from mockups.
- New (application): **"Window fits the picture"** in the menu "Display" of the Assistant window: the window grows or shrinks so that the picture of the computer is shown pixel for pixel, inside the work area of the screen (it moves back when it would stick out). The application bridge has `PUT /app/window-fit`. Test: `TestWindowFitEndpoint`.
- Change (application): **"Picture 100%" scrolls by the mouse at the edges.** When the pointer comes to an edge of the window the picture moves smoothly that way, faster nearer the edge; in the middle it stands still, so the pointer stays exact. The scroll bars are gone. It works in the Assistant and in the remote desktop (RDP). Tests: `edge-scroll.test.mjs`.
- Change (application): **in the menu "Snippets" of the terminal the last entry is set apart by a thin line and is called "Settings"** (it was "Manage snippets"). The menu component takes `sep` on an item for such a line. Test in `tag-badges.test.mjs`.
- New (application): **the tags are on the dashboard.** A tag is its first letter on the colour of the tag; on hover the full name slides out to the right over the neighbours, the layout does not move. On a large card and on a compact one the badges stand to the left of the buttons (the compact card shows 2 and one status chip less), in the list "Rows" they are a column "Tags" between the state and the uptime. What does not fit (3 on a large card, 2 on a compact, 5 in a row) folds into "+N", and the names show on hover. The variant was chosen from three mockups. For that the dashboard of the server sends the tags with each card (`tag_items`, one query for all the servers). Tests: `tag-badges.test.mjs`, `TestServerTags`.
- Change (application): **the field "New tag" in the settings of a server has its own list** in place of the browser's one (a black plate that could not be styled). The list shows the tags of the registry that may still be added in their colours, typing filters it, the arrows choose, Enter adds, Escape closes, and a name that is not a tag yet is offered by the last row "Create the tag".
- Change (application): **the list "Rows" shows the same status chips as the compact card**: an icon and a number for failed services (red), a reboot (amber), updates of the system and of Docker images (blue; amber from 10 packages or 5 images), an update of the agent; "offline" in grey; "all clear" in green when there is nothing. The list has the room, so no chip is folded into "+N". The icons are one table (`CHIP_ICON`) for both views. Test in `status.test.mjs`.

## 1.1.6

- New (application): **a dot on the key button shows the state of the keys.** In the top bar and on the key button of the Assistant and RDP panel: green, the vault is open; amber, the time of the auto-lock came but there are unsaved changes (save the file); red, the vault is closed. The red dot shows only when a vault is known (a file was opened in this window or a file is remembered); with nothing known there is no dot. The tooltip and the label say it in words ("Keys (closed)"). The state lives in the memory of each window, so a separate window shows its own. Tests: `keys/state.test.mjs`.

## 1.1.5

- **Fix (application): the unlock window of the keys opened at the side in the full screen** of the Assistant and RDP; it must stand under the key button. The floating bar over the picture has a transform and a backdrop filter, which make it the reference of everything `position: fixed` inside it, so the window, placed by the coordinates of the screen, was shifted by the place of the bar and pressed to the right edge, where it narrowed. The window is moved out of the bar (`portal.ts`) into the pane of the full screen, and its place is right now. The row of its buttons ("Another file", "Forget the file", "Unlock") no longer wraps. Test: `portal.test.mjs`.
- Change (application): **the unlock window of the keys is compact**: one field of 320 by 40 px (it was a form of about 190 px high). The lock, the passphrase (the hint says which file: "Passphrase for linager-keys.lvault"), the menu "..." with "Another file" and "Forget the file", and the arrow (Enter also unlocks). A wrong passphrase makes the border red with the message under the field; with no file chosen the field offers "Choose the keys file". The window "Keys" keeps the full form. The variant was chosen from three mockups.

## 1.1.4

- New (application): **the compact cards show the updates**, Docker images included. Where the footer showed one note or the address, it now has small chips: failed services (red), a reboot is needed (amber), updates of the system and of Docker images (blue; amber from 10 packages or 5 images), an update of the agent (amber). At most three chips fit next to the buttons (measured at the smallest width of a card, 212 px), the rest fold into "+N" with a tooltip. A server that does not answer shows "offline" and the updates it knew of in grey. With nothing to show the address stays. The variant was chosen from three mockups (icons instead of the address). Tests in `status.test.mjs`.
- Fix (application): **the light theme had no text colours for the amber, red and green badges** (they took the pale ones of the dark theme and were hard to read on white). They are defined now, so every badge is readable in the light theme.

## 1.1.3

- Change (application): **the buttons "Files" and "Manager" of the terminal are icons only** in the window of the terminal too, like in the Assistant and in the Console (the names are in the tooltip).
- **Fix (application): the tab "Users" of the Manager window of a Windows computer** showed "The module is turned off on the agent". The tab listed the SSH logins of Linux (the module `security`), which a Windows agent does not have. On Windows it now lists the **Windows sessions** (the console and the remote desktop: the user, the kind, the state) with "End session", the same as the tab Users of the server page. On Linux nothing changed.
- Change (application): **the RDP session has the button "Display mode"** (the monitor icon, like in the Assistant). The scale (fit the window, 100%), "Change resolution with the window" and "Full screen" moved from the menu "More" into it; the scale in force is ticked. "More" keeps the keys, the clipboard and "Disconnect".
- New (application): **the terminal of a Console tab has the button "In a separate window"** on its bar, like the Assistant and RDP; the tab closes and the terminal opens in a window of its own.
- New (application): **the tabs of the Console are reordered by dragging** (Alt+Left and Alt+Right from the keyboard). The order is remembered. The sessions are not restarted by a move: the panes keep their place in the page and only the strip of the tabs changes. The helper `sortable.ts` of the snippets learned the horizontal order for it.
- Change (application): **no trailing dots in the names** of menu items, buttons and hints: "Picture quality", "Move to", "Delete", "Edit", "Apply", "Choose a file", "Another file", "Groups", "Password", "Manage snippets", "Into a folder" and the placeholders of the search and of the note (17 texts, in both languages; the docs quote them without dots too). The texts that say that something is going on ("Loading…", "Connecting…") are left as they are. Test: `no-ellipsis.test.mjs`.
- Change (application): **the kinds of connection have colours** in the Console: the terminal is green, the remote desktop blue, the Assistant orange (three hues far from each other, so that they are not mixed up even on the small icons of the tabs; soft shades in the dark theme, deeper ones in the light, no purple). The icons of the switch and of the tabs use them, the pressed button and the open tab take a touch of their colour.

## 1.1.2

- **Fix (application): the button "Snippets" of the terminal had no icon** (the room for it was there). The icon `file-code` was named in the code but missing from the icon set of the application. It is added, and a test (`icons.test.mjs`) now checks that every icon named in the sources exists in the set.

## 1.1.1

- **Fix (application): the Assistant in a window of its own no longer reconnects every 20 seconds** (the picture blinked: the spinner "Connecting to the session: console", then the picture again). The window read the record of the server again every 20 seconds and replaced it as a whole; the connection of the Assistant was restarted by that, though the server was the same. The windows of the Assistant and of the remote desktop now give the connection the id they were opened with. A tab of the Console and the server page were not affected. Test: `win/windows.test.mjs`.
- New (application): the signature **w/ ❤️ by bolgov0zero** at the bottom of the side list of the Settings and in the window "About" of the macOS application (`NSHumanReadableCopyright` of the bundle, so it shows in the packaged application, not in a plain run of the binary).
- Change (application): **Settings → Connection is split into blocks**, like the other sections: the fingerprint of the certificate, the agent port and the application port are cards of their own.
- Change (application): **Settings → Folders: the tree scrolls inside its block** (the toolbar and the hint stay in place, and the drag scrolls the tree near its edges), not the whole right part of the window.
- Change (application): **Settings → Snippets are sorted by dragging**; the buttons with the arrows are gone (the keyboard: Alt+Up and Alt+Down on a row). The gesture is the same as in the folders (`sortable.ts`: a line shows the place, Escape cancels).

## 1.1.0

The first stable release of the Linager application: **the web panel is gone, the interface is the desktop application.** This release gathers everything of 0.10.0-beta.1 to beta.19 (see the sections below for the details). Seven database migrations on top of 0.9.1 (`00019` to `00025`: the connection settings, sliding sessions, tags, passkeys dropped, the access journal, the tag registry, the folders), all forward only.

**Read before updating from 0.9.1 or older.**
- **The web panel does not exist any more.** The server no longer listens on the HTTP admin port. Install the application from the files of this release (`linager-desktop_macos_arm64.zip`, `linager-desktop_linux_x64.tar.gz`, `linager-desktop_windows_x64.msi`) and connect it to the **application port** of the server (the address, the port and the fingerprint of the certificate: `sudo linager server app-port`). Sign-in with a passkey is gone with the web panel; the password (and 2FA when it is on) is the way in.
- The update itself is safe: a server of 0.9.1 can be updated by `linager update`, the console or the web panel; the old updater is answered on the loopback for five minutes after the start, so it does not take the update back (the fix of 0.10.0-beta.18).
- The restriction of the admin panel by addresses is carried **once** to the application port ("Settings → Server access"); a port that was closed stays closed. The trusted proxies and "only through a proxy" are dropped: nothing stands in front of the port any more.
- **Update the agents too.** An agent older than 0.10.0-beta.1 keeps working but does not follow a change of the agent port made in Settings → Connection (the new message `server.move`); the agents update from Settings → Updates.

What is new since 0.9.1, in short:
- **The Linager application** (Wails v3; macOS on Apple Silicon, Linux x64 and Windows x64, it updates itself by its own button): the dashboard in three views, the server page with all the tabs, the Console, the Assistant and RDP, Keys, **Add server** (confirmations, install by a link, install over SSH), the edit mode of the dashboard, **Settings in a window of their own** (profile, snippets, users and roles, server access, connection, updates, audit log), a **tray icon** with the connections of your choice.
- **Roles** in the application: an operator and an auditor see only what they can use.
- **Access by tags and nested folders.** Tags are a registry (rename, 16 colours, delete) and give access next to a single server and a folder. The server groups became **folders that nest to 8 levels**; a folder given to a user covers its whole subtree, and a move or a delete that changes who sees what is previewed by the server, listed in a dialog and written to the audit log. The folder tree is dragged in Settings → Folders and shown in the Console, in the dashboard filter, in the access dialog and in the key binding.
- Server: the application port (TLS 1.3, the pinned certificate), `linager server app-port`, the white and black lists of addresses with DNS names (DDNS), the journal of connections, a GitHub token for the checks of updates, clear names of the release files.
- Removed: the web panel and everything that served it (the HTTP port, the reverse proxy support, passkeys, the `.deb` packages).

## 0.10.0-beta.19

- **New: access by tags.** An operator or an auditor can be given a **tag** (Settings → Users → Access → Tags) next to single servers and groups: they see every server that has the tag, also one that gets it later. What is given adds up (a server is visible when any of it covers it). Taking the tag off a server takes the access to it away, and only an administrator changes tags; the audit entry `server.tags` now says how many users the change reached (`access_users`).
- **New: Settings → Tags.** The registry of tags: a tag can be **renamed** (the servers and the grants keep it), given one of **16 colours** (a ready palette in both themes, no purple), **deleted** (it comes off every server and out of every grant; the dialog says how many servers and users it reaches) and made by the button "Add". A tag typed in the settings of a server is added to the registry (the names that exist are suggested), and it is drawn with its colour there. Audit: `tag.create`, `tag.rename`, `tag.color`, `tag.delete`.
- Server: the migration `00024` makes the registry `tags` and the table `user_tags`; the tags that servers already have move into the registry (`Prod` and `prod` become one tag). API: `GET/POST /api/tags`, `PUT/DELETE /api/tags/{id}`; `PUT /api/servers/{id}/tags` still takes names and now also answers `tag_items`; `POST /api/users` and `PUT /api/users/{id}/access` take `tags` (ids). Up to 200 different tags.
- **New: nested folders.** The server groups became **folders** that nest to 8 levels (Settings → Folders; the names in the interface say "Folders" everywhere). A server lies in exactly one folder, at any level; the name is unique inside its parent; the former groups became folders of the top level. The screen is the tree of folders and servers where **rows are dragged**: a line between rows is the order, dropping onto a folder is nesting (a closed folder opens, the list scrolls at the edge, Esc cancels); there are the menu, F2, Del, Alt+arrows and "Move to…", a search, and an undo for create, rename and move. The Console shows the same tree (every folder folds and counts the servers under it), the dashboard filter includes the subtree, and the access and the key binding follow the tree.
- **Access follows the tree.** A folder given to a user covers its whole subtree, also the folders and servers that come later. A move or a delete that changes who sees what **asks first**: the server previews it (`dry_run`) and the dialog lists who loses and who gains which servers; the audit entries `group.move`, `group.delete`, `group.assign` carry `access_users`. Deleting a folder lifts its subfolders into its place and its servers one level up (a name that the parent already has refuses it); the access given by that very folder is gone.
- Server: the migration `00025` adds `server_groups.parent_id` and makes the name unique per parent. API: `GET /api/groups` has `parent_id`; `POST /api/groups` takes `parent_id`; `PUT /api/groups/{id}/move`; `DELETE /api/groups/{id}?dry_run=1`; `PUT /api/servers/{id}/group` takes `dry_run`; `PUT /api/groups/order` is gone. Up to 200 folders.
- Tests: `TestTagRegistry`, `TestTagGrants`, `TestNestedFolders` and the tests `tag-colors.test.mjs`, `folders.test.mjs`.

## 0.10.0-beta.18

- **Fix: the update from 0.10.0-beta.16 (and older) to beta.17 rolled back.** The updater of the installed version is the OLD binary: after it starts the new one it asks the old admin port (`http://127.0.0.1:<admin.listen>/`) whether the server is healthy, and the web panel that answered is gone, so the update was always taken back (the database and the binary were restored, nothing was lost). Now a server whose `server.yaml` still has `admin.listen` answers that one question on the loopback for five minutes after the start. Update straight to beta.18; beta.17 cannot be installed over an older version.
- Console and `linager update` follow the update channel chosen in the application (Settings → Server → Updates), not only `update.channel` of `server.yaml`: a server on the beta channel is offered beta versions there too. `--channel` still wins.
- Development: the linter findings of beta.17 are fixed.

## 0.10.0-beta.17

- **Removed: the web panel.** The interface of Linager is the desktop application. The server no longer listens on the HTTP admin port, no longer serves the embedded frontend (the binary is about 9 MB smaller) and no longer knows the reverse proxy, the trusted proxies, the base path and the admin access restriction; the `web/` directory is gone (only the logo files stay, the README refers to them). Plan: [Server access](docs/en/access.md) in the application is the restriction of the only port that is left.
- Server: the whole API is on the **application port** (TLS 1.3, the pinned certificate): sessions there last seven days and slide. An old `server.yaml` with `admin.listen`, `base_path` and `trusted_proxies` is read as it is, the keys are ignored. The lists of the old admin access restriction are **carried to the application port once** (a port that was closed stays closed; the trusted proxies and "only through a proxy" are dropped). The routes `GET/PUT /api/access*` are gone; the interface uses `/api/app-access`, `/api/app-access/check`, `/api/app-access/resolve` and `/api/app-access/log`. The journal of connections is kept for 30 days. `GET /api/connection` has no `admin_port`; the application port can no longer be switched off.
- New (server): **`linager server app-port [port]`** shows the port of the application and the fingerprint of the certificate, or sets the port (restart the service after) for a server that has none. `linager access reset` turns the restriction of the application port off. The update check of the updater and the install wizard now probe the application port; the terminal menu shows the application port and the state of the server access.
- Installer: no questions about the admin panel, Caddy, the domain, the HTTPS port or the admin port; the flags `--admin-mode`, `--admin-port` and `--public-port` are gone (`--domain` stays as an optional DNS name for the certificate). The summary shows the address of the application. `docs/*/proxy.md` says that a reverse proxy is no longer needed.
- **Removed: sign-in with a passkey (WebAuthn).** The application could not use it (the address of its window differs from the address of the server), and the web panel that could is gone. The routes `/api/me/passkeys*` and `/api/login/passkey/*`, the `go-webauthn` dependency and the list of passkeys in Settings → Profile and Users are removed; the migration `00022` drops the table `webauthn_credentials` and the column `users.webauthn_handle`. The password (and 2FA when it is on) is the way in, as it was for everyone.
- Cleanup: the server no longer keeps the reverse-proxy trust (the client address is always the address of the connection); the headers of the API are HSTS, `X-Content-Type-Options` and `Cache-Control: no-store`; the installation of an agent over SSH requires the TLS application port; the profiles of the application no longer have a base path.
- The journal of connections no longer has the columns `via_proxy` and `proxy_trusted` (migration `00023`): they were always false.
- Development: `linager-sim` talks to the application port (`-admin https://127.0.0.1:19444`); the workflows, the Makefile and dependabot no longer build or check `web/`.
- Fix (application): **the panel over the full screen picture** (RDP, Assistant) stands exactly in the middle of the top edge until it is dragged; before it was set by the width it had at the first moment and ended a little to the left when the buttons appeared.

## 0.10.0-beta.16

- Fix (application): **the check for updates** failed with "No connection to GitHub?" when GitHub refused for the number of requests (an address may ask its API 60 times an hour; one address shared by several programs or computers reaches it). Now the list of releases is asked **with its ETag**: an unchanged list answers "not modified" and costs nothing of the limit, so the checks at the start and every six hours almost never touch it. When GitHub still refuses, the message says so and when the address may ask again; the green "The latest version is installed" is not shown after a failed check.
- New (application): **a GitHub token for the checks** (Settings → Application → Updates, optional). Without it everything works as before; with it the request of the list of releases counts against the limit of the token (5000 an hour) and not against the one of the address (60 an hour). The token is checked with GitHub when it is saved, kept in the keychain of the system, never given back to the page and sent only with the request of the list of releases (not with the downloads). A token without rights is enough (a fine-grained one for public repositories).

## 0.10.0-beta.15

- Change (application, server): when DNS of the server cannot resolve a host name of the list (Settings → Server access), the message and the row of the table say **what DNS answered** (for example "lookup ya.ru: i/o timeout"). The name is resolved by the machine where the Linager server runs, not by the application.
- Fix (server): **host names of the access lists** (a DDNS name): when the common lookup of the IPv4 and IPv6 addresses fails (a poor DNS proxy of a home router loses one of the two answers), the server asks for each family one after the other and takes the name as good when either gives an address.

## 0.10.0-beta.14

- Fix (application, server): **Server access: "Apply" was not active** when the inherited list had a host name (a DDNS name): the list of the application port took addresses only. Now it takes **host names** like the admin panel does: the addresses come from DNS (refreshed once a minute together with the names of the admin panel), the table shows what a name points to now and has the button "Refresh", a name that DNS does not know is refused. The server: `GET /api/app-access` and the check return `hosts`; `POST /api/access/resolve` serves both lists.
- Change (application): **Settings → Application**: the update and the start at login are cards of their own.
- Change (application): **the tray icon**: a click with either button opens its menu ("Open" brings the window back).

## 0.10.0-beta.13

- Change (release): **the files of a release have clear names**. The application: `linager-desktop_macos_arm64.zip`, `linager-desktop_linux_x64.tar.gz`, `linager-desktop_windows_x64.msi` (the installer) and `linager-desktop-autoupdate_windows_x64.zip` (the archive of the self-update; it also works as a portable copy). The Windows agent: `linager-agent_windows_amd64.exe` and `.msi`. The Linux server and agent binaries (`linager_linux_amd64`, `linager_linux_arm64`) and the signed files keep their names. The `.deb` packages are no longer published (nothing used them: the installer and the updates work with the binaries). The names are taken from the signed manifest, so the application, the server and the agents of earlier versions update from this release as before.
- Change (application): the window "Picture quality and frame rate" of the Assistant has no long hints (the cursor note is a tooltip, the estimate is one short line) and **Save saves and closes the window** (the number of sessions that took the values is shown as a short message).
- Change (application): in the RDP and the Assistant the button **Ctrl+Alt+Del is an icon** (a keyboard; the hint tells what it sends).
- Fix (application): the window "Unlock the vault": "Another file…" and "Forget the file" (red) stand in one row with "Unlock", the first two at the left, the button at the right, not full width.
- Change (application): the item "Quality and frame rate…" of the menu "More" of the Assistant is "Picture quality…", and the title of its window is "Picture quality".
- Fix (application): **the full screen of the RDP and of the Assistant** did not work (the web view of the system does not give the full screen to a page). Now the window of the application goes to the full screen itself (`GET`/`PUT /app/fullscreen`), the picture takes the whole window, and the buttons are an **island over the picture**: it can be dragged and folded into a small square with an arrow (and back); the cross-arrows button leaves the full screen (the same item is in the display menu). The panel stays where it was left until the application is closed. The full screen ends by itself when the system leaves it or when the tab is hidden.
- Change (application): **unlocking the vault** from the key button of a form (RDP, the Assistant bar) is a menu under the button, not a window of its own; the window "Unlock the vault" is removed.
- Change (application): **the snippets of the terminal**: the separate button "Paste and run" is removed; each snippet in the list has a small icon of pasting at its end that types the snippet without the Enter (a click on the name still runs it).

## 0.10.0-beta.12

- Fix (Windows): the installer `Linager-windows-x64.msi` of 0.10.0-beta.11 was not built (the components of the package had no GUID); it is built now. Release 0.10.0-beta.11 also has no macOS archive (the build of the macOS application got no runner), so this release is the one that carries everything of 0.10.0-beta.11 for macOS. The server and the agent are unchanged.

## 0.10.0-beta.11

- New (application): **Settings → Server access** replaces "Admin access" in the application: the white or black list of addresses that may connect to the application port, a test of an address, the journal of the connections of the application. The lists are apart from the admin panel; until they are saved the port follows the admin restriction, so nothing opens after the update. A list that would lock you out is refused. New (server): `GET`/`PUT /api/app-access`, `POST /api/app-access/check`, `GET /api/access/log?port=app`, the audit action `appaccess.update`; `linager access reset` turns both restrictions off. Addresses and networks only (no host names).
- Change (application): **Keys**: a remembered file (seven days) is not opened again; the window shows the file name, the passphrase field and "Unlock" ("Another file" and "Forget the file" are the small buttons below).
- New (Windows): the installer **`Linager-windows-x64.msi`** (for the current user, no administrator rights, `%LocalAppData%\Programs\Linager`, a Start menu shortcut, an entry in "Apps"). Fix: `linager-app.exe` had no icon and no manifest; it has the icon now, per-monitor DPI awareness, long paths and UTF-8. Linux: the archive holds `linager.desktop`, `linager.png` and `README.txt` for the menu of the desktop.
- Fix (application): the filters of the Console are as wide as the panel with equal cells; the cross of a tag in the settings of a server sits in the middle of the chip; in the dashboard rows the tags of the status are apart from each other, and the sort by Status follows what the column shows (the worse and the more tags, the nearer to the top; offline last).

## 0.10.0-beta.10

- Fix (application): the icons of the connections in the tray menu were too big (36 pixels shown as 36 points); now they are 16 points (32 pixels at 144 dpi on macOS, 16 pixels on Windows and Linux). The server and the agent are unchanged.

## 0.10.0-beta.9

The result of the check of the application against the web panel (docs/design/app-parity.md): the missing functions are done. The application gets a tray. The Linager server gets the tags of a server (a migration, `GET`/`PUT /api/servers/{id}/tags`); the agent is unchanged.

- New (application): **roles**. An operator and an auditor no longer see what they cannot use: the buttons "Add server", "Edit", the deletion and the reboot of a server are for an administrator; the tabs of the server page follow the modules the agent reports and the modules given to an operator (an auditor has only the overview and the metrics); the terminal, RDP and Assistant buttons of the cards and the Console follow the modules too.
- New (application): **the tab "Management" of a Windows computer**: the service of the remote desktop (state, port, listening, sessions; turn it on and off, with a confirmation), the list of the sessions of the computer (open in the Assistant), the policy that lets the agent send Ctrl+Alt+Del, and the picture settings of the Assistant.
- New (application): **services**: ignore a failed service (the badge "ignore": it does not count in the status of the server), turn the autostart on and off, the filters All, Running, Stopped, Failed and the number of services.
- New (application): **package updates**: ignore and un-ignore a package.
- New (application): **processes**: the choice of how many to show (10, 20, 50, 100, all), the dialog of a termination with "forcibly (SIGKILL)" (on Windows "end the process tree"), and the note when the process is the Linager agent itself.
- Change (application): **rebooting a server asks to type its name**, like the deletion.
- New (application): **metrics**: the periods of 90, 180 and 360 days, the statistics min, average, p95 and peak under every chart, the marks of the events on the charts (yellow: service failure, red: reboot), the list "Events of the period", the table of the storage of the metrics and the sent traffic on the network chart. The overview shows swap, the boot time, the last contact and a note for an offline server.
- New (application): **dashboard**: the context menu of a server (terminal, remote desktop, Assistant, open the page, the group in the edit mode, delete), the tags "agent: update available" and "agent is outdated" for an administrator, and a mark on the gear when an update of the Linager server is available. Fix: the button "open the page" of a card was disabled.
- New (application): **snippets of the terminal** can be only typed, without the Enter that runs them (the chip next to the menu "Snippets"). The server page navigation shows the number of failed services and of containers with a new image.
- New (application): **the tray**. An icon in the menu bar / the tray (the logo without a background, in the colour of the panel) with the menu "Open", the state of the servers (online, with a problem, waiting agents), the connections you chose and "Quit". Closing the window hides the application in the tray (Cmd+Q and "Quit" end it); a second start shows the window of the first; the number of problems is next to the icon (a red dot on Windows and Linux).
- New (application): **settings of a server** (the gear next to "Note"): the tags of the server and the connections (terminal, RDP, Assistant) shown in the tray menu with the icon of the connection and the server name; a click opens the window with that connection. New (server): the tags are kept by the Linager server (`GET`/`PUT /api/servers/{id}/tags`, the migration `00021_server_tags`, the audit action `server.tags`; the server detail has `tags`).
- New (application): **Settings → Application → Start at login** (a launch agent on macOS, the `Run` key on Windows, an autostart file on Linux): the application starts hidden in the tray. After a self-update the new copy waits for the old one to quit (`-after <pid>`).
- Fix (application): **the Docker tab**: the tables of containers and images keep every row on one line with fixed columns; the published ports are listed once (the IPv4 and IPv6 pair was repeated), the first one is shown with "+N" and all of them in the tooltip; the status and the image are cut with an ellipsis. The buttons of the Console modes (terminal, RDP, Assistant) are lower.

## 0.10.0-beta.8

- Change (application): in the Console the buttons "Files" and "Manager" of a terminal are icons only. The RDP and Assistant tabs of the Console, the server page and their windows have the same two buttons (icons: Files, Manager) next to "In a separate window".
- Fix (application): the table of the agents in Settings → Updates keeps every row in one line: the system is shortened ("Debian 12"), the version and the status do not wrap, the progress of an update is a bar and one line ("3/8 · replace") and an error is cut with the full text in the tooltip, so a row no longer grows when an update starts or fails. The stages of a failed run open under the row on a click.
- New (application): **deleting a server** like in the web panel: the dialog asks to type the name of the server and offers "Also remove the agent from the server" (on by default; for an offline server it stays on and locked: the agent is removed when it connects). It is used from the server page and from the edit mode of the dashboard.
- New (application): **export of the metrics**: the button "Export CSV" of the Metrics tab saves the chosen period (a native "Save" dialog, the file is written by the application).
- New (application): **the banner "the agent is outdated"** on the server page for an administrator: the new version, "Update agent" with a confirmation, the progress and the stages of the update, the result and the rollback; it follows the updates of the page "Updates".
- New (application): **the update channel can be chosen** in Settings → Application (Beta or Stable); before, it was fixed by the running version (a beta followed the betas). The choice is remembered. Beta offers every release, Stable only finished ones; the application never goes back to an earlier version, and changing the channel drops the update that was offered.

## 0.10.0-beta.7

- New (application): **Add server**: the button "Add server" of the dashboard (with the number of agents that wait) opens a dialog with three tabs. **Confirmations**: the agents that ask to join (the code and the key to type, or a request that came by a link), the connected servers that are not on the dashboard yet, and the data to connect a client by hand (the address, the port and the fingerprint). **Install by a link**: a one-time link with a lifetime, the number of servers, a group, allowed networks and automatic approval, the commands for Linux and Windows (the local and the external one) and the text of the script, the list of links with their use and revoking. **Install over SSH**: the form (address, port, login, a password or a key), the check by stages, the questions to the person (the host key, the sudo password, the address the host reaches this server by, a reinstall), the install with its output and the open page of the new server. Passwords and keys stay in the memory of the dialog and of the server and are wiped at the end.
- New (application): **the edit mode of the dashboard**: the button "Edit" of the dashboard (becomes "Done") in all three layouts. In the mode every card has a bar: move before or after the neighbour (among the cards shown), the group of the server, take off the dashboard (five seconds to undo; the server comes back through "Add server → Confirmations") and delete the server (asks first); cards and the rows of the list can also be dragged. The order is saved by the server and is the same in the web panel. Clicking a card does not open the page while editing.
- Change (application): the window opens in, and cannot be made smaller than, the size of 1340 by 851 points: the interface is laid out for it.
- Not checked: a full install over SSH (there is no SSH host to try it on); only the form, the block of loopback addresses, the stages and the explanation of a failed check were tried.

## 0.10.0-beta.6

- New (application): the server page: the items RDP and Assistant of the left navigation have the button "In a separate window", like the terminal (when the tab is on the screen, the page goes to Overview, since a session can be open in one place only).
- New (application): **the Disk tab of the server page is complete** (it was a table before): a card per partition with a pie chart (used and free), the growth per day, the forecast "fills in N days", the inodes and the trend; "What takes the space" (a scan by the agent with the pie of categories and the partition switch); "The biggest directories" with drilling down and a path; "Cleanup" (journal, apt cache, unused Docker images and build cache, old kernels, and on Windows temporary files, Windows Update downloads, the Recycle Bin, the delivery cache, dumps and Windows.old) with the exact command shown before the confirmation.
- New (application): **the Keys remember the chosen file for seven days** (the same period as the sign-in; every use renews it): the window asks only for the passphrase, "Forget the file" drops it. Only the path is kept (in `vault-last.json`, mode 600, the page cannot write it), never the passphrase.
- New (application, Settings, part 1): **the gear of the top bar opens the Settings in a window of their own** (one window; the sections on the left). Sections of this part: **Application** (the version, the channel, the check and the update, the automatic check), **Profile** (password change, two-factor authentication with the secret and the code, the recovery codes shown once with copy and download, the list of passkeys with removal: a passkey cannot be added in the application), **Snippets** (add, edit, delete, order; the terminal menu "Snippets" has "Manage snippets…") and **Groups** (add, rename, order, delete). An operator and an auditor see only the application and their profile. With part 4 the sections of the web panel are all in the Settings.
- New (application, Settings, part 2): **Users** (add with a role, change the role and the access, set a password, reset 2FA, delete; the role Operator or Auditor gets the servers and groups and, for an operator, the modules; modules that give root access are marked and warned about) and **Access to the admin panel** (off, a white list or a black list of addresses, DDNS names that the server resolves, the switch "only through trusted proxies", the table of trusted proxies, a test of an address, the log of requests with filters and retention, "add to the list" from a log row; a change is checked by the server against your own address, asks for a confirmation and can be reverted).
- New (application, Settings, part 3): **Connection** (the certificate fingerprint, the port of the agents and the port of the application with the state of the listener; a change asks for a confirmation, shows the progress of agents moving to a new port and "close the old port"; the agent port cannot be changed while an agent that cannot follow is online) and **Journal** (the audit log: filters by result, group of actions, text and person, the details of a row, "show more", a refresh every 15 seconds).
- New (application, Settings, part 4): **Updates** of the Linager server and of the agents: the server (the version, the channel, the check, the release notes, "Update" with a confirmation and the progress of the steps; the dialog survives the restart of the service and shows the real result when the server is back), the cache of the downloaded releases (download ahead of time, delete the old ones), the agents (the table with the status of each, update one, the chosen or all, the order "all at once, one by one, the first and then the rest", "stop on error", the stages of a failed run, the countdown of the rollback), the history of updates and the commands of the terminal. With this part all the sections of the Settings of the web panel are in the application.
- Change (CI): the Linux libraries of the application are installed without the recommended packages (the step took 17 minutes).

## 0.10.0-beta.5

- Fix (application): the Console mode switch shows the icon and the count in one row; the Console search has a cross that clears it; the sections of the top bar are Console, Dashboard (in this order).
- Fix (application): the dashboard list and cards no longer wrap: the badges of the list have short forms ("reboot", "updates: 3"), the system name is shortened ("Debian 12", "Windows 10 Pro", the full name is in the tooltip), the uptime stays in one line, the card shows the address and the system in one line and the agent version under it.
- New (application): the cards, the compact cards and the list have buttons for the remote desktop (RDP) and the Assistant (on Windows, the Assistant also on a Linux computer with a graphical console); they open the session in a window of its own. The RDP and Assistant tabs of the Console have a button "In a separate window" (the tab closes: a session can be open in one place only).
- Change (application): in the Services tab and in the Manager the restart button comes before the stop button.

## 0.10.0-beta.4

Migration 00020 (`sessions.sliding_secs`). **Update the server** for the longer session.

- New (application): **the application is in the release files and updates itself.** The release carries `Linager-macos-arm64.zip` (Apple Silicon only, ad hoc signed, not notarized), `Linager-windows-x64.zip` and `Linager-linux-x64.tar.gz`; their checksums are in the signed `manifest.json` (keys `app_darwin_arm64`, `app_windows_amd64`, `app_linux_amd64`) and in `SHA256SUMS`. The gear of the top bar opens **Settings → Updates**: the version and the channel (a beta follows the betas), a check at the start and every six hours (can be turned off), and **"Update and restart"** on a button press, never by itself. The application reads the releases from GitHub, verifies the minisign signature of the manifest and the sha256 and size of the file, and only then replaces itself (the macOS bundle is swapped whole and rolled back on a failure; the Windows program is renamed and the old file removed at the next start) and starts again. A build from a working tree (version `dev`) and the run without a window do not update. The Windows and Linux swap was not tried on those systems yet. **Install this release by hand once; later updates come through the application.**
- New (application): **the server page**: the left navigation of the product (General, System, File system, Network and security, Applications; collapsible, the agent version below), the header with Reboot and Delete (a confirmation dialog first), a reboot banner, and the tabs Overview, Metrics, Terminal (also in a window of its own), Services (start, stop, restart; an important service asks again), Processes (terminate), Logs (journal stream), Updates and Disk. A click on a card or a row of the dashboard opens it. The tabs Files (folder tree and table), Network, Firewall, Security, Users and Docker are view-only for now (changes with the rollback timer stay in the web panel). The note, the files, the manager (processes and services) and the file editor open in windows of their own; the terminal window has the user list, the snippets, Files and Manager buttons.
- New (application): the Updates tab checks for updates and installs **the chosen packages** (checkboxes, "security only", progress and the apt output); the metrics charts show a tooltip on hover, with a switch to move it across all charts; the badges LIN and WIN have their own colours. Server and agent: the apt stream accepts `mode=packages&names=a,b` (**update the agent** for it).
- Fix (application): in every list only the data scrolls and the table header stays; the dashboard summary and toolbar stay in place; the Services list fits the window; the log no longer jumps to the end while it is read; the Files window got its missing styles; the Manager window has the common toolbar (like the terminal), terminate is red and restart is orange.
- Fix (application): the terminal and the file manager of the server page restarted on every refresh of the server record; the record is updated in place now. The Updates tab has no log block. Every checkbox is a custom one (like the selects). The note window renders Markdown (the preview opens first, a double click or the pencil edits, the text is saved by itself).
- New (application, stage 2c, part 1): **the Users tab can change users**: add (generated or typed password, groups, sudo, an SSH key, the commands shown before), properties (sudo, groups, shell, lock), a new password, ending the sessions, deleting with a typed name; the terminal opens as the chosen user. The Manager window has a tab "Users": who is logged in over SSH, and "End" for a session or for all sessions of a user. **Security** is editable too: the state with hints, ending sessions, fail2ban (install with a live output, settings, the list and the history of bans, a ban by hand, unban), a ban from the list of failed attempts, removing a key from `authorized_keys`. **Network** is editable: an interface (static or DHCP, address, gateway, MTU, up or down) goes into a draft checked while typing; applying asks again when the primary interface or the connection of the agent is touched, then the countdown banner (30 s) asks to confirm or to roll back (the agent rolls back by itself); the DNS servers and search domains; the configuration as text (ifupdown, or a netplan file). **Firewall** is editable: rules of the three chains (columns or as nft text, policy, order, delete, the journal switch), a rule by a form or as nft text, the address lists (sets), the listening ports with "close" and "allow only from", the journal of the firewall (period, filters, grouping, a block or a list from an event, CSV); the changes are a draft saved by itself, checked by the agent with nft, applied with the same warnings and the 30 s countdown with a rollback. **Docker** is editable: containers (start, stop, restart, logs, remove, compose projects with their own update, restart and logs), the check of images for updates and the update of the marked ones, the update of one container with a live output, the images (remove, pull), ignoring the updates of a container, and the dialog "Edit container" (name, image, restart policy, command, ports, mounts, variables, limits; the review shows what is changed on the spot and what recreates the container). Every tab of the server page is editable now; what is left of stage 2: the Windows tabs.
- Fix (application): **files are saved to the disk**: the window of the application did not handle a download link; the application asks where to save (a native dialog) and writes the file itself (`/app/download`; only the downloads of the file manager). The search fields have a cross that clears them (Escape too). The filter chips have the same corners as the other controls.
- New (application, Windows tabs): the server page of a Windows computer has its own tabs: **Users** (local accounts with their groups, the last sign-in, who is signed in now; add, enable and disable, set a password, edit the groups, delete; end a session; every dangerous action asks first), **Updates** (Windows Update: check, only the security ones, all or the chosen, with the live output of the install and the reboot warning), **Programs** (installed applications, search and sort), **Network** (adapters: DHCP or a static address, gateway, DNS; a change waits for the confirmation for 30 seconds, the agent undoes it by itself). Services, Processes, Files, Disk and the PowerShell terminal are the same tabs as on Linux. With these the stages of the application are done except settings, the tray and notifications, self-update and signed builds.
- New (application, stage 3d): **Keys** (the personal encrypted vault of logins and passwords, the format of the web panel: Argon2id and AES-256-GCM, the file `.lvault` stays with the person, nothing on the server): the key button of the top bar opens the window (create a vault with a passphrase, open a file, list, search, add, change, delete, binding to groups and servers, a generated password, the auto-lock, a question on closing with unsaved changes); the file is opened and saved through the native dialogs of the system and written readable by its owner only; the decrypted keys live in the memory of the window only. The RDP form has the list "Key" (a chosen key signs in at once), the Assistant has a key button on the sign-in or UAC screen (type the login, the password or both). The stage 3 is done; what is left of the application: the Windows tabs.
- New (application, stage 3c): **the remote desktop (RDP)** of a Windows computer in a Console tab (mode "RDP") and on the server page (a tab "RDP", hidden while RDP is off or the edition has none): the sign-in form (the login is remembered, the password never; an offer to turn the service on), the client IronRDP (WebAssembly, loaded when first needed) over the application's proxy and the agent, the keyboard (Cmd of a Mac works as Ctrl, a Cmd tapped alone is the Windows key, the clipboard shortcuts carry the clipboard), Ctrl+Alt+Del, Task Manager, Win, Win+L, Win+R, Alt+Tab, the clipboard both ways, the scale (fit or 100%), a change of the resolution with the window, full screen. The window of the application grew by the client (about 6 MB). Filling the form from a key comes with the Keys (part 3d).
- New (application, stage 3b): **the Assistant**: the screen of a Windows session, or of a Linux computer with a graphical console, in a Console tab (mode "Assistant") and on the server page (a tab "Assistant"): the picture as JPEG tiles on a canvas, the mouse, the keyboard by scan codes (Cmd of a Mac works as Ctrl, a Cmd tapped alone is the Windows key), the wheel, the clipboard both ways, the session list, the display (fit, fill, 100%, full screen), Ctrl+Alt+Del, Task Manager, Win, Win+L, Win+R, Alt+Tab, the monitors, the line under the screen (resolution, colours, frames, traffic), the dialog "Quality and frame rate" (presets, colours, frame rate, traffic limit, the pointer), a warning on the sign-in or UAC screen, a reconnect after a sign-in. A hidden tab pauses the pictures. One session can be open in one place only (the second place gets a note). Typing a key on the sign-in or UAC screen comes with the Keys (part 3d); the Dispatcher of Windows with the Windows tabs.
- New (application, stage 3a): **the Console**: a side list of servers by groups (fold, search, the mode switch Terminal, RDP and Assistant with the numbers, the filters by the system and the state), tabs of the open sessions (one tab per server and mode, scrolling arrows), a right click on a server: Files, Manager, the server page. The terminals live on in the background while another section is on the screen; the tabs, the mode, the folded groups and the filters are kept and come back after a restart (a restored tab connects when it is first opened). RDP and the Assistant are the next parts of stage 3.
- Fix (application): **the choices are remembered between starts**: the theme, the language, the layout of the dashboard (cards, compact cards, rows), the sort of the rows and the section of the top bar (Dashboard or Console). The window of the application is served from a random address, so the storage of the web view was lost at every start; the choices are kept in `prefs.json` next to the profiles file now. The Console section shows a stub until its stage.
- Change (application): the file manager opens the folder `/root` (the agent works as root; the drive `C:` on Windows; `/` when there is none; the tree shows the folders on the way, the files window can be opened at a given folder), the context menu closes on any click, Escape and when the pointer leaves it; a click on a header of the dashboard "Rows" list sorts by the column (again: reversed, third time: the server order); the topbar shows the server name as a green badge.
- New (application): the file manager has Up (with its arrow), New folder, New file and Upload (also by dropping files), the selection (Ctrl/Cmd and Shift), and the context menu of the web panel: Open, Download, Download as zip, Cut, Copy, Paste, Paste into folder, Rename, Properties (rights, owner, size of a folder), Delete; a name that is taken asks to replace or keep both. The terminal button is just "User".
- New: **the session of the application lasts seven days and is renewed by every request.** A session made on the application port is kept for seven days of idle time; while the application is used it never ends, after seven days without a request the password and 2FA are asked again. A browser session keeps its fixed 12 hours. The application keeps the session cookie in the system keychain (next to the saved password), opens the last server at once on start and forgets the cookie on sign-out or when the server no longer knows it.

## 0.10.0-beta.3

- Fix: **the application could not sign in on a server with the access restriction "only through a proxy"**: the application port is a direct connection, and every request to it was refused with a plain 403. The rule does not apply to the application port any more; the white and black lists still judge the real address of the connection. **Update the server.**
- Fix (application): the 2FA step is a screen of its own (the code is reduced to digits, so "123 456" works, it signs in at the sixth digit, a recovery code can be used); a sign-in that succeeded is no longer reported as failed when the keychain cannot be written; an unexpected answer of the server is shown with its HTTP status.
- Change (application): sign-in with a passkey is not offered (the window of the application is not the site a passkey belongs to); it goes away with `web/`.

## 0.10.0-beta.2

The desktop application, stage 1. The server and the agent are unchanged: this release carries the sources and the docs of the application (`app/`), the application itself is not in the release files yet. No database migration.

- New: **the Linager application** (`app/`, Wails v3, a separate Go module): connects to the application port of a server over TLS 1.3 with the certificate fingerprint pinned (confirmed by the person on the first connection, like an SSH host key), signs in (login, password, 2FA; the password can be kept in the system keychain), shows the dashboard in three layouts (cards, compact cards, rows) with live data and opens a terminal in a native window of its own. The interface follows the new design mockup (`docs/design/redesign`), uses the current Linager logo, Medeo Sans and Medeo Mono, Lucide icons, Russian and English, light and dark themes.
- New: a local server inside the application (loopback, a random token in every path) that serves the interface, proxies the API (the session cookie never reaches the page) and offers profiles, the keychain and windows. The interface can also be opened in a browser (`make -C app headless`).
- Not yet: the server page, files, the editor, the Console, RDP and the Assistant, settings, the tray, self-update; passkey sign-in does not work in the application (see the docs).
- Change: `web/` is frozen; releases go to the beta channel until told otherwise.
- Docs: [the application](docs/en/app.md) / [приложение](docs/ru/app.md); CI builds the application on Linux, macOS and Windows (`.github/workflows/app.yml`).

## 0.10.0-beta.1

The application port and the section "Connection". Migration 00019 (the port an agent connected to). **Update the agents** to follow a change of the agent port (0.10.0-beta.1 or newer); older agents keep working, they just do not move.

- New: **the application port**, a third port of the server for the Linager application: TLS 1.3 with the certificate of the agent port, the same API as the admin panel. The reverse proxy headers are dropped on it, so a client cannot name its own address. The installation wizard asks for it (`--app-port`, no default), `server.yaml` gets `app.listen`. On a server installed earlier it is off until set in the panel.
- New: **Settings, "Connection"**: the fingerprint of the certificate and the two ports, the agent port and the application port, changed without a restart (a new port is opened before the old one is closed, a busy port leaves everything as it was). The values are kept in the database and win over `server.yaml`; a reinstall with `--force` takes the answers of the wizard.
- New: **a change of the agent port moves the agents by themselves.** The server keeps the old port open and sends every agent the new one (`server.move`, signed); an agent tries the new address first, goes back to the old one after three failed attempts and ignores that port for an hour. The old port closes when every agent has moved (progress "N of M" in the panel), or with the button "Close the old port". While an online agent older than 0.10.0-beta.1 exists the change is refused and the agents are listed. Audit: `connection.update`, `connection.close_old`.
- Change: the install dialogs, SSH install and install links use the current agent port.
- Docs: [connection](docs/en/connection.md) / [подключение](docs/ru/connection.md); the installation docs got `--app-port`.

## 0.9.1

Web interface, the audit log and the Windows agent. No database migration. **Update the Windows agents** for the "Programs" tab (an old agent shows the tab with a request to update it).

- Change: **the audit log speaks in words.** The actions that showed as raw keys (`disk.scan`, `disk.clean`, `docker.check`, `network.dns`, `join.create`, `join.revoke`, `group.reorder`, `server.note`, `user.access`, `assistant.type`, Fail2ban, SSH install, the Windows actions `win.*` and others) have a readable text in both languages. The text is chosen in the browser by the key, so the old records are readable too. A test compares every action the server writes with the list of known keys and the two languages, so a new action without a text does not pass.
- New: **filters in the Console**: a panel that slides up at the bottom of the side list, **OS** (all, Linux, Windows) and **Status** (all, online, offline). They apply to the list and to the numbers on the mode buttons and are remembered in the browser.
- Change: **dialogs are floating windows** (a computer; on a phone they stay sheets). No dimmed backdrop, the page behind stays alive; a dialog moves by its header and cannot be dragged out of the screen, a click on it brings it to the front, Escape closes only the front one, several dialogs can be open at once. Done once in `Modal.svelte`, so all of them changed together.
- Change: **the top bar has no "live · time" indicator** any more (the dot and the clock).
- New: **the "Programs" tab of a Windows computer** (the module `programs`, the operator right `programs`): installed programs, view only. The agent reads the Uninstall keys of the registry (the computer in the 64 and 32 bit views and the loaded profiles), leaves out system components and Windows updates and shows a program once; name, version, publisher, install date, size, for whom; search and sorting. Nothing is started or removed.
- New: **the Assistant display mode "Stretch to the whole window"**: the picture fills the window and takes its proportions (the resolution of the computer is not changed; the pointer is mapped per axis). The RDP form already had "Adjust the resolution to the window" (on by default), nothing changed there.

## 0.9.0

Keys: a personal encrypted file of logins and passwords for RDP and for the sign-in screen and UAC of the Assistant. No database migration. **Update the agents too:** the Windows agent types the text on the sign-in screen (an old agent shows the key button but answers that typing is not supported). The steps of it are the betas 0.9.0-beta.1 to 0.9.0-beta.4 below; the docs are `docs/en/keys.md`, `docs/ru/keys.md`.

- New: **Keys**, the item "Keys" in the menu of the top bar of every user. The file is made and opened in the browser (Argon2id and AES-256-GCM with an authenticated header, plain JavaScript), kept by the person and never stored on the server, in the database or in the audit log. It is opened once per tab, the decrypted keys live only in the memory of the page; a closed tab, a reload, a sign-out and the auto-lock forget them. A key has a name, a type (RDP, UAC or any), a binding to several groups and servers (it only sets the order in the lists), a login, a domain, a password and a note. While the vault is open the menu item has an open lock icon.
- New: **the list "Key" in the RDP form**: a floating list (this server's keys first, then its group's, then for all); choosing a key connects at once. With a closed vault "Open…" opens a small window with the file and the passphrase. The password stays in the browser and goes into the CredSSP of the client.
- New: **typing a key into the sign-in screen and into a UAC prompt** (the Assistant of a Windows computer): a key button appears on the bar while the screen is the secure desktop; each key has "Login" (the login and Tab), "Password" (the password and Enter) and "Sign in" (the login, Tab, the password, Enter). The text is typed as characters (`SendInput` Unicode, no clipboard) and only while the active desktop is Winlogon, checked at the moment of typing. The audit log has `assistant.type` (the name of the key and the number of characters, never the text). The password passes through the panel server in memory; there is no "browser to agent" encryption yet.
- Fix: **the Assistant ended with "Connection closed" after a sign-in.** It connects again by itself now: a connection that ends within 30 seconds after the screen was the sign-in (or after a key was typed into it) is made again silently, patiently (up to twelve tries in a minute), and the last picture stays until the new one comes.

## 0.9.0-beta.4

The web interface and the docs only.

- Change: **in the key list of the Assistant "Login" presses Tab after the login and "Password" presses Enter after the password** (they only typed the text before). "Password" is for a sign-in screen where the login is already there: it types the password and signs in; "Sign in" is still the login, Tab, the password, Enter. The buttons have tooltips that say it.

## 0.9.0-beta.3

Update the agents too (the Windows agent types the text), and the panel.

- New: **typing a key into the sign-in screen and into a UAC prompt** (the Assistant of a Windows computer; the docs `docs/en/keys.md`, `docs/ru/keys.md`). While the screen is the secure desktop (the lock screen, the sign-in, a UAC prompt; the badge "UAC"), the bar of the Assistant has a key button with the list of the keys of the type UAC and Any; each key has "Login", "Password" and "Sign in" (the login, Tab, the password, Enter). The text is typed as characters (`SendInput` with `KEYEVENTF_UNICODE`): the layout does not matter and the clipboard is not used. A new frame `Type` (22) and its answer `Typed` (7) in `internal/assist`; the helper types only while the active desktop is Winlogon and checks it at the moment of typing on the thread that sends the input, so a prompt that is gone does not get a password typed into the window of the person ("Typing refused"). The password passes through the panel server in memory (no "browser to agent" encryption yet). The audit log has `assistant.type` (the session, the name of the key, the number of characters, what is pressed after; never the text) and `typed` in `assistant.close`; at most 60 typings per opening. The rights are those of the Assistant. Windows only (a Linux computer answers "not supported"). NOT tried on a real Windows yet: the typing on the Winlogon desktop.
- Change: `KeyPicker` has a second look, a key button of a toolbar whose list has the buttons of what to type.

## 0.9.0-beta.2

The web interface and the docs only.

- Fix: **the list "Key" of the RDP form is a floating list.** It was opened inside the form and made the window taller; it is now moved to the page like the other drop-down lists (`Select`: on a phone a sheet from the bottom, closes on a click outside, on scroll and on Escape).
- Fix: **the first line of the list was "For <the id of the server>"** (a long UUID). It shows the name of the server now ("For this server" when the name is not known).
- Change: **"Open…" in the list of the RDP form (the vault is closed) opens a small window** with the file and the passphrase, not the whole window "Keys"; when the vault is open the list of keys unfolds by itself (`KeyOpenForm`, `KeyUnlockModal`; the window "Keys" uses the same form).
- Change: **an open lock in the menu.** While the vault is open, the item "Keys" of the menu has an open lock icon of the dark orange colour (`--os-linux`); in the "More" sheet of a phone the key icon becomes the lock. Icon `unlock` (Pixelarticons 2.4.2).
- Change: **choosing a key in the RDP form connects at once** (the login, the domain and the password go to the client and the connection starts). If it fails, the form comes back with the fields filled.

## 0.9.0-beta.1

Beta channel. The web interface and the docs only: no database migration, no change in the server or the agents.

- New: **Keys, a personal encrypted file of logins and passwords** (the item "Keys" in the menu of the top bar, for every user; the docs `docs/en/keys.md`, `docs/ru/keys.md`, the mockup `docs/design/next/keys.html`). The file is kept by the person, not by the panel: nothing is stored in the database, in the config or in the audit. It is made and opened in the browser: Argon2id (64 MiB, 3 passes) and AES-256-GCM with an authenticated header (`web/src/lib/keys/vault.ts`, `@noble/hashes` and `@noble/ciphers`: plain JavaScript, works over HTTP, no WebAssembly, no change in the CSP). The file is opened once per tab and the decrypted keys live only in the memory of the page (not in `localStorage`, `sessionStorage` or IndexedDB): a closed tab, a reload, a sign-out and the auto-lock (5, 15 or 30 minutes, or off) forget them; with unsaved changes the vault stays open until the file is saved and the browser asks before the tab is closed. A key has a name, a type (RDP, UAC or any), a binding to several groups and servers (it only sets the order in the lists), a login, a domain, a password and a note.
- New: **the list "Key" in the RDP form** (the tab and the floating window) fills the login, the domain and the password from the vault; the keys of this server come first, then those of its group, then those for all, the rest are behind "Show all". The password stays in the browser and goes into the CredSSP of the client, as before.
- Change: the picker of servers and groups of the access of an operator (`AccessServersModal`) takes its own captions, so the binding of a key uses the same window. Icons `key`, `eye` and `eye-off` (Pixelarticons 2.4.2).
- Not in this beta: typing a key into the UAC prompt and the Windows sign-in screen (the next step: a key button in the Assistant). Keys of the type UAC are kept already.

## 0.8.6

Small changes in the panel only. No database migration, no change in the agents.

- Change: **the badge of the Assistant is called "UAC"** (it was "Lock / sign-in / UAC screen", in Russian "Экран блокировки / входа / UAC"). It shows in the header of the window, in the tab and in the line under the screen when the computer shows the lock, sign-in or UAC screen.
- Change: **the line under the screen of the Assistant (resolution, colours, frames, traffic) is hidden by default.** It is turned on with the item "Information" of the "More" menu; a choice made before stays as it was (`linager.assist.info`).
- Change: **the page has a smaller padding** (`14px 14px` instead of `22px 14px`), so the space under the dashboard is less.

## 0.8.5

Documentation, the landing and the screenshots only. No database migration, no change in the panel or the agents.

- Change: **the README (ru, en) and the landing tell about the Console view, the Assistant (Windows and Linux), RDP and the Dispatcher.** New rows in the table of features, a new section of screenshots, two new blocks and three new cards on the landing, the slider of the interface has the Console and the Assistant, and the notes on what the Assistant for Linux needs (GNOME on Wayland) and RDP (Pro, Enterprise or Server).
- Change: **all screenshots are taken again** (`docs/screenshots/ru` and `en`): the top bar, the Pixelarticons icons and the buttons of 0.7-0.8 were not in the old ones. New shots: `console`, `assistant`, `assistant-linux`, `assistant-manage`, `dispatcher`, `rdp`. The screens of the Assistant are a picture drawn by the demo simulator.
- New: **the page "The Console view"** (`docs/en/console.md`, `docs/ru/console.md`, in the menu of the site): the side list, the modes, the tabs and the floating windows, the rights.
- Fix: the Russian docs of the Windows agent call the tab "RDP" (it was "Рабочий стол" in two places since 0.8.3).
- Dev: the simulator `linager-sim` gives the Linux host "monitoring" a graphical console (`Gui`) and the drawn Assistant stream, so that the Assistant for Linux can be shot; not part of the released binary.

## 0.8.4

- Change: **the buttons of a card are of one colour.** The button "Assistant" in the card of a Windows or Linux server is no longer set apart by the accent colour: it looks like the Terminal, Open and Delete buttons.
- Change: **the badge of Linux is orange** (`--os-linux`; Windows stays blue), and the colours of the badges are the same in all the views: the cards, the grid and the Console (where the short "LIN" and "WIN" were grey before).
- Change: **the views of the dashboard are "Cards / Grid / Console"** (Russian: "Карточки / Сетка / Консоль"; they were "Map" and "Пульт"). Only the names changed, in the interface, the docs, the README and the landing.
- Fix: **the role "Administrator" is written with a capital letter** in the list of roles and in the badge of the list of users, like "Operator" and "Auditor".

## 0.8.3

- Change: **the tab "Desktop" of a Windows computer is called "RDP"** (the tab, the floating window, the item in the lists of windows and in the context menu of a tile, the right of an operator, the audit journal and the docs). The name says what it is, and it is no longer mixed up with the screen of the Assistant. Only the names changed.
- Change: **the list of the modules of an operator** (Settings, Access) is split into the groups of the sidebar (General, System, File system, Network and protection, Applications), and the name of the module "Desktop" is "RDP" there too. The description of the module "Assistant" says that it is not only for Windows any more (the Linux desktop too).

## 0.8.2

- Fix: **the list of the window "Files" in a narrow window.** The rights, the owner, the size and the date no longer wrap onto a second line; the columns drop out one by one as the list gets narrower (the owner, then the rights, then the date, then the size), and the name stays. An empty owner (Windows) is shown as "—".
- New: **the Assistant for Linux wakes a dark screen.** When the screen of the computer goes dark (the sign-in or the lock screen turns the monitor off), the helper no longer ends with "no display shows a picture now": it presses Shift on its virtual keyboard (`uinput`; the key does nothing on those screens), repeats it every two seconds and waits up to ten for the picture. Meanwhile the browser shows the plain "Connecting to the session…" stub with "the screen of the computer is off; switching it on" and no technical hint (a new frame `TypeWaking`, `{on: true|false}`, from the helper to the browser). The same works when the screen goes dark while the Assistant is open. If the screen stays dark (the monitor is switched off, the computer is asleep), the session ends with the reason. Update the agents too.

## 0.8.1

Small fixes of the interface. No database migration; the web interface only.

- Fix: **the floating window "Files".** The folder tree and the list scroll inside the window instead of going under its edge (the panes fill the window, `FilesTab` has `embedded`); the head of the list stays on top. A click on the title of a column sorts the list (name, rights, owner, size, date; a second click changes the direction). By default the list goes by name, and the folders are always on top.
- Fix: **the mode of a network card on Windows** is the project selector instead of the system one. The selectors (`Select`) are as tall as the text fields next to them; in "Processes" the number of rows is the size and the look of the buttons beside it (`size="chip"`).
- Fix: **the pencil in a note** is the same 24 px button as the cross; **the search field in "Users"** (Linux and Windows) is as tall as the buttons next to it.
- Fix: **the keys of the terminal.** The arrow icons are in the middle of their keys (also in the quick bar of a phone); with a mouse the keys are 29 px (24 px for the tabs of the modes), the touch size is kept on phones and touch screens.

## 0.8.0

The stable release of the **Assistant for Linux**: the console of a GNOME desktop on Wayland in the browser, and below the compositor the sign-in screen, the lock screen and X11. It gathers everything of 0.8.0-beta.1 to 0.8.0-beta.7 below. No database migration; update the server and the agents (the Linux Assistant needs the new agent).

- New: **the Assistant for Linux.** The screen of the desktop, the mouse, the keys, the text clipboard and the choice of a monitor, with no new session and no question to the person at the computer (GNOME Mutter over D-Bus, frames through `gst-launch-1.0 pipewiresrc`); the sign-in screen (GDM), the lock screen and X11 are read below the compositor (DRM/KMS in pure Go, input through `/dev/uinput`). The panel shows the tab only for computers with a graphical console, and switches by itself between the desktop and the lock or sign-in screen.
- Change: **no service messages when the Assistant switches between the desktop and the lock screen** (and back). The notices "connecting" and "closed" are not shown while the browser reconnects at the request of the computer; the last picture stays until the new one comes. The notice appears only when the reconnection gives up (after four tries in 40 seconds, or 30 seconds without a connection), and the button "Connect again" works as before.
- Change: **the text of the interface is not selectable where it is not needed.** Buttons, tabs, menus, headings, captions of fields, table heads and hints cannot be selected by an accidental drag any more; the values (the info about the system, tables, logs, the terminal, the editor) and every input field stay selectable (`app.css`: `user-select`).
- Change: **the toolbars of the view "Console" have one size of buttons.** The Assistant, the Desktop and the Terminal use the compact 24 px button (the size of "More"): the icon buttons "Files" and "Dispatcher" are 24 px with 16 px icons, the keys, copy, paste and close buttons of the Terminal and the buttons of the Desktop are no bigger than the others.
- The details of every step are in the entries of the betas below.

## 0.8.0-beta.7

- Fix: **a sign-out from the desktop ended the Assistant with "cannot read the screen: GNOME closed the remote session".** The Assistant for Linux connects again by itself now: the end frame of the helper has `reconnect` (`assist.End`), the browser connects again after a moment (a connection that cannot be opened is tried again for half a minute, not more than four times in 40 seconds) and the agent picks the way that suits the screen: the sign-in or the lock screen below the compositor, the desktop through GNOME. The helper below the compositor looks every two seconds whether the desktop is open (a person's own Wayland session, not locked) and asks for a connection again, so after the sign-in the desktop comes back with its clipboard.

## 0.8.0-beta.6

- Fix: **elements of the screen blinked with every action after the sign-in (the Assistant for Linux below the compositor).** The helper kept the mapped framebuffers by the number the kernel gave them; when the sign-in screen gave way to the desktop, the new compositor got the same numbers for other buffers, and the helper alternated between the new picture and an old buffer. The framebuffer is mapped for every picture and let go after it now.
- Note: below the compositor (the sign-in screen) the pointer of the computer is in the picture when the computer draws it itself, and the setting "show the pointer" cannot remove it; on the desktop the setting works.

## 0.8.0-beta.5

- Change: **the sign-in screen and the lock screen of GNOME: the reason is told.** The Assistant on the sign-in screen failed with "Session creation inhibited": gnome-shell inhibits remote access in every session mode that does not allow screen casts (the sign-in screen, the lock screen), it is a rule of GNOME, not a fault of the Assistant. The panel says so now and tells to sign in at the console; a session that GNOME closes (the screen was locked) is told the same way. Those screens are shown below the compositor, see the next entry.
- New (beta): **the Assistant for Linux below the compositor: the sign-in screen, the lock screen, X11.** The helper runs as root and reads the framebuffer of the display controller through DRM/KMS in pure Go (`GETRESOURCES`, `GETCRTC`, `GETFB2`, the buffer is mapped through its dma-buf, or as a dumb buffer when the driver exports none; XRGB8888, ARGB8888, XBGR8888, ABGR8888 and RGB565), and makes the mouse, the wheels and the keys as a device of the kernel through `/dev/uinput`. It is used for the session class `greeter` of logind (GDM before the sign-in), for a session whose lock hint is set and for X11 sessions; the picture is marked with the badge of the lock or sign-in screen. Only a linear framebuffer is read (virtual machines, some cards): a tiled one is refused with the reason. No clipboard, no pointer in the picture. The structs of the kernel interface and the numbers of the ioctls are checked by a test.
- Change: **the icons of the card buttons and of the buttons of the server header on a phone are 16 px** too (back, note, menu; terminal, Assistant, open, delete), as those of the server bar and of the side menu.

## 0.8.0-beta.4

- Change: **the menu of the top bar is a little larger again** (a row 31 px with 13 px text, 182 px wide: the 25 px of 0.7.4 were too small next to the buttons of the bar), and **the icons of the buttons of the server bar (note, reboot, delete) are 16 px**, as the icons of the side menu.
- Fix: **the sign-in screen of GDM: "the helper exited with code 1".** The sessions of the sign-in screen have names like `c1`, the helper took the number of the session as a number and refused `--session c1`. The helper gets a number now (0 when the session has none). When a helper stops with an error, the panel shows the end of what it wrote to its error output, not only its exit code.

## 0.8.0-beta.3

- Fix: **the sign-in screen of GDM: "the user of the session: unknown userid 60580".** The sign-in screen runs as a dynamic user of systemd that is not in `/etc/passwd`, so the agent (it has no libc to ask the system) could not find it. The helper takes the rights of such a user from the process that started the session (the group and the supplementary groups from `/proc/<leader>/status`, the name from logind), the home directory is `/tmp`. Still not tried: the bus and the compositor of the sign-in screen.

## 0.8.0-beta.2

- Fix: **the Assistant for Linux answered late.** The mouse and the keys went to GNOME one by one, each waiting for the answer of the compositor, so a fast movement of the mouse queued up the clicks behind it: the events go without waiting for an answer now. A change of the screen waited for the next tick of the loop (up to 200 ms when the screen was quiet): every new frame of the compositor wakes the loop now (`Frames()` of the host). The pipeline of GStreamer does not wait for its clock any more (`sync=false`).
- Fix: **rectangles of a slightly different shade on a flat dark area.** A tile sent while the traffic budget was spent had a lower JPEG quality than its neighbours sent later. Once the screen is still, the encoder sends again (8 tiles a picture) the tiles that were sent at a much lower quality, at the best one (`Encoder` keeps the quality of every tile). It helps the Windows Assistant too.
- Change: **the sign-in screen of GDM is a console too** (the session class `greeter` of logind, no user signed in yet): the tab of the Assistant stays while nobody has signed in, the helper starts as the user `gdm`. Not tried: it is the part most likely to need a change.
- Advice for a fast network: the preset "Normal" limits the traffic to 4 Mbit/s and lowers the quality by itself, which makes a moving window jerky; "Quality" or "No limit" in the picture settings is better on a local network.

## 0.8.0-beta.1

- New (beta): **the Assistant for Linux: the console of a GNOME desktop on Wayland.** The same view and control in the browser as on Windows, for a Linux computer where somebody is signed in to the desktop: the screen (JPEG tiles, quality and frame rate settings of the panel), the mouse, the keys, the text clipboard (Ctrl+C, Ctrl+V, the menu), the choice of the monitor. The agent (root) finds the active graphical session of seat0 in systemd-logind and starts a helper as the person of the session; the helper takes a stream of the monitor and a remote-desktop session from GNOME Mutter over D-Bus (`org.gnome.Mutter.ScreenCast` and `RemoteDesktop`, no dialog: a process of the person's own session may use them) and reads the frames with `gst-launch-1.0 pipewiresrc`. Needs GNOME on Wayland (Ubuntu 26.04 has no other session) and the packages `gstreamer1.0-tools` and `gstreamer1.0-pipewire`. The agent reports `gui` in its sample, and the panel offers the Assistant (the tab, the card button, the menu items, the Console mode) only for a computer that has a graphical console; Ctrl+Alt+Del, the Windows task manager, Win+R and "Management" are not offered for Linux. Not yet: X11, KDE, wlroots, the GDM sign-in screen and the lock screen, "All monitors", a native PipeWire client. **The server and the agent of the computer need this version.** Not tried on a real desktop except that the D-Bus calls and the frame of the stream were checked with a small program on Ubuntu 26 (GNOME Shell 50.1): the rest is for the beta.
- New: the module `assistant` is in the agent configuration of Linux (`config.CompleteAgent` adds it to `agent.yaml`); the dependency `github.com/godbus/dbus/v5` (pure Go).
- Dev: the shared constants of the helper moved to `agent/assist_types.go`; the pure parts of the Linux backend (logind, scan codes to evdev, the layout of the monitors, the clipboard formats) are tested on every platform.

## 0.7.4

- Change: **the menu of the top bar (theme, language, edit, settings, log out) is as small as the other menus**: a row is 25 px with 12 px text instead of 36 px with 14 px, the menu is 158 px wide instead of 198 px, the counter of the updates is a small mark.

## 0.7.3

- Fix: **the square icon buttons are square** (the cross of a dialog and of the window headers was 28x24, the up and down buttons of the groups 32x18 with a small icon off the centre). One rule now: an icon button is as wide as it is tall, 29 px (24 px for the compact one, 44 px on a phone), and carries the icon of the size Pixelarticons is drawn for (24 px in a 29 px button, 16 px in a 24 px one). It covers the buttons of the top bar, the cards, the server page, the Files and Dispatcher buttons, the move buttons of the groups, the snippets, the dashboard editor and the firewall rules.
- Fix: **the snippet and the user menus of a terminal window were taller than the buttons** (the list is a `.sel-list`, whose items have their own padding, and the buttons inside added theirs: 32 px instead of 24). An item is 24 px, like the items of the list of the groups and like the small buttons.

## 0.7.2

- Change: **the sizes follow the header of a floating window** (a 24 px button, 11 px text, a 36 px header), the only part that had the intended size. The header of a dialog is that header now (the title 14 px, the close button 24 px); a collapsed block ("Agents", "History", "Same from the terminal", the blocks of the settings and of the Metrics tab) is a thin bar of about 36 px instead of 64; the items of the dropdown menus (snippets, user, the menus of the buttons) are as tall as a small button (24 px, 11 px text); `.btn.sm` is one size everywhere (it was 33 px outside a window); the basic button and the field are 12 px text / 29 px instead of 13 px / 33 px, the top bar is 45 px instead of 57; the buttons of the server update stay in one row (a narrow panel shrinks them instead of moving the last one down). Phones keep the 44 px touch targets.

## 0.7.1

- Change: **the icons that were text characters are Pixelarticons too.** 0.7.0 replaced the drawn icons only; the buttons that used a character stay behind: minimize, maximize and close of the windows, the cross of the dialogs and of the rows and chips (Docker, Firewall sets, DNS, Fail2ban), the up and down buttons of the groups, the snippets and the firewall rules, the check mark of the chosen item in the menus (`ActionMenu` and `ContextMenu` got `checked`), the marks of the update and job stages, the arrows of the traffic on the cards, the Overview and Metrics, the tree and audit twists, the breadcrumbs, the arrows of the key panels, the move buttons of the dashboard editor and "to the end" of the logs. What stays text: "1920×1080", "×3", the "a → b" of versions and changes, and the legend of the traffic chart.

## 0.7.0

- Fix: **the buttons "Files" and "Dispatcher" were smaller than their neighbours** in the header of a window and on a tab: they were as tall as the icon. They are as tall as a button with words now, and nearly square (the remote desktop passes the size of the header, as the others do).
- Change: **all icons of the interface are the Pixelarticons set** (2.4.2, MIT, the license is in `web/src/lib/ui/pixelarticons-LICENSE.txt` and in `NOTICE`) instead of the hand-drawn 9x9 ones: the buttons, the tabs of a server page and the phone bar, the Console, the card buttons, the terminal keys, the dock of the windows, the marks of the security checks, the file icon, the pause and play of the logs, the menu. One place gives the paths (`ui/pixelart.ts`) and one maps the names (`ui/pixicons.ts`); the old inline drawings are gone. Pixelarticons is drawn on a 24x24 grid, so it is sharpest at 24 px (and 12 px on a 2x screen); the sizes that the buttons had (18, 16, 14, 13.5 px) are kept, so the icons are scaled there and a little softer. The icon for the Dispatcher is `analytics`, for the Assistant `mouse`. The logo and the picture of the home screen are not touched.

## 0.6.1

- New: **the buttons "Files" and "Dispatcher" on every connection.** Two icon buttons on the bar of the terminal, of the remote desktop (RDP) and of the Assistant, in a tab, in a floating window and in the Console. "Files" opens the "Files" tab in a floating window (the same as the item of the context menu of the Console); a button is there for whoever has the right for the module.
- New: **the Dispatcher works on Linux too** (the terminal has its button). Processes: the same list and sorting; "End" sends SIGTERM and "Force end" SIGKILL (the confirmation says so); services: systemd units with the filters, sorting, Start, Restart and Stop. The computer's system is read once when the window opens, and the texts follow it. A kernel thread such as `[kworker/0:1]` is shown whole.
- Dev: the buttons are one component (`assistant/ServerShortcuts.svelte`), the pixel icon `tasks` is new.


## 0.6.0

- New: **the Dispatcher in the Assistant.** An icon button on the bar of the Assistant (window, tab and the Console; shown to whoever has the right "Processes" or "Services") opens a floating window like the Task Manager, one per server, closed with the cross. **Processes:** refreshes every 3 s, sorted by any column (process, PID, user, CPU, RAM; the second click turns the order over), the totals of CPU and RAM in the headers, cells get warmer with the load, search by name, PID and user; "End" and "Force end", both with a confirmation and an audit entry. **Services:** the filters All / Running / Stopped / Failed, sorting by a column, "Restart" and "Stop" for a running service, "Start" for a stopped or failed one; protected services ask for confirmation as on the "Services" tab. A tab the person has no right for is not shown.
- Change (Windows agent): **"Force end" ends the process together with every process it started** (the tree, like `taskkill /F /T`; the deepest first, system processes and the agent are skipped; a parent that started later than its child is not taken for a parent, its PID was reused). "End" ends that process only. Windows has no softer way that a service can use for a window in the session of the person, so what is not saved is lost in both cases; the texts of the confirmation say so. **The Windows agent needs this version** for the tree; an older one ends only the process in both cases. Linux is not affected. The rules are in `dispatcher.ts` (sorting and actions, tested) and `agent/proctree.go` (tested).


## 0.5.4

- Fix: **the picture settings window of the Assistant blinked while it was moved** ("Loading..." and the form again). Every move gives the window a new object, and the form took that as a new computer and read the settings once more (an unsaved edit was lost too). The form follows the id of the computer only now.

## 0.5.3

- Fix: **a failed Windows service was counted on the dashboard ("1 service failed") but not marked in the "Services" list.** The counter takes the automatic services that stopped with an error, while the list showed every stopped service as "inactive". The list now marks the same services as "failed" (the filter "Failed" and the red row work as on Linux), both use one rule (`serviceFailed`, tested on Windows). **The Windows agent needs this version** (Updates page).

## 0.5.2

- Fix: **copy and paste from the keyboard in the remote desktop (RDP).** The client of the browser sent Cmd of a Mac to Windows as the Windows key (Cmd+C was Win+C), and it synchronised the clipboard only by itself in the background, which needs HTTPS and a permission that Safari does not give to a timer. Now Cmd works as Ctrl (a Cmd tapped alone is still the Windows key), Ctrl+V and Cmd+V send your clipboard to the computer first and then type the paste, and after Ctrl+C, Cmd+C and Cmd+X the clipboard of the computer is fetched into yours; a refusal of the browser is told once. The rules of the keys are in `desktop/keys.ts` (tested). Not tried on a real Windows computer.

## 0.5.1

- New: **the picture settings of the Assistant open in a floating window.** The item "Quality and frame rate…" no longer takes you to the "Management" tab (from a floating Assistant or the Console that left the page); it opens a small window with the same card (presets, colours, frame rate, traffic limit, "lower the quality by itself", the pointer), one per server, also in the Console (it is listed among the windows) and on the Assistant tab of a server page. A change takes effect at once, and the line under the screen shows the result. The card is one component (`AssistantQuality`) for the tab and the window; the presets and the traffic estimate moved to `quality.ts` (tested).
- Change: **the Assistant has no blue focus frame around the screen** any more (it covered 2 px of the remote picture's edge and showed after every mouse click).
- New: **the line under the screen can be hidden**: the item "Information" in the "More" menu (a tick means shown). One choice for every window and tab of the Assistant, remembered in the browser (`localStorage`, `linager.assist.info`); in the mode "Window fits the picture" the window refits at once.

## 0.5.0

The first stable release with the **Assistant** for Windows computers and the view **"Console" ("Пульт")**. It gathers everything of 0.4.0-beta.1 to 0.5.0-beta.2 below. One database migration (`00018`, the picture settings of the Assistant); the server updates as usual, **the Windows agents need this version for the Assistant** (the panel updates them from the "Updates" page; an older agent just does not offer the new tabs). Linux agents are not affected.

- New: **the Assistant**: the view and control of the console or of an RDP session of a Windows computer in the browser, like Aspia or Radmin. It is not a new RDP session (the person at the computer stays, Windows Home works), no password is asked: access follows the Linager rights (the operator module "Assistant", off by default; no consent prompt, every opening, closing and change is in the audit log). A tab "Assistant" and a window, a button on the cards of Windows servers, the session is chosen from a list. The picture is taken by a helper the agent starts in the session (GDI, JPEG tiles, adaptive quality under a traffic limit); the mouse and keys come back as scan codes. It follows the desktop Windows sends the input to, so the **lock screen, the sign-in screen and UAC prompts** are seen and controlled; **Ctrl+Alt+Del** goes to the console (a switch for the Windows policy "Software SAS generation" is in "Management"); the **text clipboard** works with Ctrl+V, Ctrl+C and Ctrl+X (on a Mac Cmd works as Ctrl) and from the menu; **several monitors** (one or all as one picture); an option to leave the pointer of the computer out of the picture (off by default, your own pointer has no lag); display modes (picture fits the window, window fits the picture, window fills the browser, picture at 100%, full screen).
- New: **the "Management" tab** (Windows servers, group "Network and protection"): presets, colours (24 bit, 16 bit, 256, grey), the frame rate (1-30), the traffic limit in Mbit/s, "lower the quality by itself", the pointer, Ctrl+Alt+Del; the remote desktop (RDP) **on and off** (a confirmed action; while it is off, or for Windows Home, the "Desktop" tab and menu items are hidden, and they come back at once when it is turned on); the Windows sessions now.
- New: **the view "Console" ("Пульт")** next to "Cards" and "Map" (not on a phone): no summary tiles or filters, a side list of servers by groups with a switch of what a click opens (terminal, RDP, Assistant), tabs of the open sessions beside it, and a right click "Files" that opens the whole "Files" tab in a floating window. **The sessions belong to the Console**: they stay connected while you switch between the tabs, look at the cards or open a server page; a hidden Assistant is paused. The windows are listed at the bottom of the side list; the open tabs, the mode, the folded groups and the Files windows are remembered and come back after a reload.
- Not done: a terminal that outlives the tab (it needs a persistent shell on the agent), the folder of a terminal or of a Files window after a reload, a pause for a hidden RDP tab.
- The details of every step are in the entries of the betas below.

## 0.5.0-beta.2

- Fix: the monitor icon of the display button of the Assistant was small in the tab (and in the Console). The small icon (13.5 px) is only for the header of a floating window, whose text is 11 px; in a tab the icon is 18 px again (`ActionMenu` got `iconSize`).

## 0.5.0-beta.1

- New (beta): **the view "Console" ("Пульт")** next to "Cards" and "Map" (not on a phone): no summary tiles or filters, only the side list and the window. At the top of the side list a switch of what a click opens (terminal, RDP, Assistant: an icon and the number of servers that have it; RDP only for Windows with RDP on, the Assistant for Windows). Below, the servers by groups (a group folds) with a status dot, the name and the mark LIN or WIN; a server that is offline is grey and does not open. A click opens the session in a tab beside the list (not a floating window), above it the tabs of the open sessions (with the buttons "<" and ">" when they do not fit); a second click on the same server in the same mode shows the tab that is open. **The sessions belong to the Console, not to a server page:** they stay connected while you switch between the tabs, look at the cards or open a page of a server, and a terminal keeps what is on its screen. The hidden Assistant is paused (a new frame, `Pause`: the computer stops taking pictures until the tab is shown), RDP is not.
- New: **Files in a floating window.** A right click on a server in the Console: "Files" opens the whole "Files" tab (tree, listing, create, upload, download, copy, move, archive, the editor in its own window) in a floating window, one per server; "Open the server page" is next to it. The windows (these ones, the terminals, the editors) are listed in a separate area at the bottom of the side list ("Windows · N"): a click minimizes or restores, a cross closes; the dock of floating windows is hidden while the Console is on the screen.
- New: **what you worked on is remembered.** The open tabs and the tab in front, the mode of the side list, the folded groups (`localStorage`, `linager.pult.state`) and the Files windows with their place and size (`linager.pult.files`) come back after a reload or a sign-in; the sessions reconnect themselves. A terminal opens again in the home folder (its screen is not restored: the shell ends with the connection). Not done: a terminal that outlives the tab (it needs a persistent shell on the agent).
- Fix: the monitor icon of the display button in the header of the Assistant was too big next to the 11 px text of the buttons. A pixel icon in a small button is drawn at 13.5 px (`PixIcon` got a `size`; 1.5 px per square, exactly 3 device pixels on a 2x screen), the other icons stay at 18 px.
- Dev: the simulator (`linager-sim -windows`) introduces itself with a Windows OS name (`helloOS`), so the Windows hosts are Windows in the panel without a manual fix.

## 0.4.0-beta.5

- Fix: **the buttons in the header of the Assistant window were bigger than those of the Desktop and the terminal** (13 px text instead of 11 px). The menus of the session, the display mode and "More" are small buttons now, as the neighbours are; `ActionMenu` got a `compact` option, the "More" menu of the Desktop window uses it too. The icon of the display button does not make its button taller.
- Fix: **in the mode "Window fits the picture" the bottom of the picture (the taskbar of Windows) went under the stats line** when the picture was taller than the page: the window was cut to the page and the picture, shown at 100%, was cut with it. Now a picture that does not fit is scaled down as a whole and the window takes its proportions, so nothing is cut off. The window also measures what it needs around the picture again if the real picture area comes out another size (the stats line wraps in a narrow window).

## 0.4.0-beta.4

- Change: **the toolbar of the Assistant.** The session button just says "Session" (the list still describes every session). A new button with a monitor icon holds the **display mode**: in a floating window "Picture fits the window", "Window fits the picture" (the default: the window gets the size of the picture at 100% and follows it when the picture changes, as far as the page holds it) and "Window fills the browser"; in the tab "Picture fits the window" and "Picture at 100% (scrolls)"; "Full screen" is in both. Resizing the window by hand leaves the "Window fits the picture" mode, the maximize button of the header is the same as "Window fills the browser". The items "Scale" and "Full screen" are gone from the "More" menu. `ActionMenu` can show an icon.
- Change: the "Configure" link under the screen of the Assistant is gone in the tab too (it was removed from the window in beta 1); the way to the settings is the item "Quality and frame rate..." of the "More" menu and the "Management" tab.

## 0.4.0-beta.3

- Change: **the pointer of the computer is not drawn into the picture by default** (the setting is now `show_cursor`, off unless the box in "Management" is ticked; an earlier record keeps the pointer out too). Your own pointer is shown over the screen and moves without delay.
- New: **the clipboard works with the usual shortcuts** in the Assistant: Ctrl+V sends the text of your clipboard (taken from the paste event of the browser, which needs no permission, also over HTTPS) and then presses V on the computer; Ctrl+C and Ctrl+X fetch what was copied there into your clipboard. On a Mac Cmd works as Ctrl for all keys (a Cmd tapped alone is the Windows key). The menu items stay.
- New: **the "Desktop" tab and menu items are hidden while the remote desktop (RDP) is off** (and for Windows Home, which has none): the server page and the menu of a tile and a row on the dashboard. The Windows agent reports `desktop_off` with every sample (the registry only: `fDenyTSConnections`, the edition), so the change shows on the dashboard in a few seconds; turning RDP on or off in "Management" shows or hides the tab at once, without reloading the page.
- Default of the picture: a new computer, and any whose settings were never changed, is on the "Normal" preset (24 bit, 15 frames, 4 Mbit/s, lowering the quality by itself, no pointer in the picture).

## 0.4.0-beta.2

- New (beta): **the Assistant, stage 2.** The helper follows the desktop Windows sends the input to (the thread is attached to it with `OpenInputDesktop` and `SetThreadDesktop`, every Windows call goes through one locked thread), so **the lock screen, the sign-in screen and UAC prompts are seen and controlled**; a badge "Lock / sign-in / UAC screen" shows in the stats line and the header (`Stats.desktop`). **Ctrl+Alt+Del**: the agent takes it out of the stream and sends the secure attention sequence itself (`SendSAS`, a service only), on the console session; the button is off for other sessions. The "Management" tab got a switch for the Windows policy "Software SAS generation" (`assistant.sas`, confirmed, audited) because Windows ignores the sequence from a service without it. **Text clipboard** both ways on request (up to 1 MB, menu items "Send my clipboard" / "Get the computer's clipboard"; the browser writes the answer only if it asked for it; the audit entry of the close counts them). **Several monitors:** the "More" menu picks a monitor or all of them as one picture (the Hello frame lists them, `Monitor` frame 20 chooses; mouse positions are mapped over the virtual desktop, DPI awareness is per monitor). 
- New: **an option to leave the pointer of the computer out of the picture** (`hide_cursor` in the settings, a box in "Management"): the browser then shows its own pointer without delay; with the option off (default) the canvas hides the local pointer, which stage 1 did not.
- Change: the helper loop works on one `assistHost` (picture, input, displays, clipboard, desktop, pointer), implemented by Windows and by the drawn computer of the simulator and the tests (two displays, a clipboard, a lock screen that Ctrl+Alt+Del switches). The relay is no longer blind: it reads the frames that go up to take out Ctrl+Alt+Del. Not verified on a real Windows computer: the switch to the Winlogon desktop, `SendSAS` and the policy, the clipboard of another session, a second display.

## 0.4.0-beta.1

- New (beta channel): **the Assistant for Windows computers, the view and control of the console or of an RDP session in the browser**, like Aspia or Radmin. It is not a new RDP session: the person at the computer stays, Windows Home works, no password is asked (access follows the Linager rights, the new operator module "Assistant", off by default; no consent prompt, every opening and closing is in the audit log). A tab "Assistant" next to "Desktop" (with the "open in a window" button), a button on the cards of Windows servers on the dashboard and an item in the menu of a tile and a row. The session is chosen from a list (the console and the active RDP sessions; a disconnected session has no screen). How it works: the agent starts a helper (`linager agent assistant-helper`, the same file) in the session with a copy of the service token moved to that session; the helper takes the screen with GDI, compares it in 64x64 tiles and sends the changed tiles as JPEG over the stream of the agent; the mouse and the keys come back (scan codes, `SendInput`). The helper calls the agent back on the loopback with a one-time token. A new package `internal/assist` holds the wire format and the encoder (colour reduction, tile comparison, traffic bucket with adaptive JPEG quality), the loop of the helper is independent of Windows and runs over a drawn screen in the simulator and in the tests.
- New: **the "Management" tab** (group "Network and protection", Windows servers): presets, colours (24 bit, 16 bit, 256, grey), the frame rate limit (1-30), the traffic limit in Mbit/s or none, "lower the quality by itself"; saved per computer (migration `00018`, `servers.assistant`) and sent to the sessions that are open. The same tab turns the **remote desktop (RDP) on and off** (a confirmed action; off forbids new connections and closes the firewall rule, open sessions stay; the agent and the Assistant do not depend on RDP) and lists the Windows sessions.
- Limits of this version: no lock screen and UAC prompts, no Ctrl+Alt+Del key in practice, no clipboard, only the primary monitor, no sound, the pointer is drawn into the picture. The helper runs as SYSTEM: an antivirus may need an exception for `linager.exe`. Not verified on a real Windows computer (the CI checks the structures, the encoder and the relay; the start of the helper in a session, the screen and the input are for the test machine).
- Dev: `agent.RunOptions.ExtraStreams` adds stream handlers (the e2e test of the panel runs the Assistant over a drawn screen); the Windows simulator (`linager-sim -windows`) offers the Assistant with sessions, a drawn desktop and a working RDP switch.

## 0.3.13

- Fix: **the network charts (Overview, Metrics) were empty on LXC containers** although the interface table showed the speed and the traffic. The total for the charts is the sum over the physical interfaces (so that a Docker host does not count a bridge and veth ends twice), and an interface counted as physical only if sysfs had a `device` entry for it; the `eth0` of a container is one end of a veth pair and has none, so the sum stayed 0. Now a host with no physical interface counts the interface of the default route (`/proc/net/route`, the lowest metric), and without a default route every interface that is up and not virtual by name. Hosts with a physical card are not changed. Tests: the choice for a host with a card, a container with and without a default route, a stale default route; the parsing of the route table.

## 0.3.12

- Fix: **the summary tiles of the dashboard shrink together with the scroll, and the servers do not go under the filter bar until they have.** The first 54 px of a wheel scroll over the list go into the shrinking (the hints fold away, the number gets smaller, the padding goes down; a number property `--p` from 0 to 1 drives it and is smoothed over 0.12 s, so a step of a mouse wheel is not a jump); the rest scrolls the list. Scrolling back up to the top of the list grows the tiles again. The list's bottom edge follows frame by frame, so the page does not jump. Keys, the scroll bar and touch (no wheel) snap the tiles to the strip. Nothing changes when the list is too short to scroll, on a phone, or with "reduce motion" (no smoothing).

## 0.3.11

- Change: **the four summary tiles of the dashboard shrink to a thin strip while the list of servers is scrolled** (the label and the number in one line, no hints); at the top of the list they are full again. On a phone they stay the strip of four cells they already were. The list takes the room the tiles free; the change is made with two thresholds, so the strip does not flicker at the edge, and only when there is enough list left to scroll.
- Fix: on a phone the close button of a dialog is the same pixel icon (18 px) as the other header buttons, not a small text "×".

## 0.3.10

- New: **a badge with the number of Docker updates in the side menu of the server page**, next to the "Docker" item (and in the "Sections" sheet and the bottom bar on a phone), like the one of the "Updates" item. It counts the containers with a newer image (`Sample.ImageUpdates`, ignored containers are not counted), hidden at 0 or while unknown; the tooltip says "Docker images with updates: N".
- Change: **shorter badges on the tiles of the Map view.** "reboot required" is `R!` (`П!`), "updates: N" (packages or Windows updates) is `U↑: N` (`О↑: N`), "images: N" (Docker) is `D↑: N` (`Д↑: N`), both agent badges (update available, outdated) are `A!` (`А!`; the colour tells them apart); the full text is the tooltip. The other badges and the card view are unchanged.

## 0.3.9

- Docs: **the README (en, ru) and the landing page are brought up to date.** New: the Windows agent with the remote desktop, editing a Docker container, ignoring updates, the top bar with the menu, the phone layout, the Linux and Windows install links. A block about Windows and a block about the phone layout on the landing, a Windows and an "Add server" tab in its screenshot gallery, "Windows and adding servers" and "Docker: editing a container" in the README. The "new in 0.1.69" labels are gone, and Windows is no longer called beta (README, landing, site, docs).
- Docs: **all screenshots (`docs/screenshots/en` and `ru`) are taken again** on the 10% smaller interface with the new top bar and icons: dashboard (light and dark), server page, metrics, terminal, files, updates, Docker, firewall, security, users, network, the access restriction and its journal, the phone. New: `windows-overview`, `windows-disk`, `windows-users`, `windows-updates`, `docker-edit`, `add-server`.
- Dev: the agent simulator (`linager-sim -windows`, built with `-tags sim`) enrolls simulated Windows hosts (a Windows OS name, the Windows answers of users, updates, disk, network and services); the sample data of Docker is more like a real host, the history of the disk no longer sits at 100%. A normal build is not affected.

## 0.3.8

- Change: on the server page the note, reboot and delete buttons of the top bar stand next to the menu button, to the right of the "live" clock (they were to the left of it).

## 0.3.7

- New: **editing a Docker container.** The menu of a container has an "Edit..." item with a window of five tabs: Main (name, image, restart policy, command), Ports, Volumes, Environment, Resources (memory and CPU limits). Every field is marked "in place" or "recreate". The name, the restart policy and the limits are changed in place, the container keeps running; the image, the command, ports, volumes and variables recreate it the same way "Update image" does (stop, rename, create, start, check; if anything fails the old container comes back). Before applying, the window lists the changes and asks for confirmation; the work is shown in a live log. The checks (names, image, ports including ports taken by another container, absolute paths, variable names) are made in the window and again on the agent. A compose container changes only the restart policy and the limits. The settings are sent in a request body and the stream carries a one-time token, so passwords in variables are not in URLs or in the audit log (it gets the names); the action is journaled as `docker.container.edit`. Tests: the command split/join, the checks, the plan (in place or recreate, compose), reading the settings, the in-place update, the recreate with ports/volumes/variables, a port taken by another container, the rollback, and the one-time token. See `docs/*/modules.md`.
- Dev: the image update (`plainUpdate`) and the editor share one replacement routine (`swapContainer`); the simulator (`linager-sim`) answers `docker.config` and `docker.edit`.

## 0.3.6

- Fix: **0.3.4 and 0.3.5 were published without the Windows files** (the MSI and the Windows agent): a new test did not build on Windows (0.3.4), then one of its checks (the file mode 600) does not apply to Windows (0.3.5), so the Windows part of the release failed, and the rest was published anyway. This release has the changes of 0.3.4 and all the files. Use 0.3.6 instead of 0.3.4 and 0.3.5.

## 0.3.5

- Fix: the tests of the Linux-only counting of updates live in a file for Linux only. (This release still lacks the Windows files, see 0.3.6.)

## 0.3.4

- Change: **the server page has its header in the top bar.** The back button, the name and the state of the server stand next to the logo, and the note, reboot and delete buttons are icons on the right (with tooltips). The block under the top bar and the line "Debian... · address · linager-agent..." are gone: the system is in the "System" card of the Overview, the address in the table of the interfaces, the version at the bottom of the side menu. The "last seen" time of an offline server is the tooltip of its badge. The phone keeps its own header.
- New: **ignoring updates of single packages and Docker containers.** The "Actions" menu of a package (Updates tab) and the menu of a container have an "Ignore" item, like the services: the item stays in the list (dimmed, marked "ignored") but is not counted in the dashboard, in the badges of the side menu and in the "can be updated" numbers. The agent keeps the lists (`ignored.json`, mode 600) and counts without them, so it works with the real numbers; "Install all" still installs everything, "Update marked" skips ignored containers. The actions are in the audit log. Tests: the lists survive a restart and are private, bad names are refused, ignored packages and containers are left out of the counts, the command.

## 0.3.3

- Change: **the whole interface is about 10% smaller**, on the computer and on the phone. Done in whole pixels, not with a zoom, so the 2 px lines, the shadows and the pixel font stay sharp: the font sizes go down by a step (12 to 11, 13 to 12, 14 to 13, 16 to 14), the paddings, gaps, widths and heights by a tenth. On the phone the buttons and rows keep their 44 px touch size and the fields keep 16 px (iOS would zoom the page otherwise).
- Change: **the icons are redrawn on a 9x9 grid** and shown at 18 px, so every square is exactly 2 px and the icons are sharp on 1x, 2x and 3x screens (the old 8x8 icons at 20 px had 2.5 px squares and were blurred on some screens). The icons of the card buttons and of the terminal are shown at 16 px for the same reason.
- Dev: the agent simulator (`linager-sim`, built with `-tags sim`) answers the commands of the modules (services, processes, updates, network, firewall, security, Docker, disk, users, logs) with sample data, so every tab can be looked at without a Linux host. A normal build is not affected.
## 0.3.2

- Fix: **an agent update from the panel failed with "context deadline exceeded" after exactly 2 minutes** on a slow link. The agent gave every command two minutes, the download of the release (about 35 MB) included. Now the update command has **10 minutes** (`protocol.AgentUpdateTimeout`), the other commands keep two; the server waits for the answer 12 minutes instead of 4. Tests: the limit of the update command and of another one.
- New: **a detailed journal of an update**, to find out why it is slow or fails. The agent (`journalctl -u linager-agent`) writes `update: …` lines: the start (versions, architecture, time left), the answer to the binary request and how long it took, the progress of the download every 10 seconds (bytes, percent, average rate, rate of the interval, seconds without a byte), every stage with its length, and on an error the stage, the reason and whether time ran out; also `command timed out` for any command that hit its limit. The server (`journalctl -u linager`) writes `agent update: …` lines (the command and its wait, the stages the agent reported, a drop of the connection during the update with the step, the agent coming back on the new or the old version, the confirmation, an error, a rollback) and, for every release file given to an agent, `release file: sent` with the bytes, milliseconds and rate, or `the transfer did not finish`. See `docs/*/updates.md`. Tests: the stages, a failed stage, a timeout, a refusal and the download progress in the journal.

## 0.3.1

- Change: **the top bar of the dashboard.** The view switch (Cards, Map) moved from the page into the top bar: view switch, Add server, menu. The menu button (three lines) opens a list: theme and language (they switch in place and keep the menu open), Edit, Settings (Profile) and a red Log out. While the dashboard is being edited, a **Done** button stands in the top bar. The line "27 servers" above the summary is gone (the count is in the Online card). On other pages and on the sign-in screen the top bar has only the menu; on a phone the bottom bar and its "More" sheet stay as they were, the view toggle and Add server are in the top bar.
- Fix: **"invalid mount" in the Disk tab of a Windows server** when counting the used space: the panel accepted only mount points that start with "/", and a Windows volume is "C:". Test: `TestValidMount`.
- Fix: the Users tab of a Windows server had a wide horizontal scroll: a long description of a built-in account (it was never wrapped) widened the table. Descriptions and group names wrap now.

## 0.3.0

The first stable release with the **Windows agent** (beta feature, see `docs/en/windows.md`). It gathers everything of 0.3.0-beta.1 to beta.15 below; there is no database migration, a server and its Linux agents update as usual.

- New (beta): the agent for Windows x64 (10/11, Server 2016 and newer) as a Windows service with an MSI package: metrics, services, processes, event log, terminal (ConPTY), files, disk, users, Windows Update, network settings with a rollback, reboot, and a **remote desktop in the browser** (RDP through the panel, no extra software). The agent updates itself from the panel; the dashboard cards and the map tiles show a Linux or Windows badge.
- New: install of a Windows agent by a link, one PowerShell command (the panel gives a command for the outside address and one for the local network); the server has a second ECDSA certificate for Windows clients, which cannot verify Ed25519.
- Fix: releases with a label such as `beta.11` are compared by number (they were taken for older than `beta.9`).
- Fix: the external install link takes the site address, not the bare host name of the server; the local one prefers an IP address.
- Change: a new host whose clock differs from the server's by more than two minutes is refused with a clear message instead of "bad signature". **Set the time and the time zone of a new computer before the install.**

## 0.3.0-beta.15

- Fix: **the "external" install link used the host name of the server** (`https://homeSRV-linager:43752/...`) instead of the address of the site. A name without a dot was taken for a name from the internet, and it stood first in `agents.hosts`. Now a bare host name counts as local; the external command uses the site address (a domain or a public IP of `agents.hosts`, or the address the panel was opened with), and the local command prefers an IP address of the local network to a name. Test: `TestJoinHostsBareNameIsLocal`.

## 0.3.0-beta.14

- Fix: **the install link did not work from Windows PowerShell at all** ("Could not create the SSL/TLS secure channel"). Two causes: the certificate of the agent port has an Ed25519 key, which Windows (Schannel) cannot verify in TLS, and Windows 10 and Server 2019 have no TLS 1.3. The server now has a **second certificate with an ECDSA P-256 key** (`agents-ec.crt` and `agents-ec.key` in the data directory; a server that was installed before makes it at the start, for the same hosts). The listener offers both: Go picks the first one the client can verify, so agents and wget keep the Ed25519 certificate and its pins, and a client without Ed25519 gets the ECDSA one. The Windows install command pins the fingerprint of the ECDSA certificate, the script gives the agent the fingerprint of the main one. Tests: which certificate a client with and without Ed25519 gets, the fingerprints in the command.
- Fix: the Windows install command left its filter of certificates switched on for the whole PowerShell window, so every later HTTPS request in it failed ("could not establish trust"). The command now switches it off at the end, and the script does so before the installation.
- Docs: `docs/*/windows.md` tell how to install from a local file (a computer that cannot reach the panel over HTTPS, or an offline one).

## 0.3.0-beta.13

- Fix: the Windows install command failed with "Could not create the SSL/TLS secure channel". The agent port accepts only TLS 1.3, and Windows PowerShell on older systems (Windows 10 before 2004, Windows Server 2019) has none, and the command only asked for TLS 1.2. Now the command asks for TLS 1.3 and 1.2 (the first where the system has it), and **the agent port serves a client that cannot speak TLS 1.3 with TLS 1.2, without a client certificate, and only on the install link routes** (`/v1/join/...`); every other route answers such a client with 403, and agents always use TLS 1.3, so the protection of the agent connection is unchanged. Tested: a TLS 1.2 client gets the install script and is refused on the agent routes.

## 0.3.0-beta.12

- Fix: **a release such as `beta.11` was taken for older than `beta.9`.** The label after the dash was compared as text ("beta.11" is below "beta.9" letter by letter), so a server on beta.9 did not offer beta.10 or beta.11, and an agent refused an update to them as a "downgrade". The numbers in the label are now compared by value, like semantic versioning does (beta.9 < beta.10 < beta.11, a number below a word, a label without a number below one with a number). Test: `TestPreReleaseNumbersAreCompared`. **A server or an agent of beta.9 or older still has the old comparison**, so it cannot update to this release from the panel: update the server by hand with `sudo linager update --version v0.3.0-beta.12 --allow-downgrade`, and an agent by installing the new MSI over the old one (or, on Linux, `linager agent update --version v0.3.0-beta.12` after the server is updated; the agent of a beta older than beta.10 may need the same by hand). From this release on the updates from the panel work as usual.

## 0.3.0-beta.11

- New (beta): **the "Disk" tab for Windows servers**, the same tab as on Linux: the volumes with a forecast of when they fill up (the agent keeps a history), the tree of folders and the pie (system and programs, user profiles, temporary files, other, free), and the confirmed ways to free space: temporary files, the downloads of Windows Update, the Recycle Bin, the Delivery Optimization cache, crash dumps and reports, `Windows.old`. The Windows agent speaks the Linux protocol (`disk.state`, `disk.scan`, `disk.clean`); the server allows the new kinds of cleanup.
- New (beta): **install of the Windows agent by a link: one PowerShell command.** The tab "Install by a link" of "Add server" has a Linux or Windows switch. The Windows command checks the certificate of the server by its fingerprint (a small C# class in the command), downloads the installer package from the server (`/v1/join/<link>/msi`), compares it with the signed release, writes the one-time code of the link to a file that only SYSTEM and the administrators can read, installs with `msiexec` and starts the service; the service pairs with the code, so the computer appears in "Confirmations" ready to be confirmed in one click, with no key and no `enroll.txt`. The script is served at `/v1/join/<link>/windows` (readable first). The release manifest has a new entry `windows_msi` for `linager_windows_amd64.msi`, cached by the server like the other files.
- Change: the **Users** and **Updates** tabs of Windows servers look like the Linux ones: the users as a table with a search, the filters (enabled, administrators, signed in now), the groups as tags and a menu of actions in the row; the updates with the number and the security count, the buttons "Check", "Install security" and "Install all", the table with a filter and the log of the installation. The sessions are a table below the users.
- Tests: the Windows disk (volumes, tree, categories, refusals), the pin of the install command against a TLS server in Windows PowerShell on a Windows runner (the right fingerprint is accepted, another is refused), the text of the command and of the script, the Windows file and the MSI in the cache. **Not checked:** a real install by the link from a new computer through your panel (with a release that has the MSI), the cleanup of `Windows.old` and of the update downloads on a real machine.

## 0.3.0-beta.10

- Fix: the Windows tabs had red buttons with red text, so the confirmation button and the "Delete" and "End session" buttons showed no label. The confirmation is the solid red button with a readable label again; the row buttons of dangerous actions are outlined. Checked in the browser.
- Change: the adapters of the Windows "Network" tab look like the Linux ones: a card per adapter with its name, the tags UP or DOWN, physical or virtual, DHCP or static and the address in the folded line; the open card has the facts (description, MAC, MTU, mode, IPv4, gateway, DNS, speed) and the edit form inside it instead of a window.

## 0.3.0-beta.9

- New (beta): **Users, Updates and Network tabs for Windows servers.** *Users:* local accounts and groups (add with a required password, set a password, enable or disable, change groups, delete) and the signed-in sessions with "End session"; the built-in administrator (SID -500) and the last enabled administrator are protected. *Updates:* Windows Update on the computer itself (title, KB, size, severity, security), install the selected or all updates with a live log, the number of updates and "restart required" on the dashboard (searched once an hour). *Network:* the adapters (state, DHCP or static, IPv4, gateway, DNS, MAC, speed, MTU) and the change of one adapter with **an automatic rollback after 30 seconds unless confirmed**, done by the agent through a one-shot Task Scheduler task and by `recoverNetChange` after a restart. New agent modules `users`, `winupdate`, `network` (Windows only; an agent of beta.8 or older gets them with the update from the panel); one server route `POST /api/servers/{id}/win/{module}/{action}` with the table of allowed actions, the operator rights `users`, `apt`, `network`, and audit entries `win.users.*`, `win.network.*`. Docs: `docs/en/windows.md`, `docs/ru/windows.md`, section 12o of the architecture.
- Tests: the validation of names, groups and network changes (every platform); on a Windows runner the whole life of a local user (create, groups, disable, password, delete, refusal to delete the built-in administrator), the adapters, the confirmation rules, the search of Windows Update. **Not checked:** installing updates and changing an adapter (a real rollback after a cut connection) on a real machine; take a snapshot of the virtual machine before you try the network change.

## 0.3.0-beta.8

- New: the button "open in a window" next to the item "Desktop" in the side menu of a Windows server, like the one next to "Terminal". It opens the remote desktop in a floating window (one per server). Checked in the browser.

## 0.3.0-beta.7

- Fix: the remote desktop showed a black screen after the sign-in: the screen of the RDP client stays hidden until the page asks it to show (`setVisibility(true)`), and the page did not. Found on the first real session. Only the screen was affected: the connection, the sign-in and the audit rows were fine.

## 0.3.0-beta.6

- New (beta): **remote desktop of a Windows server in the browser.** The tab "Desktop" (after "Terminal"), a floating window like the terminal and the item "Remote desktop" in the context menu of a Windows tile on the map. The RDP client (IronRDP, WebAssembly, MIT or Apache-2.0; `@devolutions/iron-remote-desktop` 0.11.0 and `-rdp` 0.7.0, pinned) is part of the panel and loads when the desktop is first opened (about 2 MB compressed); nothing is installed. The browser talks RDP to the panel over a WebSocket (the protocol RDCleanPath, in `server/rdcleanpath.go`), the panel carries it through the agent to the Remote Desktop service of the computer (`127.0.0.1:3389`, the port from Windows): the port is not opened to the network. The person signs in with a Windows account; the client signs in itself (CredSSP), the password is not stored or logged, only the login is remembered in the browser. The bar of the window has **Ctrl+Alt+Del** and a "More" menu: Task Manager, Windows key, Win+L, Win+R, Alt+Tab, text clipboard both ways, scale (fit or 100%), the resolution that follows the window, full screen, disconnect. New agent module `desktop` (Windows only) with the state of the remote desktop and the confirmed action "Turn remote desktop on" (the setting, the firewall group and the service); new right `desktop` for operators (off by default); the audit log has `desktop.open`, `desktop.close` (with the login as typed and the duration) and `desktop.enable`. One desktop per computer at a time. The content security policy now allows WebAssembly (`wasm-unsafe-eval`) and `data:` in `connect-src` (the client loads its module from a data address). The scripts and styles of the panel are sent compressed (cached gzip), so the 6 MB client is 2 MB on the wire. Docs: `docs/en/windows.md`, `docs/ru/windows.md`, `docs/design/ui-spec.md`, section 12o of the architecture.
- Tests: the RDCleanPath handshake and relay against a fake RDP server over TLS (a refusal without TLS, a wrong version, garbage, no request), the DER layout, the TCP pump of the agent, the compressed assets. Checked in the browser against the real server: the window and the form, the WebAssembly client loading under the new policy, the connection reaching the proxy and the agent, the audit rows. **Not checked: a real Windows session** (login, picture, input, clipboard, Ctrl+Alt+Del): the Mac has no RDP server and the Windows runner has no desktop to show. This first run on a real machine is yours.

- Fix: the badge "Linux" / "Windows" is now also on the tiles of the **Map** view of the dashboard (beta.5 had it on the cards only). It sits in the top right corner of the tile next to the name, which is cut with an ellipsis when it does not fit. Checked in the browser.

## 0.3.0-beta.5

- New: **a badge "Linux" or "Windows" in the corner of every server card** of the dashboard (the card view and the phone card; in the edit mode it sits after the name, next to the edit buttons). The platform comes from the OS name the agent reported (a Windows name starts with "Windows"); the Windows badge uses the accent colour, the Linux one is muted; the full OS name is in the tooltip. The map tiles and the list are not changed. Checked in the browser against the real server with one server marked as Windows. Docs: `docs/design/ui-spec.md`.
- This release is also the target for the first update of a Windows agent from the panel (`0.3.0-beta.4` to `0.3.0-beta.5`): the agent is replaced by the signed exe, the stages are shown on the Updates page, and an agent that does not reconnect rolls back by itself.

## 0.3.0-beta.4

- New (beta): **the panel updates a Windows agent.** The release manifest has a new entry `windows_amd64` (not an architecture, so servers and agents of earlier releases ignore it) for `linager_windows_amd64.exe`; the server caches the file with the others, verifies it again before every distribution and gives it to the agent at `binary?arch=windows_amd64`. The agent checks the signed manifest and the checksum, saves the running exe as `linager.prev.exe`, moves the running file aside (Windows can rename a running program), puts the new one in its place and restarts the service with a helper process. The stages and the Updates page are the same as for Linux agents. **Rollback:** a one-shot task of the Task Scheduler (`LinagerAgentRollback`, SYSTEM, after 70 s) runs the old exe, which stops the service, restores the old file and starts the service; the new version cancels the task with its first connection to the server. By hand: `linager.exe agent update`. Agents of beta.1 to beta.3 cannot update this way (they have no code for it): the table says "new MSI X" until the MSI of beta.4 or newer is installed once. The product version in the Windows program list stays that of the MSI after a panel update (cosmetic). Docs: `docs/en/windows.md`, `docs/ru/windows.md`, section 12o of the architecture.
- Fix: Windows network counters: some drivers (for example the emulated Intel PRO/1000 of a hypervisor) leave the total in `InOctets` / `OutOctets` empty; the agent now takes the larger of the total and the sum of the unicast, multicast and broadcast octets, from the normal and the raw adapter table, then the old 32-bit counters. If an adapter that is up still reports no bytes, the agent writes it once to `agent.log`. Checked on a Windows runner; on the reporting machine Task Manager shows zero too, so it may be the virtualization.
- Tests: the Windows file in the cache (download, verify, tampered file, a release without it), the endpoint choice, the by-hand rule for old agents, the stage and checksum tests of the updater now run on Windows too, and on a Windows runner: replacing a file that is open, restoring the old file, the real scheduled task (create, find, delete), the rollback command, and the service restart command in the MSI smoke test. **Not checked:** the whole update from the panel on a real machine (the restart started from inside the service, a failed update that rolls back).

## 0.3.0-beta.3

- Fix: Windows network counters (rates and totals of the adapters) were still missing on some machines. The agent now reads the whole table of adapters in one call (`GetIfTable2Ex`) and matches it to the adapters by index and by name, falling back to a call per adapter. If an adapter that is up still has no counters, the agent writes the adapter and the reason once to `C:\ProgramData\Linager\agent.log` (search for `network counters`): send those lines if the numbers are still empty. Checked on a Windows runner (two adapters, counters present). The reason on the machine that showed no numbers was not found.

## 0.3.0-beta.2

- Fix: the Windows agent now reports network metrics. The counters of each adapter are read on their own (`GetIfEntry2Ex`, with the link speed), so one adapter that does not answer no longer takes all the others with it. Checked on a Windows runner.
- Fix: a page opened before an update asked for script files of the old build, and the server answered with the page of the application (status 200) instead of an error, so a window that loads its code on demand (the file editor) stayed empty. A missing file in `/assets/` is now a 404, and `index.html` is sent with `Cache-Control: no-cache`, so a new release is picked up at once. Test: `TestStaticMissingAssetIsNotThePage`. This is the likely cause of the empty editor window reported on the beta; it was not reproduced, so if it still happens after a hard reload of the page, the browser console tells more.

## 0.3.0-beta.1

- New (beta): **the agent for Windows** (x64: Windows 10 / 11, Server 2016 and newer). It connects to a Linux server like the Linux agent and has the modules that map onto Windows directly: metrics and inventory (CPU, memory, disks, adapters, uptime, processes, "restart required"), processes (list, end), services (list, start, stop, restart, startup type, through the Service Control Manager), logs (Windows event logs, followed live), the terminal (PowerShell in a ConPTY pseudo console, as SYSTEM), files (the drives at the top of the tree, `/C:/Users/x` paths) and reboot. Apt, disk cleanup, network, firewall, security, users and Docker are Linux-only: their tabs are hidden for a Windows agent. Install with the MSI package (`msiexec /i linager_windows_amd64.msi /qn SERVER=host:port`): it registers the service `LinagerAgent` (SYSTEM, automatic start, restarted after a failure); the service pairs with the server by itself and writes the key and the check code to `C:\ProgramData\Linager\agent\enroll.txt`. Keys and state are kept in a folder open to SYSTEM and the administrators only (DACL, the counterpart of mode 600). The panel does not update a Windows agent: the table on the Updates page says "new MSI X", the update is a new MSI installed over the old one. Docs: `docs/en/windows.md`, `docs/ru/windows.md`, section 12o of the architecture.
- Change: the code is split by platform with build tags. The Linux-only files of the agent got `//go:build !windows`, the registration of modules moved to `registry_unix.go` and `registry_windows.go`, the Windows build of `cmd/linager` is the agent only. Linux behaviour is unchanged (module lists, protocol and migrations are the same; the next migration is still `00018`). A new dependency: `github.com/shirou/gopsutil/v4`, used on Windows only.
- Release: `windows.yml` (called by `release.yml`, can be run by hand) tests the Windows code on a Windows runner, builds `linager_windows_amd64.exe` and the MSI (WiX v4), installs the MSI, checks that the service runs and removes it. Both files are added to `SHA256SUMS` and signed; the manifest does not describe them. A failed Windows job does not block the Linux release. CI also vets and builds the Windows agent on every push.
- Tests: the path, event-log query, OS name and dangerous-service logic (every platform, `winutil_test.go`); metrics, services, processes, files, the terminal, the module list (Windows runner, `windows_test.go`); Linux tests are unchanged. **Not checked on a real Windows machine or a fleet**: pairing through the MSI, long-running behaviour, other Windows versions. Not in this beta: updating the agent from the panel, one-click install by a link, arm64, code signing (SmartScreen or an antivirus may warn).

## 0.2.9

- Fix: in the terminal window the buttons "User" and "Snippets" were taller than the other buttons; they are now the size of the buttons in the window of the file editor.
- Fix: the side menu of a server stays in place under the top bar while the page scrolls, and it is never taller than the free part of the screen, so it no longer makes the page scroll by itself when the panel on the right is short. A long list of tabs scrolls inside the menu, the footer with the agent version stays. On a narrow screen the menu is still the dropdown it was.
- Change: the one-off cleanup that 0.2.8 added for the rollback is removed: the migration `00017`, the cleanup of `agent.yaml` and `gateway.json` when an agent starts, the line in the dashboard that forgot the stored link style, their tests and the section 12o of the architecture. A database that is already at version 17 opens as before (checked: a database at version 17 opens with migrations that end at `00013`). An installation that went from 0.2.4 to 0.2.7 straight to this release keeps the old tables and the `gateway:` line; they are not used. The next new migration is `00018`.
- Docs: the mockups of the server page show an address from the private range instead of a public one.
## 0.2.8

- Change: **the Scheme view of the dashboard (0.2.4, 0.2.5) and the Gateway module (0.2.6, 0.2.7) are taken out again.** The project is back to the functionality of 0.2.3: the code, the tab, the module, the tests and the docs of those releases are gone (their entries below stay as history). Servers, metrics, users, notes and the ways to add a server are as they were in 0.2.3.
- Upgrade from 0.2.4 to 0.2.7 without leftovers. The migration `00017` removes what those releases added to the database: the tables `gateways`, `gateway_devices` and `gateway_events`, the column `dashboards.scheme` and the module "gateway" in the access of operators. Metrics, servers, users and the audit log are not touched (the entries `gateway.*` and `dashboard.scheme` stay in the log, it is history). The migrations `00014` to `00016` no longer exist; a fresh install goes from `00013` to `00017`, and the cleanup finds nothing to remove there. An agent removes its own leftovers when it starts: the line `gateway:` in the `modules:` block of `agent.yaml` and the file `gateway.json` in its data directory. The browser forgets the stored link style of the removed view.
- Tests: the cleanup migration (`TestRetiredLeftoversAreRemoved`) and the cleanup of an agent (`TestRemoveRetiredAgentModules`, `TestRemoveRetiredData`). Checked by hand: a database at schema version 16 made by the 0.2.7 binary, with a server, a metrics row, gateway data, a layout and an operator with the module, was migrated by the new binary to version 17: the leftovers are gone, the metrics, the server and the audit entry are intact, and the server starts on it.

## 0.2.7

- Fix: the gateway module of an agent could start a second pass right after the first one: a wake-up (a new configuration) that came before the loop of passes had read the configuration stayed in the channel and was taken for a new request. The loop now drops such a wake-up when it reads the configuration. The extra pass was harmless, only a repeated scan.
- Tests: the data races that `go test -race` found in the banner test of the gateway (pipe variables reused by goroutines) are gone, and the pass test no longer depends on the timing of the loop. The tests of the gateway were run 15 times with the race detector.

## 0.2.6

- New: **the Gateway tab** (stage 2a; group "Network and security", for agents with the new module `gateway`). The agent looks for devices in the networks the administrator chose, and the panel shows what was found: name, address, MAC and manufacturer, open ports with what the service said (the SSH banner, the title of a web page), how it was found, when it appeared and was last seen, and a journal of appeared and gone devices. Scanning is off until the administrator turns it on (a confirmed action, in the audit log); the agent's own networks (by its interfaces, VLANs labelled) are offered, other networks are added by hand (IPv4, from /30 to /24, up to 16; a larger network is offered to be split into /24; a public network only with an explicit confirmation, and it is scanned by ping and the short port list only, at a lower rate). Ways to find a device: ARP (own network), ping, a short list of TCP ports (a refused connection also shows a host is there), reverse DNS, banners. A device is "gone" after two passes in a row without an answer; the manufacturer comes from the IEEE OUI table built into the binary (about 40,000 entries; random MAC addresses have none); a device that is a server of the panel is marked "agent: name"; the administrator can give a device a name of its own and leave it off the map (the map comes in the next stage). Only administrators change anything; an operator with the module "Gateway" reads. The agent keeps its configuration and scans without a link to the panel; the panel and the agent check the networks by the same rules (`internal/gwnet`). Mockup: `docs/design/next/gateway.html`; docs: `docs/ru/modules.md` and `docs/en/modules.md` (module gateway), `docs/design/ui-spec.md` (tab 13), section 12p of the architecture.
- New (stage 2b of the Gateway): **names and the kind of a device.** For devices that are up the agent also asks over mDNS (the `.local` name and the announced services), NetBIOS (Windows and Samba names) and SSDP with the UPnP description (title, manufacturer, model, type; only in the network the agent is attached to, only from the address that answered, no redirects, 32 KiB at most), under the existing network option, now called "Look up names and types of devices"; none of it is done in a public network, and mDNS and NetBIOS also go through a router. The panel works out the kind of each device when it shows it (router, hypervisor, NAS, printer, camera, TV, speaker, Windows computer, phone, smart home device, server) with the reasons ("port 554, manufacturer Hikvision"), so better rules apply to data already collected; the table shows the kind as a tag and has a filter "All types", the device window shows the kind with its reasons, the mDNS services and the UPnP description. The agent marks the default gateway of the network as the router. Migration 00016. Docs: the module gateway in `docs/ru/modules.md` and `docs/en/modules.md`, tab 13 of `docs/design/ui-spec.md`, section 12p of the architecture.
- Tests (2b): the DNS wire format, NetBIOS answers, the UPnP description and its safety limits, mDNS and NetBIOS against fake responders on real loopback UDP sockets (agent); the table of kinds and the ingestion of services and UPnP through the API (server). Not verified on a real network: how real printers, TVs, Apple devices and routers answer, and SSDP multicast.
- Tests: the rules of the networks, the parsing of the ARP table and the routes, the banners, a pass over a fake network, the persistence of the configuration (agent); the configuration API with its checks, roles and audit, and the ingestion of passes (appeared, gone after two passes, a changed DHCP address, a replay, what the administrator set survives) on the server; a real-socket scan of loopback is available with `LINAGER_REAL_NET=1`. Not verified on a real Linux network: ARP, raw ICMP and the routing table (no reachable Linux host was available); the code was checked on loopback sockets, against a simulated agent and by cross-compiling for linux/amd64 and linux/arm64.

## 0.2.5

- Fix: the "Around" link style looked like "Tracks" for a fleet of more than 16 servers. The router worked only up to 16 servers and quietly gave the tracks above that; in the compact form it found no way at all (with 24 servers 0 of 24 links) because the rings of nodes were packed so close that the panel was walled in. Now "Around" spreads the nodes out so that there are corridors between them and works up to 60 servers (24 of 24, 58 of 60 links; about 0.2 s for 60 servers); above 60 the tracks are used and a note next to the switch says so. The layout with corridors is used only while "Around" is chosen. Tests: the router with corridors for 3 to 40 servers.

## 0.2.4

- New: **the "Scheme" view of the dashboard** (a third view next to "Cards" and "Map"; on a phone the single view button became three icons). The panel stands in the middle, the servers on rings around it, with the name and the state of each. Every link is drawn in the colour of the state and squares run along it from the server to the panel, slow, medium or fast by the traffic of the server (below 50 KB/s, below 2 MB/s, above). A click on a server lights its way to the panel and greys everything else; a strip under the scheme shows the details and the buttons "Open" and "Terminal". Servers, the panel and a whole group (by its label) can be dragged; the background shifts the view; zoom by the buttons "-", "+", "1:1" and "Fit", or with Ctrl/Cmd and the wheel. A large fleet is not turned into dots: the nodes keep their size and the scheme grows. The switch "Links" offers straight lines, right-angle links on shared tracks and right-angle links that go around servers and each other where possible (up to 16 servers). The places of the servers are saved on the server, for each user separately (migration 00014, `PUT`/`DELETE /api/dashboard/scheme`, returned by `GET /api/dashboard`); "Reset layout" returns the automatic one. Mockup: `docs/design/next/scheme.html`; docs: `docs/design/ui-spec.md` and section 12o of the architecture.
- Tests: the layout, the zoom, the tracks and the router (`web/src/lib/dashboard/schemeLayout.test.mjs`); the saving, the limits and the isolation between users on the server (`TestDashboardScheme`).

## 0.2.3

- Updates page, the table of agents: the "Stages" link under the progress bar of an agent that is being updated is gone (the row already says "step N of 8: name" and shows the bar; the full list of stages stays on the page of the server). The link remains for an agent whose update failed or was rolled back, where the list shows where it stopped.

## 0.2.2

- Docs: the README (en, ru), the landing page (en, ru) and the introduction of the site tell about the new ways to add a server (confirm a key, an install link, an install over SSH) and about the Linager menu that opens after an install. The landing got a "Three ways to add a server" block in the install section and a line in the install animation; the README got an "Adding servers" row in the table of features and a rewritten "Add a managed host" paragraph with the `wget … | sh` command.
- Fix: the note button next to "Reboot" (and the pencil next to the cross in the note window) could be a little taller or shorter than the text buttons, depending on the font metrics of the browser: the icon buttons had a fixed height while the height of the text buttons follows the font. The rows now stretch their buttons to one height (`align-items: stretch`), so the note button, "Reboot" and "Delete server", and the pencil and the cross, always have the same height and the same top edge. Checked in the browser with line heights from 14 px to 28 px.

## 0.2.1

- After an install the Linager menu opens, as if the person had typed `linager`: `install.sh` (the install from GitHub) and the script of an install by a link end with "Press Enter to open the Linager menu" (in Russian when `LANG` is Russian) and then run `linager` on the terminal. The prompt comes after the wizard's summary, so the addresses and the generated administrator password can be read first. The menu is not opened after a failed install, without a terminal (automation, `ssh` runs) or with `--no-tui`. `install.sh` no longer `exec`s the wizard; the link script removes its temporary files before it hands the terminal to the menu. Tests: the generated link script is valid shell, uses wget without sudo and ends with the menu; `install.sh` is valid shell and has the same ending; the ending was also run in a pseudo-terminal (prompt in both languages, Enter opens the menu, no terminal ends quietly, `--no-tui` skips it); `shellcheck install.sh` is clean.

- Install by a link: the command no longer has `sudo` (some systems do not have it; run it as root) and uses `wget` instead of `curl` (wget is in the base system of Debian and Ubuntu, curl is not): `wget -nv -O- --no-check-certificate --pinnedpubkey 'sha256//…' 'https://host:port/v1/join/lk_…' | sh`. `-nv` keeps the errors visible (an empty script piped into `sh` would end silently). The script of the link and the install over SSH download the binary with `wget` too (and install `wget` on the host when it is missing). Not verified on a real host: that `wget --pinnedpubkey` works together with `--no-check-certificate` (wget 1.21 on Debian 12/13 and Ubuntu 22.04+; wget refuses an unknown option, so an old wget fails instead of skipping the check).
- The note button on the server page and the pencil in the note window are the size of the other buttons of the project (36 px squares), and the empty note text has the missing space.

## 0.1.78

- New: **a note on a server.** On the server page, left of the "Reboot" button, an icon button opens the "Note" window with free text (up to 20,000 characters) in Markdown. The pencil next to the cross starts editing; "Cancel" and "Save" end the edit without closing the window (`Ctrl+Enter` saves, `Esc` in the editor cancels, the cross and a click outside refuse to close over an unsaved text). A small square on the button says that a note exists. Everyone who sees the server reads the note (on a phone the button is in the header), an administrator changes it. The Markdown renderer (`web/src/lib/markdown.ts`) escapes everything first and adds the markup afterwards: headings, bold, italic, strike, code and code blocks, nested lists with tasks, quotes, rules, links limited to `http`, `https` and `mailto`; HTML in a note is never run. Migration `00013` (`servers.note`, `note_updated_at`, `note_updated_by`); `GET /api/servers/{id}` carries the note, `PUT /api/servers/{id}/note` saves it (administrators; the audit gets `server.note` with the length, not the text). `Modal` got header actions and a separate `Esc` handler. Tests: the API against a real database (save, normalizing line ends, the length limit in characters, an unknown server, no text in the audit, operator and auditor read but cannot write) and `node --test web/src/lib/markdown.test.mjs` (escaping, unsafe links, quotes in attributes, bare addresses, code spans, blocks, odd input). Docs: `docs/ru/modules.md`, `docs/en/modules.md`.

- New: the "Add server" window has three tabs: **Confirmations** (the pending requests, the connected servers that are not on the dashboard, the connection details of the client), **Install by a link** and **Install over SSH**. Mockup: `docs/design/next/add-server.html`.
- **Install by a link.** The panel makes a link (lifetime, number of servers, an optional group, optional allowed networks, optional automatic approval) and shows two commands, an external one and a local one: `curl -fsSk --pinnedpubkey sha256//… 'https://host:port/v1/join/lk_…' | sudo sh`. The agent port serves the script and the binary of the cached, verified release to whoever has a valid token (`GET /v1/join/{token}` and `.../binary`), the key of the server is pinned in the command, and the script checks the binary against the signed manifest. `linager install agent` and `linager agent enroll` take `--join-token`. A request that came by a link needs no key: one click in "Confirmations", or none with automatic approval; the name of the server is the one the agent reports, the group is the one of the link. Only the hash of a token is stored (migration `00012`); a token can be limited to networks, to a number of uses and in time, and can be revoked; every step is in the audit journal (`join.create`, `join.revoke`, `enroll.join`, `enroll.approve`). API: `GET/POST /api/join-tokens`, `DELETE /api/join-tokens/{id}`; `GET /api/enrollments` has `via` and `needs_key`.
- **Install over SSH.** The panel connects to a new host with a password or a key, shows the host key to confirm, checks the system, systemd, disk, rights (asks for the `sudo` password when needed), that the host can reach the client port of the server, and an existing agent; then it installs the agent with a one-shot token that approves itself, shows the stages and the output, and rolls the host back (`agent uninstall --purge`, the server entry removed) when the agent does not connect. Secrets live only in memory for the length of the install and are never in the log or the audit; loopback, link-local and multicast targets are refused, `ssh_install.allowed_networks` in `server.yaml` narrows the range; a password is accepted over HTTPS only. API: `POST /api/ssh-install`, `GET/DELETE /api/ssh-install/{id}`, `POST .../answer`, `POST .../install`.
- Tests: the install links end to end against a real database and a real agent (valid, spent, revoked, limited-network and self-approving links), and the SSH installer against an in-process SSH server (host key, sudo with a wrong and a right password, an unreachable port, an unsupported system, a wrong password, a failed install with the rollback, targets and sessions, no secret in the state, the log or the audit). Docs: `docs/ru/install.md`, `docs/en/install.md`.

## 0.1.77

- Agent update: the panel shows the stages with their times instead of two states ("download" and "restart"). Why only two were seen: the server kept only the last step of the run and the panel asked every 2 seconds, so the stages that take milliseconds (verify, backup, replace) were never caught, and everything after the restart was one "restart" until the agent came back. Now the server keeps the timeline of the run (migration `00011`, `agent_updates.steps`) and the panel draws it as a list with marks, durations and details: the download with its size (`7.2 of 18.4 MB`), the signature check, the backup, the replacement with the rollback timer, the restart, and then the stages that the server sees by itself: **agent offline** (with the seconds left before the rollback), **the new version connected** and **confirmation**. The list is on the server page (the banner) and on the Updates page (the "Stages" button in the row of the agent); after an error or a rollback it stays and marks where it stopped. Only the current run is kept. In the agent: every stage sends an event when it begins and when it ends (`state`, `bytes`, `size` in `update.event`; agents of older versions keep working: their events are turned into the same list), the download reports its progress once a second, the new version sends a "confirmed" event after cancelling the rollback timer, and the binary is checked after it has been downloaded into a file that is not executable yet (it becomes executable only after the signature and the checksum are verified). The rollback delay (70 s) moved to `protocol.AgentRollbackDelay`. Tests: the stages of an old and of a new agent, the drop, hello, confirmation, rollback and the watchdog (database), and `Apply` end to end against a signed release, including a tampered binary.

## 0.1.76

- New: `linager` without arguments in a terminal opens an interactive menu (the logo, the state and numbered actions). The mode is found on its own: the server menu, the agent menu, a picker with two cards when the host has both, or an offer to install when there is neither. The state refreshes every 5 seconds. Server items: update, backup, restore (a list of archives), the administrator password, turning off the access restriction, the server fingerprint with the enrollment command, restart, logs. Agent items: enroll, update, restart, logs, remove. The items run the usual subcommands (through `sudo` for a user that is not root), dangerous ones need a confirmation, and the server actions are written to the audit journal as "CLI". Without a terminal `linager` still prints the help. Docs: `docs/ru/menu.md`, `docs/en/menu.md` (also on the site). Tests: detecting the roles, navigation, the confirmation, the password form, the dictionaries.
- New: `linager server reset-password --login L --password-file F` sets a new password for an existing user, lifts a sign-in lock-out and ends the user's sessions (until now `create-admin` worked only on an empty database). It writes an audit entry.

## 0.1.75

- Fix: on the dashboard the server group picker was lower than the filter buttons next to it. The items of the toolbar groups now stretch to the height of their row.

## 0.1.74

- Fix: the last line of the terminal window (the prompt) was cut off by the bottom edge. The terminal fits its rows to the height of the element it sits in, and that element had padding and a frame that were counted as free room. The frame and padding are now on an outer block and xterm sits in an inner one without them.

## 0.1.73

- Fix: a server update rolled back with "the new version did not become healthy: admin panel answered 403 Forbidden" whenever the admin access restriction was on and did not list 127.0.0.1 (or "only through trusted proxies" was ticked). The health probe of the updater (a plain GET of the panel root from the server itself, without `X-Forwarded-For` and without `text/html` in `Accept`) is now let through the restriction by the server; every other request is judged as before. The fix is on the server side because the update is run by the updater of the version being replaced, so it works for the update to this version too. Test: the guard lets the local probe in and refuses a browser, a proxied request, other paths, writes and other hosts.

## 0.1.72

- Admin access: the "Trusted proxies" and "Access journal" blocks are collapsed by default; "Access restriction" stays open.

## 0.1.71

- Server update, progress dialog: it no longer freezes on the first step and then ticks everything at once. The panel is served by the service that the update stops (from "Stopping the service" to "Start and check"), so for a few seconds it cannot learn the progress. The dialog now says so: the steps that had not finished at its last answer are shown as going on, with a seconds counter and an explanation, and when the server is back it shows the real result. The updater records when every step began and ended (`started_ms`, `finished_ms` in `update-status.json`), and the dialog shows how long each step took.

## 0.1.70

- Admin access: the white and black lists accept host names next to addresses, for a connection without a fixed public address (DDNS, for example `home.example.duckdns.org`). The server resolves the names once a minute and judges by the addresses they point to (IPv4 and IPv6); the list shows them with the time of the last check and a "Refresh" button. A name is added only when DNS knows it. When DNS stops answering, the last known address stays in force (it is stored and survives a restart) for 24 hours. A name that has no address blocks saving, like locking yourself out. Names are not allowed among the trusted proxies. New `POST /api/access/resolve`; `GET /api/access` and `POST /api/access/check` carry `hosts`.
- Tests: the restriction is in force from the first request after a start (a regression test).

## 0.1.69

- New settings section "Admin access" (Settings → Admin access): restricts who may open the admin panel. Three modes: off, white list (whatever is not listed is refused) and black list (whatever is not listed is allowed), a separate list for each, judged by the real client address. A checkbox "Only through trusted proxies" refuses direct connections to the port. "Check an address" shows what the server would do with an address, and the panel tells what happens to you before anything is saved. The restriction applies to the admin panel port only; the agent port is not affected.
- The trusted proxies (the addresses whose `X-Forwarded-For` is believed) are edited in the same section. The panel shows how the current request arrived and offers to add that proxy with one click. A connection from any other address is judged by its own address, so the local network can still connect directly while the internet comes through the reverse proxy. `admin.trusted_proxies` in `server.yaml` is used until something is saved in the section.
- Saving is refused when it would lock you out, when everybody is trusted (`0.0.0.0/0`), when a proxy that sends `X-Forwarded-For` is not in the list (otherwise the whole internet would look like the proxy) or when the white list is empty. If access is lost anyway, `linager access reset` on the server turns the restriction off (the lists stay); a running server applies it within seconds.
- Access journal: page opens, sign-ins (good and failed) and refused requests with the client address and the proxy it came through; filters, "to the white/black list" in one click, retention 7, 30 or 90 days. Changes of the settings are written to the audit log (`access.update`, `access.retention`, `access.reset`). New migration 00010.
- Settings: the sections are in a new order: Profile, Users, Server groups, Snippets, Admin access, Updates, Log.

## 0.1.68

- Updates, "Linager server": after a check that finds a newer release nothing pops up any more, the block just shows the button "Update to ...". The release notes open only by the button "Release notes" (without an update button in the dialog).
- The progress of a server update is a dialog now (it is gone from the block): it opens when the update is confirmed, lists the steps and the result, and after a good result it closes by itself in 5 seconds or by the OK button. After an error or a rollback it stays until OK. A dialog is also opened if a running update is seen after a page reload.

## 0.1.67

- Security: the "State" block is folded by default (its header shows the verdict, for example "4 things need attention"), and fail2ban moved to the first place, before "State" and "Now in the system". Same order on a phone.

## 0.1.66

- Updates, "Linager server": the notes of a release are shown in a dialog instead of a list inside the block. After a check that finds a newer release the dialog opens by itself (with a button to update right away), and the new button "Release notes" opens it any time. When the server is up to date the button shows the notes of the latest release. `GET /api/updates` now fills `server.notes` for the latest known release also when no update is available, and adds `server.notes_version`.

## 0.1.65

- Updates: the blocks "Agents" and "Same from the terminal" are folded by default, like "Update history". The header of "Agents" tells what needs doing: "to update: N" (the agents that can be updated, including failed and rolled-back ones), "all up to date", or "update running" while a rollout is in progress.

## 0.1.64

- Updates: the block "Update history" is folded by default (the header shows the number of records), like the other folded blocks.

## 0.1.63

- Phone, Firewall: "Ports" is no longer a tab of the segmented control but a folded block under the rules (closed by default, the header shows the number of listening ports), like on a desktop. The control keeps Rules, Lists and Log.
- Network (wide screen): the primary interface is a column of its own on the left, the other interfaces are a column of folded rows on the right (closed by default, a click unfolds a row in place). The badges (state, kind, primary) stand under the interface name. Under 900 px the columns stack.
- Side menu: the arrow of the fold button was redrawn as a clean symmetric pixel arrow (it was lopsided).

## 0.1.62

- Metrics: the blocks "Events in period" and "Metric retention" are folded by default (the header shows the number of events).
- Processes: new sort "By name" (all processes, alphabetically; "Show" gets 100 and "all", the agent caps a list at 2000). The rows show CPU and RAM as bars, the command as the executable name plus muted arguments, the state as a tag with a hint, and the end button is compact.
- Network: the primary interface comes first and is open, the others are one-line rows (name, state, kind, address, traffic) that unfold on a click, folded by default. DNS can be edited (new `POST /api/servers/{id}/network/dns`, audit entry `network.dns`): 1-3 name servers and up to 6 search domains. The change goes through the same confirm-or-roll-back window as the interfaces. The agent writes where the host keeps DNS: `/etc/resolv.conf` (atomic rewrite), a drop-in `/etc/systemd/resolved.conf.d/linager.conf` under systemd-resolved, or the `dns-*` lines of the primary stanza with resolvconf; netplan hosts stay view-only. `network.state` gets `dns_editable` and `dns_backend`.
- Firewall: two blocks like on the Metrics tab. "Rules" is always open, "Ports" (ports and connections, top remote addresses, how to read) is folded by default and loads only when opened.
- Security: "Now in the system", fail2ban and "State" stay open, the other blocks (failed attempts, logins, keys) are folded by default. "State" became a checklist: a verdict ("Everything is fine" / "N things need attention"), one row per check with a mark, the value and, for every check that is not fine, a hint what to do. Phone: the accordions follow the same order.
- Docker: the agent checks the images of its containers by itself, 60 seconds after start and then every 6 hours (the button uses the same code). The number of containers with a newer image (`image_updates` in the sample, -1 = unknown) is a tag "images: N" on the server card (warn from 5) and a part of the summary hint under the updates figure. A new shared component `Fold` is used for the folded blocks.

## 0.1.61

- Overview: the four bars (CPU, RAM, network) are filled at once when the page opens. `GET /api/servers/{id}` now returns `recent`, the last 60 raw samples (CPU, RAM, receive and send rate) from the stored metrics, and the page seeds its bars from them instead of starting empty and collecting samples live. RAM and network were empty before, CPU had only 12 values.

## 0.1.60

- Phone: the line with the number of servers above the summary is gone (the summary strip already shows it).

## 0.1.59

- Phone: the buttons in the header of a terminal window (user, snippets, keys, copy, paste) stand next to each other on the left instead of being spread over the whole width.
- Phone: with the keyboard open, the terminal (the tab and the floating windows) no longer shows the page through the gap between its key row and the keyboard. That strip, where the translucent keyboard and its accessory bar of newer iOS sit, is filled with a solid background behind the terminal.

## 0.1.58

- Phone: the lightning bolt of the snippets button was redrawn (a clean pixel bolt). Everything at the bottom edge (the tab bar, the button bars of dialogs, the dock of terminal windows) is lifted by at least 16 px above the rounded screen corners and the bars keep a margin at their sides; the fill of the bars still reaches the edge.
- Server groups moved to the settings (new section "Server groups", administrator only): create, rename, delete and, new, arrange the groups with the up and down buttons. The "Groups..." button of the dashboard is gone, on a phone and on a desktop. The order of the groups is kept on the server (migration 00009, `PUT /api/groups/order`, audit entry `group.reorder`) and is the order of the group list on the dashboard and in the access settings.

## 0.1.57

- Phone: while a layer is open (the terminal, a floating window, a dialog, a sheet) a finger move that cannot scroll anything inside it is cancelled, so the page no longer moves or bounces behind it, and the visual area does not pan while the keyboard is up. The content of a dialog and the list of a sheet still scroll.

## 0.1.56

- Server page: a square icon button at the right end of the "Terminal" item of the side menu opens the terminal in a floating window (shown while the server is online and the terminal module is allowed).
- Phone layout, fixes after the first real use: the page behind a full-screen layer (floating terminal window, dialog, sheet, drop-down list) no longer scrolls with the finger; the Terminal tab has no "open in window" button on a phone (a window stacked a second terminal over the tab); the button bar at the end of a dialog sits exactly on the bottom edge of the sheet; no gaps under the pinned bars (firewall and network draft/rollback, apt install, selection bar of Files, search bars of Metrics and Services, the toolbar of the dashboard); the dock of minimized windows no longer hides the last row of a page.
- Phone: "Terminal as user" in the action sheet of a user works again; the group picker moved out of the pinned row of the dashboard; map tiles lay their meters out as rows; the sign-in page no longer scrolls by 1 px; chart labels no longer overlap in English; fields of the terminal use 16 px.

## 0.1.55

- Phone layout, redone from scratch (up to 720 px, designed for an iPhone 14 Pro Max, mockup `docs/design/next/mobile.html`): a pinned top bar and a bottom bar instead of the drop-down menu (Servers, Linager updates, Log, More; on a server page Overview, Terminal, Files, Services and "Sections" with every tab by group). Drop-down lists, action menus, context menus and all dialogs open as sheets from the bottom edge, the buttons at the end of a dialog stay in reach, and the large dialogs fill the screen. No swipes; controls are 44 px high, fields use 16 px so iOS does not zoom.
- The viewport no longer scales the page to 0.9 and covers the notch and the home indicator (`viewport-fit=cover`, safe-area insets).
- Dashboard on a phone: the four tiles are one strip, the filters, search and the card/map switch are one pinned row, a card is shorter (no chart) and opens the server by a tap, its terminal button opens the Terminal tab. Edit mode has 44 px buttons.
- Server page on a phone: one header (back, section, server and state, actions), the frame around the tab is gone; every tab was adapted: tables became rows with an action sheet, the terminal and the logs fill the whole height with a row of special keys above the keyboard, the folder tree of Files is a sheet, the draft/apply/rollback bar of the firewall and the network is pinned above the bottom bar, the settings window starts with a list of sections.
- Terminal: the floating window opens 20% larger by default (864 x 528 instead of 720 x 440); a size you set yourself is kept.

## 0.1.54

- Theme: the panel no longer follows the light or dark setting of the system. The theme you pick with the button in the top bar is kept in the browser and shown after every reload; until you pick one it is dark. The colour of the browser bar on phones follows the chosen theme as well. Server only, agents need no update.
- Users: the tab shows all accounts by default (the "Regular" and "System" buttons narrow the list when pressed). The "Add user" window has two columns, so it fits a window of 720 px in height even with many groups, and the hint of a password option is shown only for the chosen one.
- Terminal: a "User" drop-down in the toolbar of every terminal window, like the one of the snippets: it lists root and the accounts that have a shell (read from the Users module, the chosen one is ticked) and starts the shell again as the picked account. The title of the window follows (`user@server`). The button is shown to administrators and to operators who were given the Users module. Needs agent 0.1.53 or newer.

## 0.1.53

- Users (new agent module `users`, tab "Users" in the group "Network and security"): the local accounts of a server. A table of the regular accounts (UID 1000 and up) and, on request, the system ones: rights (sudo, sudo without a password, superuser), groups (`sudo` and `docker` are marked as almost root), shell, last login with the address, sessions now. A row opens the properties window: sudo (none / with a password / without a password), the groups the panel offers, the shell, a lock of the account (an expired account, so neither a password nor a key works, and the sessions are ended). Add: login, description, shell, home, a generated or typed password (the browser makes it, it is shown once and goes to `chpasswd` through stdin), sudo, groups, an SSH key, with the commands shown before they run. Menu: change the password, end the sessions, delete (with the home directory or without, a typed name to confirm, the sessions and processes are ended first). Root and system accounts are never changed; the only unlocked user with sudo cannot lose the rights or be locked or deleted while root cannot log in. Every change asks for confirmation and goes to the audit log (`hostuser.*`, the password is not logged). It is a root module: an operator sees the tab only when the administrator gave them "Users".
- Terminal as a user: the "Terminal" button of a row opens a floating terminal window as that account (`runuser -l`, no password needed; the agent checks the name against `/etc/passwd`). The window has the same frame as the others (drag, resize, minimize, maximize), one window per user. It needs the Terminal module too. Needs agent 0.1.53; the tab is hidden for older agents.
## 0.1.52

- Server page: the tabs moved from the top row to a sidebar on the left, split into groups: General (Overview, Metrics, Terminal), System (Services, Processes, Logs, Updates), File system (Files, Disk), Network and security (Network, Firewall, Security) and Applications (Docker). Every tab has a pixel icon; a group is folded with a click on its title (the group of the open tab stays open). Counters: the number of apt updates on "Updates" (red when some of them are security updates) and of failed services on "Services". The button at the bottom folds the menu into a narrow column of icons (a hint shows the name on hover). The state is kept in the browser. A group whose tabs are all hidden (a disabled agent module, an operator without the module) disappears. Up and Down move between the tabs. On a narrow screen the menu is a drop-down with the current section on top. The page shows the group and the name of the open tab above the panel. Addresses `#srv-<name>/<tab>` are unchanged. Server only, agents need no update.
## 0.1.51

- Releases: `manifest.json` now has an `assets` map with the binary of every architecture (name, SHA-256, size); the top-level `sha256` and `size` still describe the amd64 binary, so agents of earlier releases keep updating. The server downloads, verifies and caches every binary of a release and gives an agent the one for its own architecture (`/v1/release/<ver>/binary?arch=`; an agent that sends none gets amd64). The agent checks the downloaded file against its own entry of the signed manifest. First step of arm64 support for agents.
- Build and release: `make build` produces `linager_linux_amd64` and `linager_linux_arm64` (`ARCHES=amd64` builds one), a release carries both binaries and one `.deb` per architecture (`linager_amd64.deb`, `linager_arm64.deb`), `SHA256SUMS` lists all of them and `manifest.json` has a checksum for each. CI runs the tests on an arm64 runner as well. 
- Installer: `install.sh` now accepts arm64 (a Raspberry Pi 4 with Raspberry Pi OS 64-bit, Debian or Ubuntu for arm64) and downloads the binary and the checksum of its own architecture. It refuses other CPUs and a 32-bit system on a 64-bit kernel (Raspberry Pi OS 32-bit) with a clear message. The "CPU" line of an arm64 agent shows the board ("Raspberry Pi 4 Model B Rev 1.5") instead of staying empty.

## 0.1.50

- Roles: besides the administrator there are now an Operator and an Auditor. When the administrator creates a user (or changes one in "Settings → Users → Role and access") they pick the role and, with two buttons, the servers and the modules. In the "Servers" window the servers are grouped; the switch of a group gives access to all its servers (they turn on and grey out) and to the servers that join the group later. The "Modules" window has a switch per module; Terminal, Files, Network, Firewall, Security and Docker are marked "root access", because they let a user do almost anything on the host.
- An operator works only on the servers and with the modules that were given, on every server of theirs; a closed module is closed as a whole. An operator cannot change the settings of the panel (users, updates, audit log, snippets, groups), add or delete agents, reboot servers or edit the dashboard. An auditor only sees the dashboard, the overview and the metrics of the chosen servers and changes nothing. Both get a "Profile" button instead of "Settings" (password, 2FA, passkey).
- The server checks every request: each route has an access rule (a test makes sure none is missing), a server the user may not see answers as if it did not exist, and the live events are filtered the same way. A change of rights works at once. The administrator cannot change their own role or demote the last administrator; creating a user and changing the access are written to the audit log. Existing users stay administrators. Server only, agents need no update.

## 0.1.49

- Agent: `/etc/linager/agent.yaml` is completed when the agent starts (so after every update): the modules a newer agent knows and the file does not list are appended to the `modules:` block as `true`, the rest of the file (comments, your `false` values) stays as it is. A module missing from the file was enabled before too, so nothing changes in behaviour; the file now lists everything. Needs agent 0.1.49.

## 0.1.48

- Firewall: a "Journal" button next to "Address lists" opens the journal of rule matches. A rule is marked for the journal with a switch in the table of rules (or "Switch on for all drop rules" in the window): the rule gets `limit rate 5/second log prefix "lg:..."` and the kernel writes the matched packets to its journal, which the agent reads (7 days). The window shows the matches over time and a table (time, chain, action, protocol, source, port, rule, packets) with filters by chain, action and protocol in any combination, by port (`22`, `80, 443`, `1000-2000`) and by source (an address, a network or `@list`), identical events can be grouped, a row expands to the details, and the whole list can be exported to CSV. From a row: add the source to an address list, block the address (a rule first in input, in the draft) or open the rule. Needs agent 0.1.48 and `journalctl`.

## 0.1.47

- Firewall: the rule `ct state established,related accept` is now written by the agent first in every chain (input, forward, output) and cannot be removed or disabled, so the replies of the connections that already exist (the agent link, an open SSH session, the replies to what the host opened itself) are never cut by a drop policy or a drop rule. The rule is not shown in the list (a note under the table says so) and is skipped when it comes from an older draft or from the nft syntax form. The warning before applying no longer asks for it, but still catches a rule that drops all TCP before the SSH port.
- Firewall: the rules are shown as a table with the columns Action (Allow, Drop, Reject), Protocol, Port, Source (an address, a network, `@list` or an interface) and Comment (with the conditions that have no column, such as the connection state or a rate limit); the new "All" tab shows the rules of all chains with a Chain column and the "As nft" button switches to the raw rule text. The automatic rule needs agent 0.1.47; with an older agent the list is already shown as a table.

## 0.1.46

- Firewall: the Source field of a rule (and of the "Restrict" form for a port) offers the address lists in a drop-down when it gets the focus: it narrows as you type, a click or the arrow keys and Enter put `@name` into the field. Server only, agents need no update.

## 0.1.45

- Disk tab (new agent module `disk`, right after Files): every partition as a pie chart with the free and the used space, the growth per day and a forecast "fills up in ~N days" (the agent records the used space every half hour); a measurement on request shows what takes the space (system, Docker, logs, databases, cache, home directories) and the biggest directories with drill-down; cleanup: journald, apt cache, unused Docker images, Docker build cache, old kernels, each with a confirmation and an audit entry. The pie charts share one look: a sector lifts on hover, a tooltip shows the size and the legend row is highlighted.
- Security: fail2ban can be installed from the panel (three strictness modes, the address of the administrator is never blocked) and configured (threshold, ban time, repeat offenders, "Do not block" list); a block list with the history of bans, unban of one, selected or all addresses, manual blocking for a chosen time and a "Ban" button in the table of failed attempts. A key can be removed from `authorized_keys` (a copy of the file is saved first, a warning for the last key). Needs agent 0.1.45.
- Firewall: the chains are tabs; a "Ports and connections" block with the listening ports, processes, connections and the state of each port in the firewall (with "Close the port" and "Restrict" that add a rule to the draft); "Address lists": named lists of addresses (nftables sets) that rules use as `@name`. Needs agent 0.1.45.
- Docker: "Check images" compares the digest of the tag in the registry with the image on the host (no download) and marks containers with a newer image; "Update marked"; compose containers are grouped by project (collapsed by default) with "Update project", "Restart", "Start project" and "Project logs". Needs agent 0.1.45.
- Heights of buttons, inputs and selects in a row are the same everywhere (the header "Settings" button with a counter, the dashboard search, the add-passkey row, the add-rule row of the firewall).

## 0.1.44

- Security tab: the "Logged in now" and fail2ban blocks moved right under the "State" block. Server only, agents need no update.

## 0.1.43

- Security: remote SSH sessions can be ended from the "Logged in now" block: the "End" button of a session and "End all sessions" for a user with several. A confirmation warns that the processes of the session stop too (tmux, screen, long operations) and that this is not a block. The agent ends only sessions from its own list of remote sessions (`loginctl terminate-session`), local console sessions are never touched, and every action goes to the audit log. Needs agent 0.1.43 and systemd-logind.

## 0.1.42

- Security tab (new agent module `security`, read-only): the SSH state (port, root login, password and key login, empty passwords, user restrictions), failed sign-in attempts of the last 7 days (total, by day, top addresses and logins, probes of users that do not exist), SSH logins (a login from an address that guessed passwords earlier is flagged), fail2ban jails and banned addresses, automatic security updates, the keys of every `authorized_keys` (fingerprints only, weak RSA/DSA marked) and the remote sessions now. Data comes from the systemd journal (`sshd` and `sshd-session`, so Debian 13 works), with `/var/log/auth.log` as a fallback. Needs agent 0.1.42; the tab is hidden for older agents.

## 0.1.41

- Settings: the window is wider (up to 1360 px). Server only, agents need no update.

## 0.1.40

- Settings: a "Settings" button in the top bar opens a large window with a side panel: Profile, Users, Updates, Audit log, Snippets. The old pages #updates and #audit moved into it (the old links still work); the 2FA button is now part of the profile.
- Sign-in: a "Passkey" button next to "Sign in" signs in without a login and a password (WebAuthn, needs HTTPS or localhost). Passkeys are added in the profile. "Sign in" goes to the 2FA step as before; the code field also takes a recovery code.
- Recovery codes: enabling 2FA shows 10 one-time codes (copy or download, shown once); the profile shows how many are left and can generate new ones (password required).
- Users: add users, change your own password (the other sessions end), reset the password or the 2FA of another user, delete users (not yourself). All actions go to the audit log. New `admin.login_rate` in server.yaml (sign-in attempts per minute per address, default 10).
- Snippets: commands shared by all users, managed in Settings. In the terminal (tab and floating window) a "Snippets" drop-down: a click pastes and runs the command, the small button at the right only pastes it.
- Docker: "Update image" in the container menu pulls the image again and recreates the container with the same settings, with a rollback to the old container if the new one does not start; a docker compose container is updated with `docker compose pull` and `up -d --no-deps`. Needs agent 0.1.40.

## 0.1.39

- Sign-in page: the card is centered under the top bar. Two-step sign-in: login and password first, then the 2FA code on a second step (only for users with 2FA; no more "I have 2FA" checkbox). The right password without a code creates no session and is not counted as a failed attempt. The code signs you in by itself when the sixth digit is typed or filled in. The fields are marked for password managers (`username`, `current-password`, `one-time-code`). Needs the server only; agents need no update.

## 0.1.38

- Metrics: a "Synchronize" checkbox next to the period chips shows the hover highlight (crosshair, dots and tooltip) on all four charts at once; the choice is remembered in the browser, off by default.
- Terminal: the keyboard icon in the key panel button is centered.

## 0.1.37

- Updates: after a successful install the progress bar is filled completely (apt's last reported percentage stays below 100, so the last segment stayed empty). Server only, agents need no update.

## 0.1.36

- Dashboard: the number of updates on a server card (and the security count) is now counted the same way as on the Updates tab. Before, the dashboard missed packages that need a new package to be installed, such as kernel updates, so a server could show 2 on the card and 4 on the tab. Needs agent 0.1.36; the card refreshes within an hour or after an apt run from the panel.

## 0.1.35

- Updates: installing packages now shows the state of every package (queued, updating, done, error; "not updated" for packages apt never reached after a failure) and an overall progress bar (download, then install). "Check" opens a progress dialog that closes by itself three seconds after a successful check. The apt console output is hidden by default behind a "Show console output" button. The statuses come from `APT::Status-Fd` on the agent, so they survive closing the tab: the browser attaches to the running operation and gets all events and the log. Needs agent 0.1.35.

## 0.1.34

- Terminal: the shell now gets HOME, USER, LOGNAME and SHELL (the agent service had no HOME, so `cd` said "HOME not set" and bash did not save its history). Commands are appended to the history right after they run, and a closed session gets three seconds to exit by itself before it is killed. Needs agent 0.1.34; open terminal sessions pick it up after the agent restarts.

## 0.1.33

- File editor: a "Wrap lines" switch in the window header wraps long lines instead of scrolling sideways. The choice is remembered; it is on by default on touch screens.

## 0.1.32

- Phones: the terminal buttons (keys, copy, paste, in a window, close session) are pixel icons instead of text; the floating terminal window shows copy and paste as icons.

## 0.1.31

- Terminal key panel redone: no scrolling, a thin strip of five modes (Main, Ctrl+, Nav, F1-12, Symbols) and the arrows on the right like on a real keyboard (up above down), with Esc and Tab beside them. Ctrl and Alt still latch until the next key.

## 0.1.30

- File manager: "Properties" in the context menu (also for the current folder): path, type, size (folder content size on demand), creation, modification, change and access times, links and inode, link target; permissions (rwx checkboxes, setuid, setgid, sticky and the octal number) and owner and group can be changed, with a confirmation for recursion, special bits and owner changes. Needs agent 0.1.30.
- Terminal: a key panel for phones behind the keyboard button (Ctrl and Alt latch, Esc, Tab, arrows, Home, End, PgUp, PgDn, Ins, Del, F1-F12, symbols and common Ctrl shortcuts).

## 0.1.29

- Metrics: the "Events for the period" list scrolls inside its block (up to 320 px) instead of stretching it.

## 0.1.28

- Docker tab: the container and image actions moved into a drop-down "Actions" menu in each row.

## 0.1.27

- Phones: the agents, cache and history tables on the Updates page are shown as compact blocks, so there is no horizontal scrolling.

## 0.1.26

- Phones: the four metric cards on the server overview are smaller and sit two by two.
- Phones: the lists on the Services, Processes, Updates and Docker tabs are shown as compact blocks instead of wide tables, so there is no horizontal scrolling in them.

## 0.1.25

- Dashboard map: bigger tiles with the address, three metrics with mini bars (CPU, RAM, disk), network with coloured arrows, uptime and an event badge (also "no issues"); six tiles per row on wide screens; long press opens the menu on touch screens.
- Dashboard map menu: "Delete server" removes the server from the admin panel (with the usual confirmation); choosing the group is available only in edit mode.
- Dashboard cards: the buttons are pixel icons (terminal, open) plus a trash button that deletes the server from the admin panel (with confirmation).
- Updates: "Delete old" removes cached releases except the newest one and the version the server runs (refused while an update or rollout is running).

## 0.1.24

- Dashboard: only the server list scrolls, the summary and the filters stay in place (screens wider than 720 px).
- Dashboard: the "Rows" view is replaced by the "Map": small tiles with a status-coloured edge, name and CPU/RAM. Left click opens the server; right click (long press on touch screens) opens a menu: Terminal, Open, Group, Remove from the dashboard.

## 0.1.23

- File manager: the number of selected items is shown to the right of the path instead of a separate line above the list.

## 0.1.22

- File manager: right-click context menu (open, download, cut, copy, paste, rename, delete; on the empty area: paste, new folder, new file, refresh). The row buttons are gone; touch screens get a "⋯" button in the row.
- Multiple selection with Ctrl/⌘+click and Shift+click (also Shift+arrows, Ctrl/⌘+A), and the keys Ctrl/⌘+C, X, V, Delete, F2. Several files and folders download as one zip.
- Paste asks "Overwrite" or "Keep both" when a name already exists, with a "For all" checkbox when there are several conflicts.
- Agents must be updated to 0.1.22 for rename, copy, move and zip.

## 0.1.21

- Files: uploading a file no longer fails with "target is a directory" (the panel sent the folder instead of the full target path). Only the panel changed, agents need no update.

## 0.1.20

- Network tab on netplan systems (Ubuntu): the configuration can be edited by hand. Pick a file from `/etc/netplan` (or create a new one); it is checked with `netplan generate` and applied with `netplan apply` under the same 30-second automatic rollback. cloud-init generated files get a warning, and "Effective configuration" shows the merged result (`netplan get`).
- Services: the actions moved into a menu. New "Ignore" item: an ignored failed service no longer counts towards the server status and the dashboard counters.
- Terminal tab: the "In a window" button moves the terminal into a floating window.
- File editor: opens in floating windows like the terminals (move, resize, minimize, several at once) and uses CodeMirror 6 with syntax highlighting (PHP, HTML, CSS, JavaScript, JSON, YAML, XML, SQL, Markdown, Python, shell, nginx, Dockerfile, TOML, ini and more), line numbers and search.
- Agents must be updated to 0.1.20 for netplan editing and for ignoring services. Database migration 00006 adds the ignore list.

## 0.1.19

- Network tab: the configuration block can be edited by hand (ifupdown systems): the whole `/etc/network/interfaces` is edited, checked with `ifup --no-act`, applied with the same 30-second rollback as form changes, and written to the audit log. Netplan systems stay read-only. Agents must be updated to this version to use it.

## 0.1.18

- Server groups: create groups ("Groups…" next to the dashboard filters), put a server into a group in edit mode, and pick a group in the selector to see only its servers (the summary follows the selected group). Reordering works inside the selected group. Group changes are written to the audit log. Database migration 00005 adds the groups table.

## 0.1.17

- Server overview: the interfaces table takes the full width with aligned columns; the system block moved below it and shows its rows in several columns.

## 0.1.16

- The pairing ("Adding a server") dialog has a Back button that returns to the "Add server" dialog.

## 0.1.15

- Docker tab: the container buttons stand in one line (start and stop are one button that follows the state), so rows are much lower; on screens up to 1000 px the buttons wrap into two lines and ports and RAM are hidden.

## 0.1.14

- "Add server" dialog: client connection details (address, port, certificate fingerprint) with a button that copies `address:port`. The address is the one the panel was opened with, so it is the domain when the panel is behind a reverse proxy.
- Docs: Nginx Proxy Manager settings; the live-updates (SSE) note rewritten in plain words.

## 0.1.13

- Server page: no more gap between the active tab and the panel below it.

## 0.1.12

- Phones: the top bar is compact (logo, live indicator and a menu button) and stays pinned while the page scrolls; the buttons open as a panel under it.
- Checkboxes are restyled to match the rest of the interface (square with a hard edge and offset shade, pixel tick).
- The logo in the top bar is now the same `>_` pixel icon as the home screen icon, and the icon no longer has the extra bottom square.

## 0.1.11

- Phones: the admin panel is shown at 90% scale.
- Home screen icon (pixel console `>_`) and a web app manifest: a page added to the phone's home screen gets the icon and opens without the browser address bar.

## 0.1.10

- Phones: the admin panel no longer zooms (pinch, double tap and focusing an input field).

## 0.1.9

- The top bar stays pinned to the top of the window while the page scrolls (on screens wider than 720 px).

## 0.1.8

- Dashboard rows view: the "Terminal" and "Open" buttons stand one above the other to the right of the metrics.

## 0.1.7

- Files tab: the tree and the list fill the window height and scroll inside (the table header stays visible) instead of
  making the page grow.

## 0.1.6

- The "Linager updates" page no longer freezes after "Check" finds a release without notes: the server always sends a
  list (never null) and the page tolerates missing fields.
- Release notes on GitHub are taken from this file, so the updates page shows the real list of changes; wrapped lines
  of one item are joined.

## 0.1.5

- Metrics charts are redrawn: the time axis covers the whole selected period, averages are lines with a light fill and
  peaks a dashed line, gaps break the line, round y-axis steps, events as markers under the axis, legend and a hover
  tooltip with values and events. Network receive and send use two colour-blind-safe colours.
- Services table: rows keep one height and the action buttons stay on one line.
- Server page: the Processes tab follows Services; the page is centred.

## 0.1.4

- The "Linager updates" page no longer hangs on "Loading…" while a release check runs: the check talks to GitHub
  without holding the updates lock, and repeated clicks on "Check" share one request.

## 0.1.3

- Files tab works like a file explorer: a folder tree on the left (lazy loading, resizable), the folder contents on the right;
  click selects, double click or Enter opens a folder or the file editor; binary and large files offer a download.
- The server name follows the hostname: the agent reports it on every connection (also after a reboot) and right after it
  changes; a rename is recorded as a server event. Names that were not derived from the hostname stay as they are.
- All drop-down lists use a project-styled control instead of the native one.

## 0.1.2

- Dashboard: the "Terminal" button opens a floating terminal window over the dashboard. Windows can be moved, resized,
  minimized to a bar at the bottom, maximized and closed; several can be open at once (up to 3 per server).
- When the per-server terminal limit is reached, the interface shows a notice (the server now reports it as WebSocket
  close code 4029).

## 0.1.1

Fixes after the 0.1 review.

- New server setting `agents.cert_lifetime` (default one year).

- Agent certificates renew themselves over the channel before they expire (previously every agent would have dropped off after one year).
- Network and firewall changes get a second, out-of-process rollback timer for the case when the agent itself crashes or hangs.
- apt operations keep running when the browser tab closes or the connection drops; reopening the tab shows the log from the start.
- The SSH lock-out warning uses the ports sshd really listens on, not only port 22.
- The agent reconnects quickly again after a long healthy session (the pause used to stay at its maximum).
- `curl … | sudo sh` now starts the interactive wizard.
- Server update: the database is restored automatically when an update fails after its migrations; the root updater no longer trusts
  files the server user can change; downgrades are refused; new `linager restore` command.
- Agent rollouts survive a server restart; a failed first agent no longer stalls a "first, then the rest" rollout.
- Interface: dotted shape of large headings as in the mockup, working "Terminal" button on dashboard cards, agent update tags and banner,
  tabs of disabled modules are hidden.

## 0.1.0

First release.

- Server and agent in one Go binary; PostgreSQL; embedded Svelte web interface (ru/en, light/dark).
- Agent pairing with fingerprint pinning, check code and enrollment key; mTLS and signed messages afterwards.
- Dashboard (cards and rows, drag and drop order), live metrics (5 s) and history up to 360 days with roll-ups, events and CSV export.
- Web terminal, systemd services, apt updates, processes, journal, files, Docker.
- Network (ifupdown/ifupdown2) and nftables firewall with drafts and a 30-second automatic rollback enforced by the agent. Netplan: view only.
- Installer (interactive TUI and non-interactive): PostgreSQL, Caddy (Let's Encrypt) or own reverse proxy, systemd units.
- Signed self-update of server and agents with backup, health check and automatic rollback; rollout modes and offline queue.
- Backups (database, configuration, keys), audit log, optional mandatory 2FA, security hardening.

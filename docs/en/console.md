# The Console view

The dashboard has three views, picked in the top bar: **Cards** (the compact ones), **Rows** and **Console**. The Console is made for work, not for watching: no tiles, only a list of devices and the session of the tab you are in. Terminals, RDP and the Assistant of many devices sit side by side in tabs, in one window. The Console is not shown on a phone.

![The Dispatcher](../screenshots/en/dispatcher.png)

![The Console view](../screenshots/en/console.png)

## The side list

- **The rail of the modes** (vertical, to the left of the list, icons only; the name and the number of the records are in the tip on hover): **Favorites** (a gold star), **Terminal** (green), **RDP** (blue), **Assistant** (orange) and **Web** (a red globe: the web resources opened through a device, see [web resources](web.md); they stand in the folders of their devices and a click opens a tab with the route of the connection). The mode decides what the list shows and what a click on a record opens. The list shows only the devices that have the mode: RDP and the Assistant for Windows, the Assistant for Linux hosts with a graphical console (see [the Assistant](windows.md) and [modules](modules.md)).
- **Devices** by folder (a tree: every folder folds and shows the number of devices under it, empty folders are left out), each with a status dot, the name, and beside it the badge **L** (Linux) or **W** (Windows; the full name is in its tooltip) and the letter badges of the tags (as on the iPhone); an offline device is grey. A folder has the icon of a folder before its name. A web resource in the list shows its icon and name only: the device it goes through is in the tooltip with the address. **The width of the sidebar is yours:** drag its right edge with the mouse (the area to the right changes with it at once), the arrows move it by 16 pixels, a double click puts it back. The Devices and the Web sections of the application have the same sidebar and share the width, which is remembered.
- **Filters** at the bottom of the list (a panel that slides up; a number shows how many are on): **OS** (all, Linux, Windows) and **Status** (all, online, offline). They apply to the list and to the numbers on the mode buttons and are remembered in the application.
- **Windows · N** at the bottom: the list of the floating windows (terminals, Files, Dispatcher). A click folds or unfolds a window, the cross closes it.
- **Quick Support.** In the mode "Assistant" the computers that run [Quick Support](quicksupport.md) now stand as the very first group.

## Favorites

A record is a device in a mode: one device can be a favorite as a terminal and as RDP, that is two rows. The **Favorites** mode shows the marked records of all the modes in the same tree of folders, with the icon of its mode at the right of each. In the other modes the marked records carry no mark (as on the iPhone). Favorites are kept on the server for the user (not in the application), so they are the same in all of the user's applications. The rights are those of the Console: a record of a device the user can no longer see is hidden.

## Tabs and sessions

- A click on a device opens its session in the chosen mode, or brings the open one to the front (a click on the device does not multiply tabs: another terminal is opened from the menu of the tab). The tabs are on top; when they do not fit, the buttons "<" and ">" scroll them.
- **Another terminal of the same device.** A right click on a terminal tab gives **"Duplicate"**: a new tab beside it, "name (2)".
- **Several terminals in one tab.** Drop a terminal tab onto the middle of another one (nearer an edge the tab just moves). A tab takes up to 4 terminals, of different devices too: two stand side by side, three are two above a wide one, four are a 2×2 grid. The sessions do not restart when tabs are joined. Every tile has a head with the name of the device and a cross; drag a head onto another tile to swap them; the borders can be dragged, a double click divides evenly. The bar of buttons is common and acts on the active tile: the user of the shell, files, the dispatcher, "in a separate window". **"Split apart"** in the menu of the tab gives every terminal a tab of its own again. The cross of the tab closes all. Every terminal counts in the limit of its device (see [connection](connection.md)).
- **Broadcast.** The button with spreading waves is on a tab with 2 to 4 terminals. While it is on (the button and the tiles are framed in orange), what you type or paste into one terminal, and the snippets, go to all terminals of the tab, Ctrl+C and passwords included. Clicks, the mouse wheel and the answers of the terminal itself are not repeated. Broadcast goes off by itself when the tiles of the tab change, and after a restart of the application.
- A right click on a record gives **"Favorite"** (highlighted when the record is already a favorite; a click adds or removes it), **"Files"** (a floating window), **"Manager"** and **"Open device page"**.
- Every session bar has the **Files** and **Dispatcher** buttons: the first opens the file manager in a floating window, the second the processes and the services (on Windows and on Linux).
- The sessions belong to the Console and live as long as the page is open: when you switch to another view they keep running in the background; a hidden Assistant is paused to save the traffic.
- The tabs, the mode, the folded folders and the Files windows are remembered in the application, so a reload brings the work back.

## Rights

What a person sees in the Console follows the same rights as the device pages: an operator gets the modules the administrator gave (`terminal`, `desktop` for RDP, `assistant`, `files`, `processes`, `services`), an auditor sees nothing to type into. Every opening of an RDP or Assistant session is written to the audit log.

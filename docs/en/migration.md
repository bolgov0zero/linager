# Moving devices to another server

Devices can be moved under another Linager server without signing in to them: for example before the old server is retired.

Below "server A" is the old one and "server B" the new one.

## What is needed

- Both servers are added to the computer application and you are an administrator on both.
- Both servers and the agents are 1.24.0 or newer. Older agents are skipped; an agent can be updated from the migration window.
- Server A keeps running until every device has moved, the offline ones too. They are waited for 30 days.
- A device can reach the agent port of server B at the chosen address.

The phone applications do not start a migration.

## How

1. On "Devices" choose the devices (Cmd or Ctrl with a click, Shift for a range, the header of a folder) or right-click one.
2. **Migration** in the menu or in the bar of the selection.
3. Choose the server, the address the agents will use (external or local, from the settings of server B), the folder (as on the old server, none, or any folder of B) and whether the load history and events move. The size and the free space of server B are shown.
4. **Start the migration.** The application may be closed afterwards.

A device does not start while a network or firewall change waits for confirmation, its agent is updating, or server B already has it.

## What moves

| Yes | No |
|---|---|
| name, note | users' access to the device and to its resources |
| folder (the whole path) or the chosen one | favourites, the order and hiding on the dashboard |
| tags (name and colour) | the audit log |
| the intermediary, its allowed addresses and web resources | network and firewall drafts |
| ignored services, the terminal autorun, the picture settings of the Assistant | |
| load history and events (a checkbox) | |

**Access on server B may be given at once.** If B already has a folder or a tag of the same name that somebody has access to, those users see the moved devices. The window warns about it.

## Progress and canceling

While devices move, a line above the tiles of the dashboard shows the total and the cards are marked. A click on the line opens the list.

- **Cancel** all, one device, or from the menu of a card, until the device starts to switch. A canceled device stays on server A.
- **An error** (the address does not answer, another certificate, the new server refused, the history did not go) leaves the device on server A; try again or remove it from the list.
- **Offline** devices get the command when they connect.
- To bring a device back, migrate it from B to A.

## How it works

The application is the go-between: it takes the "passports" of the devices from A (the public key of the agent and all that moves), gives them to B, and tells A the address and the certificate fingerprint of B. Server B accepts only agents with the expected keys, so no install link is needed and a broken machine cannot choose its own folder or access.

The agent checks the address and certificate of B, registers there with its own key, carries the history over if asked, connects once on trial and asks A for the last word. Only then it replaces its address and certificate in one step, and A removes the device.

The history is carried before the switch, so a few points may be missing on the graphs at that moment. Both servers write the migration to their audit logs.

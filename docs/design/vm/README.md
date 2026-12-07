# Mockups: server section «Virtual machines» (Proxmox, Hyper-V)

- `desktop.html`: the tab of the server page. `desktop.html#snaps/pve/light`: states `list`, `menu`, `info`, `snaps`, `new`, `roll`, `ask`, `task`, `offline`, `error`; platforms `pve`, `hv`.
- `ios.html`: seven iPhone screens (list, swipe, properties, snapshot tree, new snapshot, rollback, confirmation); `ios.html#hv/light`.

Both pages are alive and share their logic (`model.js`): the actions of a state, the questions, the snapshot tree. The data is made up; there is no code behind the pages yet. They are built by `python3 docs/design/vm/build.py`.

## Rules the mockups follow

- Actions: start, shut down (graceful), reboot, stop (hard), reset (hard, not for LXC); a paused machine offers resume and stop; Hyper-V also pause and save. Start, resume, pause and save do not ask; what stops or restarts asks first. Everything goes to the audit log.
- A busy machine offers nothing; during a shutdown it can be stopped at once (to be checked on a real Proxmox: the task may hold the lock of the machine).
- The list has only what one `/cluster/resources` call gives: no addresses, no snapshots. Both are asked when a machine is opened.
- Snapshots (Hyper-V: checkpoints): tree, create, roll back, delete. Proxmox gives no size of a snapshot. Memory can be kept only for a running QEMU machine. A name: a letter, then letters, digits, `-`, `_`, 2 to 40. A rollback stops the machine; without memory in the snapshot it stays off unless «Запустить после отката» is on. A storage that cannot snapshot disables the button.
- Data is polled while the section is open (Proxmox every 5 s, Hyper-V every 10 s, not measured yet).
- Desktop: the page does not scroll, the machines of a node scroll inside their table. The window of a machine: a head, the tabs «Обзор» and «Снимки», and the power actions at the bottom (the dangerous ones at the right); a new snapshot and a rollback open inside it.
- iPhone: the pieces and sizes of the SwiftUI application (as the Docker section), but the sheet of a machine has load tiles, facts and the actions as buttons at the bottom (the owner preferred it to rows of actions); the filter and the tabs of a sheet stay while the lists scroll. The snapshot tree is joined by lines, a card for every snapshot, as on the computer.
- Open: every snapshot made after another one steps to the right, so a long chain (ten in a row) gets narrow, on the iPhone first; a way out is to step only where the tree branches.

## For the implementation

The iOS icon set has no `camera`, `zap`, `boxes`, `minimize-2` yet: add them in `docs/design/icons/icons.json` and run `gen.py`.

# Virtual machines: Proxmox VE and Hyper-V

The section "Virtual machines" appears on a server that runs a hypervisor: a Proxmox VE node (it has `pvesh` and `/etc/pve`) or Windows with the Hyper-V role and its PowerShell module (Windows Server 2016 and newer, Windows 10/11 Pro). It needs the ordinary Linager agent on the host itself. No API tokens or certificates: the agent already runs as root (SYSTEM). The agent module is `virt` and can be switched off in `agent.yaml` (`virt: false`).

For a Proxmox cluster one agent on one node is enough: it sees every node and every machine. With agents on several nodes, each shows the same cluster.

## What is shown

- **The list** by node. Three tiles of the node on top: how many machines run, the processor (and how many vCPUs the machines are given), the memory with who holds how much. Below, cards of the machines: name, number (Proxmox), kind (VM or LXC), state, processor, memory, vCPUs, uptime and the buttons of the actions. Hyper-V does not tell how much memory a machine uses, only how much it is given: the card shows the size and its share of the host, without a warning colour. The machines of a node that does not answer are left out.
- **The window of a machine**: the actions on top (the everyday ones in the open, the rest under "More"), the tabs "Overview" and "Checkpoints" ("Snapshots").
- **The properties of a machine** (asked when it is opened): disks and storage, addresses, system, network, start at boot, tags, description. The addresses of a Proxmox virtual machine come from the QEMU guest agent: without it they are not known. Those of LXC and Hyper-V come from the hypervisor.
- **Updates** by polling while the section is open: Proxmox every 5 seconds, Hyper-V every 10, more often while something is being done. With the section closed the host is not asked.

## Actions

| Action | What it does | Asked first |
|---|---|---|
| Start, Resume | turns the machine on | no |
| Shut down | tells the system inside to turn off | yes |
| Restart | a graceful restart (Hyper-V: shutdown and start) | yes |
| Stop | turns off without shutting the system down | yes, dangerous |
| Reset | restarts without shutting the system down (not for LXC) | yes, dangerous |
| Pause, Save state | Hyper-V only | no |

Long operations run apart from the request: the machine is marked busy and the result (including the error of the hypervisor) shows in the list. A busy machine takes no other action, except a forced stop during a shutdown.

## Snapshots and checkpoints

A tree with a mark "Now": create, roll back, delete.

- A Proxmox snapshot name: a Latin letter, then letters, digits, `-` and `_`, 2 to 40 characters; `current` is taken.
- Memory can be kept only for a running Proxmox virtual machine. The kind of a Hyper-V checkpoint (standard or production) is set in the settings of the machine.
- A rollback stops the machine. Without memory in the snapshot it stays off unless "Start after the rollback" is chosen. A snapshot of the present state can be taken first.
- The storage must support snapshots (ZFS, LVM-thin, qcow2, Ceph), otherwise the button is disabled.
- Snapshots are no backup.

## Rights and audit

An administrator always has the section, an operator only with the module "Virtual machines" (marked as "root access"), an auditor never. Every action and attempt goes to the audit log (`virt.machine.*`, `virt.snapshot.*`).

## Limits

- A paused Proxmox virtual machine is shown as paused in its properties, while the list may say "running": the list of the cluster does not report pauses.
- A forced stop during a shutdown uses `--overrule-shutdown`; on older Proxmox versions the shutdown task may keep the lock of the machine and the stop returns an error.
- Not supported: creating and deleting machines, console, migration, backups.

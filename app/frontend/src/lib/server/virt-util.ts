// What the tab "Virtual machines" decides without the page: the actions of a state, the checks of a snapshot name.
import type { VirtMachine, VirtPlatform, VirtSnapshot, VirtState } from '../api';

export type VirtAction = 'start' | 'shutdown' | 'reboot' | 'stop' | 'reset' | 'resume' | 'pause' | 'save';

export const ACTION_ICON: Record<VirtAction, string> = { start: 'play', shutdown: 'power', reboot: 'refresh-cw', stop: 'square', reset: 'zap', resume: 'play', pause: 'minimize-2', save: 'download' };
/** These can lose data. */
export const isDanger = (a: VirtAction): boolean => a === 'stop' || a === 'reset';
/** What stops or restarts a machine is asked about first (the server refuses it without the confirmation). */
export const needsAsk = (a: VirtAction): boolean => a === 'shutdown' || a === 'reboot' || a === 'stop' || a === 'reset';

/** The actions a machine offers in its state. A container has no reset; pause and save are for Hyper-V. */
export function actionsFor(platform: VirtPlatform, state: VirtState, kind: 'vm' | 'lxc'): VirtAction[] {
  if (state === 'stopped' || state === 'saved') return ['start'];
  if (state === 'paused') return ['resume', 'stop'];
  if (state !== 'running') return [];
  const out: VirtAction[] = ['shutdown', 'reboot'];
  if (platform === 'hyperv') out.push('pause', 'save');
  out.push('stop');
  if (kind === 'vm') out.push('reset');
  return out;
}

export const isBusy = (m: VirtMachine): boolean => !!m.task && !m.task.error;
export const stateTone = (state: VirtState): '' | 'warn' | 'off' => (state === 'running' ? '' : state === 'paused' || state === 'saved' ? 'warn' : 'off');
export const stateKey = (m: { state: VirtState; kind: 'vm' | 'lxc' }): string => (m.state === 'stopped' && m.kind === 'lxc' ? 'virt.state.stoppedLxc' : `virt.state.${m.state}`);
export const memPct = (m: { mem: number; max_mem: number }): number => (m.max_mem > 0 ? Math.min(100, Math.round((m.mem / m.max_mem) * 100)) : 0);

export function matches(m: VirtMachine, platform: VirtPlatform, kind: 'all' | 'vm' | 'lxc', query: string): boolean {
  const q = query.trim().toLowerCase();
  return (kind === 'all' || m.kind === kind) && (!q || m.name.toLowerCase().includes(q) || (platform === 'proxmox' && m.id.includes(q)));
}

/**
 * Why a name of a new snapshot cannot be taken: a key of the dictionary, or ''. Proxmox wants a letter first and then
 * letters, digits, "-" and "_" (2 to 40) and keeps "current" for itself; Hyper-V takes any line of text.
 */
export function nameError(platform: VirtPlatform, snapshots: readonly VirtSnapshot[], name: string): string {
  if (!name.trim()) return 'virt.snap.err.empty';
  if (platform === 'proxmox') {
    if (!/^[A-Za-z][A-Za-z0-9_-]{1,39}$/.test(name)) return 'virt.snap.err.chars';
    if (name === 'current' || snapshots.some((s) => s.name === name)) return 'virt.snap.err.taken';
  } else if (name.length > 100) return 'virt.snap.err.long';
  return '';
}

/** The memory of a running machine can be kept only by a virtual machine of Proxmox. */
export const canKeepMemory = (platform: VirtPlatform, kind: 'vm' | 'lxc', state: VirtState): boolean => platform === 'proxmox' && kind === 'vm' && (state === 'running' || state === 'paused');

/** Who holds the memory of a host: the largest machines, the others together and the rest of what is in use. */
export interface MemShares { top: { name: string; bytes: number }[]; more: { n: number; bytes: number } | null; system: number }
export function memShares(machines: { name: string; node: string; mem: number; state: VirtState }[], node: { name: string; mem: number }, most = 5): MemShares {
  const holding = machines.filter((m) => m.node === node.name && (m.state === 'running' || m.state === 'paused') && m.mem > 0).sort((a, b) => b.mem - a.mem);
  const rest = holding.slice(most);
  return {
    top: holding.slice(0, most).map((m) => ({ name: m.name, bytes: m.mem })),
    more: rest.length ? { n: rest.length, bytes: rest.reduce((a, m) => a + m.mem, 0) } : null,
    system: Math.max(0, node.mem - holding.reduce((a, m) => a + m.mem, 0)),
  };
}

/** A share of a host in percent, with a tenth while it is small. */
export const share = (bytes: number, of: number): number => (of > 0 ? Math.min(100, Math.round((bytes / of) * 1000) / 10) : 0);

/** The actions that stand in the open; the rare and the dangerous ones are under "More". */
export const isOpenAction = (a: VirtAction): boolean => a === 'start' || a === 'resume' || a === 'shutdown' || a === 'reboot' || a === 'pause';

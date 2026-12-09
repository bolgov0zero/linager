// The warnings: which problems of a device put it among the "Problem" ones (Settings, Warnings). The server decides and sends every
// card the list `problems`; this file is the list of the kinds for the page of the setting and a mirror of the server's limits
// (server/warnings.go), used for the number the page shows before the choice is saved. If a limit changes there, it changes here.
import type { ServerCard } from '../api';

export type WarnTone = 'info' | 'warn' | 'crit' | 'mute';
export type WarnGroup = 'res' | 'sys' | 'more';

export interface WarnKind {
  id: string;
  group: WarnGroup;
  icon: string;
  tone: WarnTone;
}

/** Every kind, in the order the server lists them. */
export const WARN_KINDS: readonly WarnKind[] = [
  { id: 'cpu', group: 'res', icon: 'cpu', tone: 'info' },
  { id: 'mem', group: 'res', icon: 'microchip', tone: 'info' },
  { id: 'disk', group: 'res', icon: 'hard-drive', tone: 'info' },
  { id: 'svc', group: 'sys', icon: 'server-cog', tone: 'crit' },
  { id: 'reboot', group: 'sys', icon: 'power', tone: 'warn' },
  { id: 'upd', group: 'sys', icon: 'download', tone: 'warn' },
  { id: 'img', group: 'more', icon: 'container', tone: 'warn' },
  { id: 'agent', group: 'more', icon: 'circle-arrow-up', tone: 'warn' },
  { id: 'off', group: 'more', icon: 'wifi-off', tone: 'mute' },
];

export const WARN_GROUPS: readonly WarnGroup[] = ['res', 'sys', 'more'];

/** What counts on a new installation: what the dashboard has always counted. */
export const WARN_DEFAULT: readonly string[] = ['cpu', 'mem', 'disk', 'svc', 'reboot', 'upd'];

/**
 * Every kind of trouble a device has, whether it counts or not. `agent` is the state of its agent ("available" or "unsupported"
 * when a newer one is out). A device that is not connected has no trouble but that.
 */
export function troubleOf(c: ServerCard, agent: string | null): string[] {
  if (!c.online) return ['off'];
  const out: string[] = [];
  const s = c.sample;
  if (s) {
    if (s.cpu > 75) out.push('cpu');
    if (s.mem_pct > 85) out.push('mem');
    if (s.disk_pct > 80) out.push('disk');
    if (s.failed_services > 0) out.push('svc');
    if (s.reboot_required) out.push('reboot');
    if (s.updates >= 10) out.push('upd');
    if ((s.image_updates ?? 0) >= 5) out.push('img');
  }
  if (agent === 'available' || agent === 'unsupported') out.push('agent');
  return out;
}

/** The device would be a problem one with this choice. */
export const wouldCount = (c: ServerCard, agent: string | null, chosen: ReadonlySet<string>): boolean => troubleOf(c, agent).some((k) => chosen.has(k));

export const sameSet = (a: ReadonlySet<string>, b: ReadonlySet<string>): boolean => a.size === b.size && [...a].every((x) => b.has(x));

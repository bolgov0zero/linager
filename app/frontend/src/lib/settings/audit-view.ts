// How a record of the audit log looks: the badge of its kind and the words beside it.

/** The icon of a kind of action, by the first part of its key; a way to connect also has its colour, as in the Console. */
const KINDS: Record<string, { icon: string; tone?: 'term' | 'rdp' | 'asst' | 'web' }> = {
  stream: { icon: 'terminal', tone: 'term' }, terminal: { icon: 'terminal', tone: 'term' }, desktop: { icon: 'monitor', tone: 'rdp' }, assistant: { icon: 'life-buoy', tone: 'asst' }, web: { icon: 'waypoints', tone: 'web' },
  auth: { icon: 'log-in' }, user: { icon: 'users' }, hostuser: { icon: 'user' }, snippet: { icon: 'code' }, security: { icon: 'shield' },
  enroll: { icon: 'computer' }, server: { icon: 'computer' }, join: { icon: 'link' }, ssh: { icon: 'computer' }, win: { icon: 'app-window' },
  network: { icon: 'network' }, firewall: { icon: 'shield-check' }, files: { icon: 'folder' }, disk: { icon: 'hard-drive' },
  service: { icon: 'list-checks' }, process: { icon: 'cpu' }, docker: { icon: 'container' }, apt: { icon: 'package' }, update: { icon: 'refresh-cw' },
  virt: { icon: 'boxes' }, health: { icon: 'server-cog' }, warnings: { icon: 'triangle-alert' },
  metrics: { icon: 'chart-line' }, dashboard: { icon: 'layout-dashboard' }, group: { icon: 'folders' }, tag: { icon: 'tag' },
  access: { icon: 'lock' }, appaccess: { icon: 'lock' }, cert: { icon: 'key-round' }, connection: { icon: 'plug' }, device: { icon: 'smartphone' }, quicksupport: { icon: 'life-buoy' },
};

export function auditKind(action: string): { icon: string; tone?: string } {
  return KINDS[action.split('.')[0] ?? ''] ?? { icon: 'info' };
}

/**
 * The words of an action as a badge and a note under it. "Terminal: opened" gives the badge "Terminal" and the note "opened".
 * A text with no colon is the note under the name of its group; when they are the same, or there is no group, one of them is left.
 */
export function auditLines(text: string, group: string): { badge: string; note: string } {
  const at = text.indexOf(': ');
  if (at > 0) return { badge: text.slice(0, at), note: text.slice(at + 2) };
  if (!group) return { badge: text, note: '' };
  return { badge: group, note: text === group ? '' : text };
}

/** The key of the name of the group an action belongs to, from the groups of the filter; empty when it is in none. */
export function auditGroupKey(action: string, groups: ReadonlyArray<{ value: string; key: string }>): string {
  return groups.find((g) => g.value && g.value.split(',').some((p) => action.startsWith(p)))?.key ?? '';
}

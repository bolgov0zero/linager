// The filter of the side list of the Console: which servers are left, and how the choice is read back from the prefs.
// Pure functions, no state of the application: the Console feeds them the servers it has.

export type FilterOs = 'linux' | 'windows' | 'macos';
export type FilterStatus = 'online' | 'offline';

export interface ConFilter {
  /** The systems that stay (empty: any). */
  os: FilterOs[];
  /** The states that stay (empty: any). */
  status: FilterStatus[];
  /** The ids of the tags that stay (empty: any). */
  tags: number[];
  /** Several tags: a server needs any one of them, or all of them at once. */
  tagMode: 'any' | 'all';
  /** Only the servers that have a session open. */
  open: boolean;
}

export type FilterGroup = 'os' | 'status' | 'tags' | 'open';

/** What the filter asks of a server. */
export interface Subject {
  os: FilterOs;
  online: boolean;
  tags: number[];
  open: boolean;
}

export const emptyFilter = (): ConFilter => ({ os: [], status: [], tags: [], tagMode: 'any', open: false });

/** The system of a server by the flags of its description (a Mac is not a Windows, everything else is a Linux). */
export const osOf = (windows: boolean, mac: boolean): FilterOs => (windows ? 'windows' : mac ? 'macos' : 'linux');

const isOs = (v: unknown): v is FilterOs => v === 'linux' || v === 'windows' || v === 'macos';
const isStatus = (v: unknown): v is FilterStatus => v === 'online' || v === 'offline';

/**
 * The filter as it was kept. Before the panel with several choices the filter kept one system and one state as words
 * ("linux", "all"); those are read too.
 */
export function readFilter(v: unknown): ConFilter {
  const f = emptyFilter();
  if (!v || typeof v !== 'object') return f;
  const o = v as Record<string, unknown>;
  f.os = (Array.isArray(o.os) ? o.os : [o.os]).filter(isOs).filter((x, i, a) => a.indexOf(x) === i);
  f.status = (Array.isArray(o.status) ? o.status : [o.status]).filter(isStatus).filter((x, i, a) => a.indexOf(x) === i);
  f.tags = Array.isArray(o.tags) ? o.tags.filter((x): x is number => typeof x === 'number' && Number.isInteger(x)).filter((x, i, a) => a.indexOf(x) === i) : [];
  f.tagMode = o.tagMode === 'all' ? 'all' : 'any';
  f.open = o.open === true;
  return f;
}

/** How many choices are on (the number on the button of the filter). */
export const activeCount = (f: ConFilter): number => f.os.length + f.status.length + f.tags.length + (f.open ? 1 : 0);

/** The filter without the tags that no longer exist (a tag that was deleted must not hide the whole list). */
export const pruneTags = (f: ConFilter, known: ReadonlySet<number>): ConFilter => (f.tags.every((x) => known.has(x)) ? f : { ...f, tags: f.tags.filter((x) => known.has(x)) });

/**
 * A server passes the filter. Between the groups it is "and", inside a group "or" (Linux or Windows); the tags follow
 * `tagMode`. `skip` leaves one group out: that is how the number beside a choice is counted (what the list would be
 * with this choice on, the other choices as they are).
 */
export function passes(f: ConFilter, s: Subject, skip?: FilterGroup): boolean {
  if (skip !== 'os' && f.os.length > 0 && !f.os.includes(s.os)) return false;
  if (skip !== 'status' && f.status.length > 0 && !f.status.includes(s.online ? 'online' : 'offline')) return false;
  if (skip !== 'open' && f.open && !s.open) return false;
  if (skip !== 'tags' && f.tags.length > 0) {
    const has = (id: number): boolean => s.tags.includes(id);
    if (f.tagMode === 'all' ? !f.tags.every(has) : !f.tags.some(has)) return false;
  }
  return true;
}

/** How many servers have the value of a group among those the other groups let through. */
export function countOf(f: ConFilter, subjects: readonly Subject[], group: FilterGroup, value?: string | number): number {
  let n = 0;
  for (const s of subjects) {
    if (!passes(f, s, group)) continue;
    if (group === 'os' ? s.os === value : group === 'status' ? (s.online ? 'online' : 'offline') === value : group === 'tags' ? s.tags.includes(value as number) : s.open) n++;
  }
  return n;
}

/** A computer of Quick Support passes the filter: it is always online and has no tags. `windows` is false for a phone. */
export function passesQS(f: ConFilter, windows: boolean, open: boolean): boolean {
  if (f.status.length > 0 && !f.status.includes('online')) return false;
  if (f.tags.length > 0) return false;
  if (f.os.length > 0 && !(windows && f.os.includes('windows'))) return false;
  return !f.open || open;
}

/** Turns one choice of a group on or off. */
export function toggled<T>(list: readonly T[], v: T): T[] {
  return list.includes(v) ? list.filter((x) => x !== v) : [...list, v];
}

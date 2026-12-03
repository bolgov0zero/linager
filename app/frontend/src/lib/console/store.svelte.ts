// The state of the Console: the mode of the side list, the open sessions (tabs), the folded groups and the filters.
// It is kept by the application (prefs), so that after a restart the work comes back.
import { getPref, setPref } from '../prefs';

/** What a click on a server opens: a terminal, the remote desktop (RDP) or the Assistant. */
export type ConMode = 'term' | 'rdp' | 'asst';
/** What the rail shows: the favourites (the records of all the modes that were marked), one of the modes, or the web resources. */
export type RailMode = 'fav' | ConMode | 'web';
/** What a tab holds: a session of a server in a mode, or a web resource. */
export type TabMode = ConMode | 'web';

export interface ConTab {
  id: number;
  /** The server of the session; for a web resource, the server it is opened through. */
  serverId: string;
  name: string;
  mode: TabMode;
  /** The id of the web resource (a tab of the mode "web" only) and its icon. */
  resId?: number;
  icon?: string;
  /** An Assistant tab that only watches (no mouse, keys or clipboard reach the computer). */
  watch?: boolean;
  /** The tab of a computer of Quick Support: it lives as long as the computer is connected and is not kept between starts. */
  qs?: boolean;
  /** The page the tab opens first (a tab that a link of another page asked for); the first page of the resource when missing. */
  path?: string;
}

export interface ConFilter {
  os: 'all' | 'linux' | 'windows';
  status: 'all' | 'online' | 'offline';
}

interface Saved {
  mode: RailMode;
  tabs: ConTab[];
  active: number;
  collapsed: Record<string, boolean>;
  filter: ConFilter;
}

const KEY = 'linager.console';
const isMode = (v: unknown): v is ConMode => v === 'term' || v === 'rdp' || v === 'asst';
const isRail = (v: unknown): v is RailMode => v === 'fav' || v === 'web' || isMode(v);

function read(): Saved {
  const empty: Saved = { mode: 'term', tabs: [], active: 0, collapsed: {}, filter: { os: 'all', status: 'all' } };
  try {
    const raw = getPref(KEY);
    if (!raw) return empty;
    const v = JSON.parse(raw) as Partial<Saved>;
    const tabs = Array.isArray(v.tabs) ? v.tabs.filter((x): x is ConTab => !!x && typeof x.id === 'number' && typeof x.serverId === 'string' && typeof x.name === 'string' && (isMode(x.mode) || (x.mode === 'web' && typeof x.resId === 'number'))) : [];
    const f = (v.filter ?? {}) as Partial<ConFilter>;
    return {
      mode: isRail(v.mode) ? v.mode : 'term',
      tabs,
      active: tabs.some((x) => x.id === v.active) ? (v.active as number) : (tabs[0]?.id ?? 0),
      collapsed: v.collapsed && typeof v.collapsed === 'object' ? v.collapsed : {},
      filter: { os: f.os === 'linux' || f.os === 'windows' ? f.os : 'all', status: f.status === 'online' || f.status === 'offline' ? f.status : 'all' },
    };
  } catch {
    return empty;
  }
}

const saved = read();
export const con = $state<Saved & { seen: boolean }>({ ...saved, seen: false });
let seq = Math.max(0, ...saved.tabs.map((x) => x.id));
let timer: ReturnType<typeof setTimeout> | undefined;

function save(): void {
  clearTimeout(timer);
  timer = setTimeout(() => setPref(KEY, JSON.stringify({ mode: con.mode, tabs: con.tabs.filter((x) => !x.qs), active: con.active, collapsed: con.collapsed, filter: con.filter })), 300);
}

export function setMode(m: RailMode): void {
  con.mode = m;
  save();
}

/** Opens the session of a server in a mode, or brings the open one forward (one tab per server and mode). */
export function openTab(serverId: string, name: string, mode: ConMode, watch = false): void {
  const have = con.tabs.find((x) => x.serverId === serverId && x.mode === mode && !!x.watch === watch);
  if (have) con.active = have.id;
  else {
    const tab: ConTab = { id: ++seq, serverId, name, mode, ...(watch ? { watch: true } : {}) };
    con.tabs.push(tab);
    con.active = tab.id;
  }
  save();
}

/** Opens the Assistant of a computer of Quick Support (one tab per computer). */
export function openQSTab(computerId: string, name: string): void {
  const have = con.tabs.find((x) => x.serverId === computerId && x.qs);
  if (have) con.active = have.id;
  else {
    const tab: ConTab = { id: ++seq, serverId: computerId, name, mode: 'asst', qs: true };
    con.tabs.push(tab);
    con.active = tab.id;
  }
  save();
}

/** The tabs of the computers that are gone close; their names are returned. */
export function dropGoneQS(connected: ReadonlySet<string>): string[] {
  const gone = con.tabs.filter((x) => x.qs && !connected.has(x.serverId));
  for (const tab of gone) closeTab(tab.id);
  return gone.map((x) => x.name);
}

/** Opens a web resource in a tab, or brings the open one forward (one tab per resource). */
export function openWebTab(resId: number, name: string, serverId: string, icon: string): void {
  const have = con.tabs.find((x) => x.mode === 'web' && x.resId === resId);
  if (have) con.active = have.id;
  else {
    const tab: ConTab = { id: ++seq, serverId, name, mode: 'web', resId, icon };
    con.tabs.push(tab);
    con.active = tab.id;
  }
  save();
}

/** Opens a page of a web resource in a tab of its own, next to the others of that resource (a link that asked for a new tab). */
export function openWebTabAt(resId: number, name: string, serverId: string, icon: string, path: string): void {
  const tab: ConTab = { id: ++seq, serverId, name, mode: 'web', resId, icon, path };
  con.tabs.push(tab);
  con.active = tab.id;
  save();
}

/** The name and the icon of a resource changed (or it was removed: its tab closes). */
export function syncWeb(list: readonly { id: number; name: string; icon: string; server_id: string }[]): void {
  let changed = false;
  for (const tab of [...con.tabs]) {
    if (tab.mode !== 'web') continue;
    const r = list.find((x) => x.id === tab.resId);
    if (!r) {
      closeTab(tab.id);
      continue;
    }
    if (r.name !== tab.name || r.icon !== tab.icon || r.server_id !== tab.serverId) {
      tab.name = r.name;
      tab.icon = r.icon;
      tab.serverId = r.server_id;
      changed = true;
    }
  }
  if (changed) save();
}

export function closeTab(id: number): void {
  const i = con.tabs.findIndex((x) => x.id === id);
  if (i < 0) return;
  con.tabs.splice(i, 1);
  if (con.active === id) con.active = (con.tabs[i] ?? con.tabs[i - 1])?.id ?? 0;
  save();
}

/** A tab goes to another place of the strip: `from` and `to` are indexes (to as it is after the move). */
export function moveTab(from: number, to: number): void {
  const [tab] = con.tabs.splice(from, 1);
  if (!tab) return;
  con.tabs.splice(to, 0, tab);
  save();
}

export function activate(id: number): void {
  con.active = id;
  save();
}

export function toggleGroup(key: string): void {
  con.collapsed[key] = !con.collapsed[key];
  save();
}

export function setFilter(f: Partial<ConFilter>): void {
  Object.assign(con.filter, f);
  save();
}

/** A server passes the filter: the system and the state match. */
export function passes(f: ConFilter, windows: boolean, online: boolean): boolean {
  if (f.os === 'windows' && !windows) return false;
  if (f.os === 'linux' && windows) return false;
  if (f.status === 'online' && !online) return false;
  if (f.status === 'offline' && online) return false;
  return true;
}

/** The names of servers change: a tab keeps the name of its server. */
export function syncNames(names: Map<string, string>): void {
  let changed = false;
  for (const tab of con.tabs) {
    const n = tab.mode === 'web' ? undefined : names.get(tab.serverId);
    if (n && n !== tab.name) {
      tab.name = n;
      changed = true;
    }
  }
  if (changed) save();
}

/** A record is a server in a mode: the key of the favourites. */
export const favKey = (serverId: string, mode: ConMode): string => `${serverId}|${mode}`;

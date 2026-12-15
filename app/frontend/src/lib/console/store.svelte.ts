// The state of the Console: the mode of the side list, the open sessions (tabs), the folded groups and the filters.
// It is kept by the application (prefs), so that after a restart the work comes back.
import { cardId, mapNum, splitId } from '../fleet';
import { getPref, setPref } from '../prefs';
import { MAX_SHELLS, type Shell } from '../terminal-layout';
import { emptyFilter, readFilter, type ConFilter } from './filter';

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
  /** The resource is a TCP port: its tab shows the tunnel, not a page. */
  tcp?: boolean;
  /** An Assistant tab that only watches (no mouse, keys or clipboard reach the computer). */
  watch?: boolean;
  /** The tab of a computer of Quick Support: it lives as long as the computer is connected and is not kept between starts. */
  qs?: boolean;
  /** The shells of a terminal tab in the order of their tiles (one to four, of any servers). */
  shells?: Shell[];
  /** The part of the width of the first column and of the height of the first row of the tiles. */
  x?: number;
  y?: number;
  /** The page the tab opens first (a tab that a link of another page asked for); the first page of the resource when missing. */
  path?: string;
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

/** Every terminal tab has its shells, each with a number of its own; what was kept wrong is made anew. */
function readShells(tabs: ConTab[]): void {
  const taken = new Set<number>();
  let top = 0;
  for (const tab of tabs) {
    for (const k of ['x', 'y'] as const) if (tab[k] !== undefined && !(typeof tab[k] === 'number' && tab[k]! > 0 && tab[k]! < 1)) delete tab[k];
    if (tab.mode !== 'term') {
      delete tab.shells;
      continue;
    }
    const good = (Array.isArray(tab.shells) ? tab.shells : []).filter((s) => !!s && typeof s.sid === 'number' && typeof s.serverId === 'string' && typeof s.name === 'string' && !taken.has(s.sid) && !!taken.add(s.sid)).slice(0, MAX_SHELLS);
    tab.shells = good;
    for (const s of good) top = Math.max(top, s.sid);
  }
  for (const tab of tabs) if (tab.mode === 'term' && tab.shells!.length === 0) tab.shells = [{ sid: ++top, serverId: tab.serverId, name: tab.name }];
}

function read(): Saved {
  const empty: Saved = { mode: 'term', tabs: [], active: 0, collapsed: {}, filter: emptyFilter() };
  try {
    const raw = getPref(KEY);
    if (!raw) return empty;
    const v = JSON.parse(raw) as Partial<Saved>;
    const tabs = Array.isArray(v.tabs) ? v.tabs.filter((x): x is ConTab => !!x && typeof x.id === 'number' && typeof x.serverId === 'string' && typeof x.name === 'string' && (isMode(x.mode) || (x.mode === 'web' && typeof x.resId === 'number'))) : [];
    readShells(tabs);
    return {
      mode: isRail(v.mode) ? v.mode : 'term',
      tabs,
      active: tabs.some((x) => x.id === v.active) ? (v.active as number) : (tabs[0]?.id ?? 0),
      collapsed: v.collapsed && typeof v.collapsed === 'object' ? v.collapsed : {},
      filter: readFilter(v.filter),
    };
  } catch {
    return empty;
  }
}

const saved = read();
export const con = $state<Saved & { seen: boolean }>({ ...saved, seen: false });
let seq = Math.max(0, ...saved.tabs.map((x) => x.id));
let sids = Math.max(0, ...saved.tabs.flatMap((x) => x.shells ?? []).map((x) => x.sid));
const newShell = (serverId: string, name: string): Shell => ({ sid: ++sids, serverId, name });
/** The tabs with broadcast on. It is never kept: after a start it is off. */
export const broadcasting = $state<Record<number, boolean>>({});
let timer: ReturnType<typeof setTimeout> | undefined;

function save(): void {
  clearTimeout(timer);
  timer = setTimeout(() => setPref(KEY, JSON.stringify({ mode: con.mode, tabs: con.tabs.filter((x) => !x.qs), active: con.active, collapsed: con.collapsed, filter: con.filter })), 300);
}

export function setMode(m: RailMode): void {
  con.mode = m;
  save();
}

/** The tab shows the server in the mode (a terminal tab may hold several servers). */
export const holds = (tab: ConTab, serverId: string, mode: TabMode): boolean =>
  tab.mode === mode && (mode === 'term' ? !!tab.shells?.some((x) => x.serverId === serverId) : tab.serverId === serverId);

/** Opens the session of a server in a mode, or brings the open one forward (a terminal may have more tabs: see duplicateTab). */
export function openTab(serverId: string, name: string, mode: ConMode, watch = false): void {
  const same = con.tabs.filter((x) => holds(x, serverId, mode) && !!x.watch === watch);
  // the tab on the screen, then one with this server alone, then any that has it
  const have = same.find((x) => x.id === con.active) ?? same.find((x) => (x.shells?.length ?? 1) === 1) ?? same[0];
  if (have) con.active = have.id;
  else {
    const tab: ConTab = { id: ++seq, serverId, name, mode, ...(watch ? { watch: true } : {}), ...(mode === 'term' ? { shells: [newShell(serverId, name)] } : {}) };
    con.tabs.push(tab);
    con.active = tab.id;
  }
  save();
}

/** A tab is named and marked after its first shell; its tiles changed, so broadcast goes off. */
function rearranged(tab: ConTab): void {
  const first = tab.shells?.[0];
  if (first) {
    tab.serverId = first.serverId;
    tab.name = first.name;
  }
  delete broadcasting[tab.id];
}

/** Another terminal of the server of one shell of a tab, in a tab right after it. */
export function duplicateTab(id: number, sid?: number): void {
  const i = con.tabs.findIndex((x) => x.id === id);
  const from = con.tabs[i]?.shells?.find((x) => x.sid === sid) ?? con.tabs[i]?.shells?.[0];
  if (!from) return;
  const tab: ConTab = { id: ++seq, serverId: from.serverId, name: from.name, mode: 'term', shells: [newShell(from.serverId, from.name)] };
  con.tabs.splice(i + 1, 0, tab);
  con.active = tab.id;
  save();
}

/** The shells of one terminal tab join those of another; the shells live on. False: there would be more than four. */
export function mergeTabs(fromId: number, intoId: number): boolean {
  const from = con.tabs.find((x) => x.id === fromId);
  const into = con.tabs.find((x) => x.id === intoId);
  if (!from?.shells || !into?.shells || from === into || from.shells.length + into.shells.length > MAX_SHELLS) return false;
  into.shells = [...into.shells, ...from.shells];
  rearranged(into);
  closeTab(from.id);
  con.active = into.id;
  save();
  return true;
}

/** Every shell of a tab goes back to a tab of its own, right after it. */
export function splitApart(id: number): void {
  const i = con.tabs.findIndex((x) => x.id === id);
  const tab = con.tabs[i];
  if (!tab?.shells || tab.shells.length < 2) return;
  const [first, ...rest] = tab.shells;
  tab.shells = [first];
  rearranged(tab);
  con.tabs.splice(i + 1, 0, ...rest.map((x): ConTab => ({ id: ++seq, serverId: x.serverId, name: x.name, mode: 'term', shells: [x] })));
  con.active = tab.id;
  save();
}

/** One tile closes; the others take its place and keep their shells. The last one takes the tab with it. */
export function closeShell(id: number, sid: number): void {
  const tab = con.tabs.find((x) => x.id === id);
  if (!tab?.shells) return;
  if (tab.shells.length < 2) {
    closeTab(id);
    return;
  }
  tab.shells = tab.shells.filter((x) => x.sid !== sid);
  rearranged(tab);
  save();
}

/** Two tiles change places. */
export function swapShells(id: number, a: number, b: number): void {
  const tab = con.tabs.find((x) => x.id === id);
  const i = tab?.shells?.findIndex((x) => x.sid === a) ?? -1;
  const j = tab?.shells?.findIndex((x) => x.sid === b) ?? -1;
  if (!tab?.shells || i < 0 || j < 0 || i === j) return;
  const next = [...tab.shells];
  [next[i], next[j]] = [next[j], next[i]];
  tab.shells = next;
  tab.serverId = next[0].serverId;
  tab.name = next[0].name;
  save();
}

export function setRatio(id: number, r: { x?: number; y?: number }): void {
  const tab = con.tabs.find((x) => x.id === id);
  if (!tab) return;
  Object.assign(tab, r);
  save();
}

export function setBroadcast(id: number, on: boolean): void {
  if (on) broadcasting[id] = true;
  else delete broadcasting[id];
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
export function openWebTab(resId: number, name: string, serverId: string, icon: string, tcp = false): void {
  const have = con.tabs.find((x) => x.mode === 'web' && x.resId === resId);
  if (have) con.active = have.id;
  else {
    const tab: ConTab = { id: ++seq, serverId, name, mode: 'web', resId, icon, ...(tcp ? { tcp } : {}) };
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
export function syncWeb(list: readonly { id: number; name: string; icon: string; server_id: string; kind?: string }[]): void {
  let changed = false;
  for (const tab of [...con.tabs]) {
    if (tab.mode !== 'web') continue;
    const r = list.find((x) => x.id === tab.resId);
    if (!r) {
      closeTab(tab.id);
      continue;
    }
    if (r.name !== tab.name || r.icon !== tab.icon || r.server_id !== tab.serverId || (r.kind === 'tcp') !== !!tab.tcp) {
      tab.tcp = r.kind === 'tcp';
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
  delete broadcasting[id];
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

/** The names of servers change: a tab keeps the name of its server. */
export function syncNames(names: Map<string, string>): void {
  let changed = false;
  for (const tab of con.tabs) {
    for (const shell of tab.shells ?? []) {
      const own = names.get(shell.serverId);
      if (own && own !== shell.name) {
        shell.name = own;
        changed = true;
      }
    }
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

/**
 * Tabs that were kept before the application knew several servers hold plain ids: they are of the server the application was on, and
 * from now on their ids carry it (the lists name a device by its server too).
 */
export function adoptServerOnTabs(sid: string): void {
  if (!sid) return;
  let changed = false;
  const own = (id: string): string => {
    if (splitId(id).server) return id;
    changed = true;
    return cardId(sid, id);
  };
  for (const tab of con.tabs) {
    if (tab.qs) continue; // a computer of Quick Support is of the current server and is not kept
    tab.serverId = own(tab.serverId);
    for (const sh of tab.shells ?? []) sh.serverId = own(sh.serverId);
    if (tab.mode === 'web' && tab.resId !== undefined && tab.resId < 10_000_000) {
      tab.resId = mapNum(sid, tab.resId);
      changed = true;
    }
  }
  if (changed) save();
}

// The folders of the servers: a flat list from the server (with parent_id) is turned into a tree here. Every place that shows
// folders (the filter of the dashboard, the Console, the access of a user, the keys) goes through these helpers.
import type { Group, ServerCard } from './api';
import { isOf } from './fleet.ts';

export const MAX_FOLDER_DEPTH = 8;
export const MAX_FOLDER_NAME = 40;

export interface FolderNode extends Group {
  /** 0 for a folder of the top level. */
  depth: number;
  /** The names from the top level down, joined by " / ". */
  path: string;
  children: FolderNode[];
}

/** The tree, in the order of the list: the top level first, every folder followed by its subfolders (depth first). */
export function buildTree(list: readonly Group[]): FolderNode[] {
  const byParent = new Map<number | null, Group[]>();
  const ids = new Set(list.map((g) => g.id));
  for (const g of list) {
    // a folder whose parent is unknown (a stale list) is shown on the top level rather than lost
    const p = g.parent_id != null && ids.has(g.parent_id) ? g.parent_id : null;
    byParent.set(p, [...(byParent.get(p) ?? []), g]);
  }
  const make = (g: Group, depth: number, parentPath: string, seen: Set<number>): FolderNode => {
    const path = parentPath ? `${parentPath} / ${g.name}` : g.name;
    const next = new Set(seen).add(g.id);
    return { ...g, depth, path, children: (byParent.get(g.id) ?? []).filter((c) => !next.has(c.id)).map((c) => make(c, depth + 1, path, next)) };
  };
  return (byParent.get(null) ?? []).map((g) => make(g, 0, '', new Set()));
}

/** The tree as one list in display order (a folder, then everything under it). */
export function flatten(list: readonly Group[]): FolderNode[] {
  const out: FolderNode[] = [];
  const walk = (nodes: FolderNode[]): void => {
    for (const n of nodes) {
      out.push(n);
      walk(n.children);
    }
  };
  walk(buildTree(list));
  return out;
}

/** The id of the folder and of every folder under it. */
export function subtreeIds(list: readonly Group[], id: number): Set<number> {
  const out = new Set<number>([id]);
  for (let grew = true; grew; ) {
    grew = false;
    for (const g of list) {
      if (g.parent_id != null && out.has(g.parent_id) && !out.has(g.id)) {
        out.add(g.id);
        grew = true;
      }
    }
  }
  return out;
}

/** The union of the subtrees of several folders. */
export function subtreesOf(list: readonly Group[], ids: Iterable<number>): Set<number> {
  const out = new Set<number>();
  for (const id of ids) for (const x of subtreeIds(list, id)) out.add(x);
  return out;
}

/** The folder and the folders above it, the folder first. */
export function chainOf(list: readonly Group[], id: number | null): number[] {
  const byId = new Map(list.map((g) => [g.id, g]));
  const out: number[] = [];
  for (let cur = id == null ? undefined : byId.get(id); cur && !out.includes(cur.id); cur = cur.parent_id == null ? undefined : byId.get(cur.parent_id)) out.push(cur.id);
  return out;
}

/**
 * The folders that have one of the devices somewhere under them: what a list of devices shows to somebody who does not manage the
 * folders. Such a person may know a folder for a web resource alone, and there it says nothing.
 */
export function foldersWith(list: readonly Group[], cards: readonly { group_id: number | null }[]): Group[] {
  const used = new Set(cards.flatMap((c) => chainOf(list, c.group_id)));
  return list.filter((g) => used.has(g.id));
}

export function pathOf(list: readonly Group[], id: number | null): string {
  if (id == null) return '';
  return flatten(list).find((n) => n.id === id)?.path ?? '';
}

/** How many levels the subtree of a folder has, the folder itself included. */
export function heightOf(list: readonly Group[], id: number): number {
  const kids = list.filter((g) => g.parent_id === id);
  return 1 + Math.max(0, ...kids.map((k) => heightOf(list, k.id)));
}

/** What would stop `id` from being put under `parent` (null = the top level); '' when it is allowed. */
export type MoveProblem = '' | 'self' | 'depth' | 'name';
export function moveProblem(list: readonly Group[], id: number, parent: number | null): MoveProblem {
  const me = list.find((g) => g.id === id);
  if (!me) return '';
  if (parent != null && subtreeIds(list, id).has(parent)) return 'self';
  const top = parent == null ? 0 : chainOf(list, parent).length;
  if (top + heightOf(list, id) > MAX_FOLDER_DEPTH) return 'depth';
  const clash = list.some((g) => g.id !== id && (g.parent_id ?? null) === parent && g.name.toLowerCase() === me.name.toLowerCase());
  return clash ? 'name' : '';
}

/** The entries of a select: a "none" entry first, then the folders in tree order, each with its depth (for the indent) and its path. */
export function folderOptions(list: readonly Group[], none: string, noneValue = '0'): { v: string; t: string; d?: number; b?: string; i?: string }[] {
  // a folder has the icon of a folder (an open one when something lies in it), the entry "none" the icon of all the folders
  const hasKids = new Set(list.map((g) => g.parent_id).filter((x): x is number => x != null));
  return [{ v: noneValue, t: none, i: 'folders' }, ...flatten(list).map((n) => ({ v: String(n.id), t: n.name, d: n.depth, b: n.path, i: hasKids.has(n.id) ? 'folder-open' : 'folder' }))];
}

// ---- the list of the Devices section, split by folders: the same tree and the same order of the folders as in the Console.
// The devices come sorted by name from the server and keep that order inside their folder.

/** One piece of the list: the header of a folder (null: no header) and the devices that stand directly under it. */
export interface DashSection {
  key: string;
  /** The header of a Linager server (several are open): its name, how many devices are listed and whether it is folded. The server has no cards of its own here. */
  server?: { sid: string; title: string; count: number; closed: boolean };
  folder: { name: string; depth: number; count: number; closed: boolean } | null;
  /** How deep the devices stand: 0 in a plain list, one level inside their folder otherwise. */
  indent: number;
  cards: ServerCard[];
}

/** The key of the section of the devices outside any folder. */
export const LOOSE_KEY = 'none';

const plain = (cards: ServerCard[]): DashSection[] => [{ key: 'all', folder: null, indent: 0, cards }];

/**
 * The sections for the chosen place of the sidebar: 'all', 'none' (outside any folder) or the id of a folder. `cards` are the
 * ones that passed the filters. A folder with nothing under it is left out; a folder without subfolders is a plain list.
 * `noFolder` names the section of the devices outside any folder, which stands last.
 */
export function sectionsOf(groups: readonly Group[], cards: ServerCard[], selected: string, closed: ReadonlySet<string>, noFolder: string): DashSection[] {
  if (selected === LOOSE_KEY || groups.length === 0 || cards.length === 0) return cards.length > 0 ? plain(cards) : [];
  const known = new Set(groups.map((g) => g.id));
  const direct = new Map<number, ServerCard[]>();
  const loose: ServerCard[] = [];
  for (const c of cards) {
    if (c.group_id === null || !known.has(c.group_id)) loose.push(c);
    else direct.set(c.group_id, [...(direct.get(c.group_id) ?? []), c]);
  }
  let roots = buildTree(groups);
  if (selected !== 'all') {
    const find = (nodes: FolderNode[]): FolderNode | undefined => {
      for (const n of nodes) {
        const hit = String(n.id) === selected ? n : find(n.children);
        if (hit) return hit;
      }
      return undefined;
    };
    const node = find(roots);
    if (!node || node.children.length === 0) return plain(cards);
    roots = [node];
  }
  const total = (n: FolderNode): number => (direct.get(n.id)?.length ?? 0) + n.children.reduce((a, c) => a + total(c), 0);
  const base = roots[0]?.depth ?? 0;
  const out: DashSection[] = [];
  const walk = (nodes: FolderNode[]): void => {
    for (const n of nodes) {
      const count = total(n);
      if (count === 0) continue;
      const key = String(n.id);
      const shut = closed.has(key);
      const depth = n.depth - base;
      out.push({ key, folder: { name: n.name, depth, count, closed: shut }, indent: depth + 1, cards: [] });
      if (shut) continue;
      // the subfolders first, then the devices of the folder itself
      walk(n.children);
      const own = direct.get(n.id);
      if (own) out.push({ key: `${key}/own`, folder: null, indent: depth + 1, cards: own });
    }
  };
  walk(roots);
  if (selected === 'all' && loose.length > 0) {
    const shut = closed.has(LOOSE_KEY);
    out.push({ key: LOOSE_KEY, folder: { name: noFolder, depth: 0, count: loose.length, closed: shut }, indent: 1, cards: shut ? [] : loose });
  }
  return out;
}

/** Where the devices of the Linager servers are chosen in the sidebar: a server node is "s:<profile>", a folder is its number in the lists. */
export const serverNode = (sid: string): string => `s:${sid}`;
/** The devices of a server that stand in no folder. */
export const looseOf = (sid: string): string => `n:${sid}`;

/**
 * The sections of the list when several Linager servers are open: each server is a header, and under it come its folders and devices as
 * they are for one server. `selected` is 'all', 'none' (outside any folder), a folder (a number of the lists) or the node of a server;
 * a server that the choice does not reach is left out. A folded server shows only its header.
 */
export function sectionsOfServers(
  heads: readonly { sid: string; title: string }[],
  groups: readonly (Group & { sid: string })[],
  cards: readonly (ServerCard & { sid: string })[],
  selected: string,
  closed: ReadonlySet<string>,
  noFolder: string,
): DashSection[] {
  const out: DashSection[] = [];
  for (const h of heads) {
    const mine = cards.filter((c) => c.sid === h.sid);
    let sel: string | null;
    if (selected === 'all' || selected === 'none') sel = selected;
    else if (selected === serverNode(h.sid)) sel = 'all';
    else if (selected === looseOf(h.sid)) sel = 'none';
    else sel = /^\d+$/.test(selected) && isOf(h.sid, Number(selected)) ? selected : null;
    if (sel === null || mine.length === 0) continue;
    const key = `srv:${h.sid}`;
    const shut = closed.has(key);
    out.push({ key, server: { sid: h.sid, title: h.title, count: mine.length, closed: shut }, folder: null, indent: 0, cards: [] });
    if (shut) continue;
    for (const sec of sectionsOf(groups.filter((g) => g.sid === h.sid), mine, sel, closed, noFolder)) {
      out.push({ ...sec, key: `${h.sid}|${sec.key}`, indent: sec.indent + 1, folder: sec.folder ? { ...sec.folder, depth: sec.folder.depth + 1 } : null });
    }
  }
  return out;
}

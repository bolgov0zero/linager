// The rules of the window "Role and access": the steps of a role, what an operator can be given with and without the Devices
// section, and which devices a draft shows. No interface and no calls: the tests run it as it is.
import type { Group, Role, ServerCard, UserAccess } from '../api';
import { buildTree, subtreeIds, subtreesOf, type FolderNode } from '../folders.ts'; // the extension: the tests run this file with node

export type StepId = 'user' | 'sections' | 'devices' | 'modules' | 'web' | 'qs' | 'review';

export const FLOW: Record<Role, StepId[]> = {
  admin: ['user'],
  operator: ['user', 'sections', 'devices', 'modules', 'web', 'qs', 'review'],
  auditor: ['user', 'devices', 'review'],
};

/** The ways to connect to a device: an operator is given at least one of them (the server asks the same). */
export const CONNECT_MODULES: readonly string[] = ['terminal', 'desktop', 'assistant', 'assistant_view'];
/** The modules reachable from the Console: all an operator without the Devices section can be given. */
export const CONSOLE_MODULES: readonly string[] = [...CONNECT_MODULES, 'files', 'processes', 'services', 'users'];
/** The modules that give the access of root on the host. */
export const ROOT_MODULES: readonly string[] = ['terminal', 'desktop', 'assistant', 'files', 'network', 'firewall', 'security', 'users', 'docker', 'virt'];

export interface ModuleGroup { key: 'connect' | 'windows' | 'fs' | 'system' | 'net' | 'apps'; modules: string[] }
export const CONSOLE_GROUPS: ModuleGroup[] = [
  { key: 'connect', modules: ['terminal', 'desktop', 'assistant', 'assistant_view'] },
  { key: 'windows', modules: ['files', 'processes', 'services', 'users'] },
];
export const ALL_GROUPS: ModuleGroup[] = [
  { key: 'connect', modules: ['terminal', 'desktop', 'assistant', 'assistant_view'] },
  { key: 'fs', modules: ['files', 'disk'] },
  { key: 'system', modules: ['services', 'processes', 'logs', 'apt', 'users'] },
  { key: 'net', modules: ['network', 'firewall', 'security'] },
  { key: 'apps', modules: ['docker', 'virt'] },
];

const QS = 'quicksupport';

/** What the window holds while it is open. `modules` are the modules of a device; Quick Support is a switch of its own. */
export interface Draft {
  role: Role;
  devices: boolean;
  servers: string[];
  groups: number[];
  tags: number[];
  modules: string[];
  web: number[];
  qs: boolean;
  qsTags: number[];
}

export function draftOf(role: Role, a?: UserAccess): Draft {
  return {
    role,
    devices: a?.devices ?? true,
    servers: [...(a?.servers ?? [])],
    groups: [...(a?.groups ?? [])],
    tags: [...(a?.tags ?? [])],
    modules: (a?.modules ?? []).filter((m) => m !== QS),
    web: [...(a?.web ?? [])],
    qs: a?.modules.includes(QS) ?? false,
    qsTags: [...(a?.qs_tags ?? [])],
  };
}

/** The modules that are saved: without the Devices section the ones of the page of a device are taken off. */
export const effectiveModules = (d: Draft): string[] => (d.role !== 'operator' ? [] : d.devices ? d.modules : d.modules.filter((m) => CONSOLE_MODULES.includes(m)));
export const droppedModules = (d: Draft): string[] => (d.devices ? [] : d.modules.filter((m) => !CONSOLE_MODULES.includes(m)));
/** An operator without a way to connect cannot be saved. */
export const needsConnection = (d: Draft): boolean => d.role === 'operator' && !d.modules.some((m) => CONNECT_MODULES.includes(m));

/** What is sent to the server. */
export function accessOfDraft(d: Draft): UserAccess {
  if (d.role === 'admin') return { servers: [], groups: [], tags: [], modules: [], web: [], qs_tags: [] };
  const base = { servers: [...d.servers], groups: [...d.groups], tags: [...d.tags] };
  if (d.role === 'auditor') return { ...base, modules: [], web: [], qs_tags: [] };
  return { ...base, modules: [...effectiveModules(d), ...(d.qs ? [QS] : [])], web: [...d.web], qs_tags: d.qs ? [...d.qsTags] : [], devices: d.devices };
}

// ---- the devices ----

/** Why a device is visible: through a folder, through a tag (its id), by itself, or not at all. */
export type Why = { by: 'folder' } | { by: 'tag'; tag: number } | { by: 'self' } | null;

export function whyVisible(d: Draft, covered: ReadonlySet<number>, s: ServerCard): Why {
  if (s.group_id != null && covered.has(s.group_id)) return { by: 'folder' };
  const tag = (s.tag_items ?? []).find((x) => d.tags.includes(x.id));
  if (tag) return { by: 'tag', tag: tag.id };
  return d.servers.includes(s.id) ? { by: 'self' } : null;
}

export function visibleDevices(d: Draft, groups: readonly Group[], servers: readonly ServerCard[]): ServerCard[] {
  const covered = subtreesOf(groups, d.groups);
  return servers.filter((s) => whyVisible(d, covered, s) !== null);
}

/** The key of the devices outside any folder. */
export const LOOSE = 'none';
export type FolderKey = number | typeof LOOSE;

const looseOf = (groups: readonly Group[], servers: readonly ServerCard[]): ServerCard[] => {
  const known = new Set(groups.map((g) => g.id));
  return servers.filter((s) => s.group_id == null || !known.has(s.group_id));
};
const under = (groups: readonly Group[], servers: readonly ServerCard[], id: FolderKey): ServerCard[] => {
  if (id === LOOSE) return looseOf(groups, servers);
  const ids = subtreeIds(groups, id);
  return servers.filter((s) => s.group_id != null && ids.has(s.group_id));
};

export type TreeRow =
  | { kind: 'folder'; key: FolderKey; name: string; depth: number; open: boolean }
  | { kind: 'device'; server: ServerCard; depth: number };

/**
 * The tree of the folders with their devices, folded unless the folder is in `open`. The order is the one of the Console: the
 * subfolders first (in the order of the folders), then the devices by name; the devices outside any folder stand last. A search
 * opens what has a match. The name of the group without a folder is `looseName`.
 */
export function treeRows(groups: readonly Group[], servers: readonly ServerCard[], open: ReadonlySet<FolderKey>, query: string, looseName: string): TreeRow[] {
  const q = query.trim().toLowerCase();
  const hit = (s: ServerCard): boolean => !q || `${s.name} ${s.address}`.toLowerCase().includes(q);
  const rows: TreeRow[] = [];
  const matches = (n: FolderNode): boolean => !q || n.name.toLowerCase().includes(q) || under(groups, servers, n.id).some(hit) || n.children.some(matches);
  const walk = (n: FolderNode, above: boolean): void => {
    if (!above && !matches(n)) return;
    const named = above || (!!q && n.name.toLowerCase().includes(q));
    const shown = !!q || open.has(n.id);
    rows.push({ kind: 'folder', key: n.id, name: n.name, depth: n.depth, open: shown });
    if (!shown) return;
    for (const c of n.children) walk(c, named);
    for (const s of servers) if (s.group_id === n.id && (named || hit(s))) rows.push({ kind: 'device', server: s, depth: n.depth + 1 });
  };
  for (const n of buildTree(groups)) walk(n, false);
  const loose = looseOf(groups, servers).filter(hit);
  if (loose.length > 0) {
    const shown = !!q || open.has(LOOSE);
    rows.push({ kind: 'folder', key: LOOSE, name: looseName, depth: 0, open: shown });
    if (shown) for (const s of loose) rows.push({ kind: 'device', server: s, depth: 1 });
  }
  return rows;
}

export interface FolderState {
  /** How many devices under the folder are visible, and how many there are. */
  visible: number;
  total: number;
  /** The whole folder is given: itself, from a folder above, or (outside any folder) every device of it. */
  whole: boolean;
  /** Given from a folder above: it cannot be switched here. */
  inherited: boolean;
  /** Something inside is given, not the whole. */
  mix: boolean;
}

export function folderState(d: Draft, groups: readonly Group[], servers: readonly ServerCard[], id: FolderKey): FolderState {
  const all = under(groups, servers, id);
  const covered = subtreesOf(groups, d.groups);
  const visible = all.filter((s) => whyVisible(d, covered, s) !== null).length;
  if (id === LOOSE) {
    const whole = all.length > 0 && all.every((s) => d.servers.includes(s.id));
    return { visible, total: all.length, whole, inherited: false, mix: !whole && visible > 0 };
  }
  const self = d.groups.includes(id);
  const inherited = !self && covered.has(id);
  const whole = self || inherited;
  const inner = subtreeIds(groups, id);
  return { visible, total: all.length, whole, inherited, mix: !whole && (visible > 0 || d.groups.some((g) => inner.has(g))) };
}

/** Gives or takes away a folder. A folder that is given covers what is under it, so the single choices there are dropped. */
export function toggleFolder(d: Draft, groups: readonly Group[], servers: readonly ServerCard[], id: FolderKey): Pick<Draft, 'groups' | 'servers'> {
  const inside = under(groups, servers, id).map((s) => s.id);
  if (id === LOOSE) {
    const all = inside.every((x) => d.servers.includes(x));
    const rest = d.servers.filter((x) => !inside.includes(x));
    return { groups: d.groups, servers: all ? rest : [...rest, ...inside] };
  }
  if (d.groups.includes(id)) return { groups: d.groups.filter((g) => g !== id), servers: d.servers };
  if (subtreesOf(groups, d.groups).has(id)) return { groups: d.groups, servers: d.servers };
  const inner = subtreeIds(groups, id);
  return { groups: [...d.groups.filter((g) => !inner.has(g)), id], servers: d.servers.filter((x) => !inside.includes(x)) };
}

// What a key can be bound to: the servers and the folders of the panel, and the web resources (no imports of the application: the tests load this file as it is).
import type { Group } from '../api';
import type { Entry, KeyUse, Ref } from './vault';

/** What a key is for: its type and, for two of the three uses, which. */
export type KeyKind = Pick<Entry, 'type' | 'uses'>;

export interface DirServer {
  id: string;
  name: string;
  group_id: number | null;
  /** The remote desktop (RDP) is offered for it, and the Assistant (the prompts of UAC and the sign-in screen). */
  rdp: boolean;
  asst: boolean;
}
/** A web resource a key can be bound to; its id is `web:` and the number (a key bound to resources keeps these ids next to the servers). */
export interface DirResource {
  id: string;
  name: string;
  group_id: number | null;
  server_id: string;
}
export const WEB_REF = 'web:';
/** What a key can be bound to, in the list of a binding. */
export interface DirItem {
  id: string;
  name: string;
  group_id: number | null;
}
export interface Directory {
  servers: DirServer[];
  /** The web resources (what a key of the type Web is bound to). */
  resources: DirResource[];
  /** The folders (with parent_id): a key bound to a folder is bound to everything under it. */
  groups: Group[];
}

/**
 * What a key of this type may be bound to: the remote desktop takes the servers that offer RDP, a prompt of UAC the servers that have the
 * Assistant, a login of a web resource the resources, "any" every server. The folders are always all of them.
 */
export function bindables(dir: Directory, kind: KeyKind): DirItem[] {
  // the uses of the key (`usesOf` of vault.ts; a plain import of it would not load in the tests, which run without a bundler)
  const uses: KeyUse[] = kind.uses ?? (kind.type === 'any' ? ['rdp', 'uac', 'web'] : [kind.type]);
  const web = uses.includes('web');
  const rdp = uses.includes('rdp');
  const uac = uses.includes('uac');
  if (web && !rdp && !uac) return dir.resources;
  // a key for several uses: the servers that fit one of them; the login of a web resource is reached through the server of the resource, so
  // "web" together with another use takes every server, as "any" does
  if (web) return dir.servers;
  if (rdp && uac) return dir.servers.filter((s) => s.rdp || s.asst);
  return rdp ? dir.servers.filter((s) => s.rdp) : dir.servers.filter((s) => s.asst);
}

/** A binding after the type of a key changed: what the new type cannot be bound to is taken off; what the panel does not know any more stays (it is shown as gone). */
export function fitBinding(refs: readonly Ref[], dir: Directory, kind: KeyKind): Ref[] {
  const fits = new Set(bindables(dir, kind).map((x) => x.id));
  const known = new Set([...dir.servers.map((x) => x.id), ...dir.resources.map((x) => x.id)]);
  return refs.filter((r) => fits.has(r.id) || !known.has(r.id));
}


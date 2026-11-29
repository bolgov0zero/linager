// What a key can be bound to: the servers and the folders of the panel, and the web resources (no imports of the application: the tests load this file as it is).
import type { Group } from '../api';
import type { EntryType, Ref } from './vault';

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
export function bindables(dir: Directory, type: EntryType): DirItem[] {
  switch (type) {
    case 'rdp':
      return dir.servers.filter((s) => s.rdp);
    case 'uac':
      return dir.servers.filter((s) => s.asst);
    case 'web':
      return dir.resources;
    default:
      return dir.servers;
  }
}

/** A binding after the type of a key changed: what the new type cannot be bound to is taken off; what the panel does not know any more stays (it is shown as gone). */
export function fitBinding(refs: readonly Ref[], dir: Directory, type: EntryType): Ref[] {
  const fits = new Set(bindables(dir, type).map((x) => x.id));
  const known = new Set([...dir.servers.map((x) => x.id), ...dir.resources.map((x) => x.id)]);
  return refs.filter((r) => fits.has(r.id) || !known.has(r.id));
}


// The web resources the user may open, kept in one place for the section "Web" and the Console. With several Linager servers open each
// server is read with its own sign-in; the number of a resource, its folder and its device carry the server (fleet.ts), so a resource of
// one server is never taken for another's.
import { api, forServer, type WebResource } from '../api';
import { cardId, mapNum } from '../fleet';
import { listedServers } from '../fleet.svelte';

/** A resource with its server: `id` is the number of the lists, `rid` the number on its server, `sid` the profile of the server. */
export interface WebRes extends WebResource {
  sid: string;
  rid: number;
}

export const web = $state<{ list: WebRes[]; loaded: boolean; failed: boolean }>({ list: [], loaded: false, failed: false });

const opt = (sid: string, n: number | null): number | null => (n === null ? null : mapNum(sid, n));

/** A resource as a server gave it, made one of the lists. */
export function webOf(sid: string, r: WebResource): WebRes {
  return { ...r, sid, rid: r.id, id: mapNum(sid, r.id), server_id: cardId(sid, r.server_id), group_id: opt(sid, r.group_id), own_group_id: opt(sid, r.own_group_id) };
}

export async function loadWeb(): Promise<void> {
  const ids = listedServers();
  let bad = 0;
  const parts = await Promise.all(ids.map(async (sid) => {
    try {
      return (await forServer(sid, api).webList()).map((r) => webOf(sid, r));
    } catch {
      bad++;
      return web.list.filter((r) => r.sid === sid); // what was known stays
    }
  }));
  web.list = parts.flat();
  web.failed = ids.length > 0 && bad === ids.length;
  web.loaded = true;
}

/** Checks every resource (the button "Check") and shows the answers. */
export async function checkWeb(): Promise<void> {
  const ids = listedServers();
  const parts = await Promise.all(ids.map(async (sid) => (await forServer(sid, api).webCheck()).map((r) => webOf(sid, r))));
  web.list = parts.flat();
}

/** One resource came back from the server: it takes the place of the old one. */
export function putWeb(r: WebRes): void {
  const i = web.list.findIndex((x) => x.id === r.id);
  if (i < 0) web.list = [...web.list, r];
  else web.list[i] = r;
}

export function dropWeb(id: number): void {
  web.list = web.list.filter((x) => x.id !== id);
}

export const resource = (id: number): WebRes | undefined => web.list.find((x) => x.id === id);

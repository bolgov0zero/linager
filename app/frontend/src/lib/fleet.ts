// The devices of several Linager servers in one list. An id of a device, a folder, a tag or a web resource is only unique on its own
// server, so in the lists of the application (the Devices, the Console, the Resources) they carry their server:
//   - the id of a device is "<profile id>~<id>" (a string, so every map and key of a page works as before);
//   - the number of a folder, a tag or a resource is made one number for all the servers (the part of the number above 10^7 is the
//     server), so the code that builds trees of folders from numbers works as before.
// A call to a server takes the plain id back (`splitId`, `plainNum`) and names the server (`forServer`).

import { getActiveServer, withServer } from './server-ctx.ts';

export const SEP = '~';

/** The id of a device in the lists: with its server ("" server: the plain id, as one server has it). */
export const cardId = (server: string, id: string): string => (server ? `${server}${SEP}${id}` : id);

/** A list id taken apart: the server (the profile; "" when the id is plain) and the id on that server. */
export function splitId(id: string): { server: string; id: string } {
  const i = id.indexOf(SEP);
  return i < 0 ? { server: '', id } : { server: id.slice(0, i), id: id.slice(i + 1) };
}

const SPAN = 10_000_000;
const baseOf = (server: string): number => (Number.parseInt(server.slice(0, 6), 16) || 0) * SPAN;

/** The number of a folder (a tag, a resource) of a server as it stands in the lists of all the servers. */
export const mapNum = (server: string, n: number): number => baseOf(server) + n;
/** The number as the server has it, back from the number of the lists. */
export const plainNum = (n: number): number => n % SPAN;
/** The number of the lists is of this server. */
export const isOf = (server: string, n: number): boolean => n - plainNum(n) === baseOf(server);

/**
 * Runs a call about a device of the lists: it goes to the server the id names (a plain id: the one this window is on), with the plain id.
 * The call must start its requests before it first waits (every call of api.ts does).
 */
export function callAt<T>(id: string, fn: (plain: string) => T): T {
  const at = splitId(id);
  return withServer(at.server || getActiveServer(), () => fn(at.id));
}

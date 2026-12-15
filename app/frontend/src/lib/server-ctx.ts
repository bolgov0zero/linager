// The Linager server the calls of a page go to, see the note below. Kept apart so that both api.ts and live.ts can read it.

// The application may be connected to several servers. A call names its server by the path (`s/<profile id>/api/...`); a call that names
// none goes to the one the application has open as the current server. A window of one server (a terminal, the Settings, the Files)
// sets its server once, when it starts (`setActiveServer`); a page that shows several servers at a time asks for a view of `api` that is
// bound to one of them (`forServer`). A call takes its server and its token when it starts, in the same turn, so a later change of the
// active server does not move a call that is under way.
let activeServer = '';
export const getActiveServer = (): string => activeServer;
/** The server the calls of this window go to ("" is the current one of the application). */
export function setActiveServer(id: string): void {
  activeServer = id;
}
/** The path of a call to a server: the same path, behind the id of the server when it is named. */
export const at = (path: string, server = activeServer): string => (server ? `s/${encodeURIComponent(server)}/${path}` : path);
/** Runs fn with the calls it starts going to this server; fn must start them before it first waits. */
export function withServer<T>(server: string, fn: () => T): T {
  const was = activeServer;
  activeServer = server;
  try {
    return fn();
  } finally {
    activeServer = was;
  }
}
/** A view of an object of calls (`api`, `serverApi2`, ...) whose every call goes to this server. */
export function forServer<T extends object>(server: string, target: T): T {
  return new Proxy(target, {
    get(obj, prop, receiver) {
      const v = Reflect.get(obj, prop, receiver) as unknown;
      return typeof v === 'function' ? (...args: unknown[]) => withServer(server, () => (v as (...a: unknown[]) => unknown).apply(obj, args)) : v;
    },
  });
}

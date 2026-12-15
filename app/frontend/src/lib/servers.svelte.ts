// The Linager servers the application knows, and how each one is doing. The list comes from the application (profiles); the state of
// a server is what this window found out about it: signed in, a sign-in is needed, no answer, the device is not approved yet, or the
// certificate is not the one that was pinned.
import { forServer, api, ApiError } from './api';
import { native, NativeError, type AppState, type ProfileView } from './native';
import { setServerNames } from './server-names.ts';

export type ServerState = 'ok' | 'login' | 'down' | 'wait' | 'pin';

export interface ServerEntry extends ProfileView {
  state: ServerState;
  /** What is shown for the server: the name the administrator gave it, else the name of the profile (the address when none). */
  title: string;
}

/** The name to show for a server: the name it says itself, else the name the profile got when it was added. */
export const serverTitle = (p: Pick<ProfileView, 'name' | 'address' | 'server_name'>): string => p.server_name || p.name || p.address;

export const servers = $state<{ list: ServerEntry[]; current: string; checked: Record<string, ServerState> }>({ list: [], current: '', checked: {} });

/** The state of a profile before anything is known: open and signed in earlier means "ok" until a call says otherwise. */
function guess(p: ProfileView, known: ServerState | undefined): ServerState {
  return known ?? (p.open ? 'ok' : 'login');
}

/** Takes the state of the application (after any call that returns it) as the list of servers. */
export function setServers(st: AppState): void {
  servers.current = st.profile?.id ?? '';
  servers.list = st.profiles.map((p) => ({ ...p, state: guess(p, servers.checked[p.id]), title: serverTitle(p) }));
  setServerNames(servers.list);
}

// The Settings are a window of their own with their own copy of this list: a server forgotten or signed out there is told to the other
// windows here, and the main window also looks at the state of the application again when it is brought to the front.
const channel = typeof BroadcastChannel === 'undefined' ? null : new BroadcastChannel('linager.servers');
/** Tells the other windows that the servers were changed (forgotten, signed out, reordered). */
export function announceServers(): void {
  channel?.postMessage('changed');
}
/** Calls `fn` when another window changed the servers or this one was brought to the front. Returns the stop function. */
export function watchServers(fn: () => void): () => void {
  if (channel) channel.onmessage = () => fn();
  window.addEventListener('focus', fn);
  return () => {
    if (channel) channel.onmessage = null;
    window.removeEventListener('focus', fn);
  };
}

export function setServerState(id: string, state: ServerState): void {
  servers.checked[id] = state;
  const e = servers.list.find((x) => x.id === id);
  if (e) e.state = state;
}

export const serverById = (id: string): ServerEntry | undefined => servers.list.find((x) => x.id === id);
/** More than one server is known: the lists get the level "server". */
export const manyServers = (): boolean => servers.list.length > 1;

/** What an answer to "who am I" or an error of opening says about a server. */
export function stateOfError(e: unknown): ServerState {
  if (e instanceof NativeError) return e.code === 'pin_mismatch' ? 'pin' : 'down';
  if (e instanceof ApiError) {
    if (e.status === 401) return 'login';
    if (e.status === 403 && e.code === 'device_denied') return 'login';
    if (e.status === 0 || e.status === 503 || e.status === 502) return 'down';
  }
  return 'down';
}

/**
 * Looks at one server without making it the current one: opens its connection when it is closed, asks "who am I" and records the
 * state. The person's rights on it are given back by `onsession`.
 */
export async function checkServer(id: string, onsession?: (s: Awaited<ReturnType<typeof api.me>>) => void): Promise<ServerState> {
  try {
    const entry = serverById(id);
    if (entry && !entry.open) setServers(await native.use(id, true));
    const s = await forServer(id, api).me();
    onsession?.(s);
    const waiting = !!s.device?.confirm && s.device.status === 'pending';
    setServerState(id, waiting ? 'wait' : 'ok');
    return waiting ? 'wait' : 'ok';
  } catch (e) {
    const st = stateOfError(e);
    setServerState(id, st);
    return st;
  }
}

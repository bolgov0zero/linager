import { splitId } from './fleet.ts';
import { windowTitle } from './server-names.ts';
import { getActiveServer } from './server-ctx.ts';

// What only the application can do. The calls go to the local server of the application (internal/local), under the
// same random path as the page itself, so they are relative.

export interface ProfileView {
  id: string;
  name: string;
  address: string;
  fingerprint: string;
  login: string;
  /** A password is saved in the keychain. */
  saved: boolean;
  /** A session of an earlier run is kept (the server renews it for seven days of use): open without asking. */
  session: boolean;
  /** What the Linager server says about itself, kept at the sign-in: its stable id and the name an administrator gave it. */
  server_id: string;
  server_name: string;
  /** A connection to this server is open now (the application may keep several open). */
  open: boolean;
  /** It is the server that a call naming none means: the one opened last. */
  current: boolean;
}

export interface AppState {
  version: string;
  connected: boolean;
  /** The profile used last. The servers are in the order the person gave them, not by use. */
  last?: string;
  profile?: ProfileView;
  profiles: ProfileView[];
  /** The page runs inside the application window (false: in a browser during development). */
  native: boolean;
}

/** The port of a TCP resource on this computer and what goes through it. */
export interface TcpStats {
  port: number;
  wanted: number;
  opened: number;
  total: number;
  sent: number;
  received: number;
  conns: { from: string; since: number; sent: number; received: number }[];
  /** Why the last connection did not reach the target: refused by the server (status) or by the target (reason). */
  failure: '' | 'tunnel' | 'target';
  status: number;
  reason: string;
  closed: '' | 'idle';
}

export type TrayMode = 'terminal' | 'rdp' | 'asst';
export interface TrayEntry { server_id: string; name: string; modes: TrayMode[] }

export type WindowKind = 'terminal' | 'note' | 'files' | 'manager' | 'editor' | 'rdp' | 'asst' | 'settings';

/** A file or a folder of the disk of this computer, or of a server, as the two panels of the file manager list it. */
export interface FsEntry { name: string; dir: boolean; size: number; mtime: number }
/** A side of a transfer: this computer, or a machine (id) of a Linager server (server: its profile, csrf: the token of the sign-in to it). */
export interface XferEndpoint { kind: 'local' | 'server'; id?: string; server?: string; csrf?: string }
export interface XferRequest { from: XferEndpoint; from_dir: string; to: XferEndpoint; to_dir: string; names: string[]; csrf: string; policy?: 'ask' | 'replace' | 'skip' | 'both' }
export interface XferSide { size: number; mtime: number }
export interface XferJob {
  id: number;
  /** The machines of the job. */
  ends?: { id: string; server?: string }[];
  state: 'planning' | 'running' | 'waiting' | 'done' | 'failed' | 'cancelled';
  title: string;
  current: string;
  total: number;
  done: number;
  files: number;
  files_done: number;
  skipped: number;
  error?: string;
  /** The question of a job that waits: a name that is already at the destination. */
  conflict?: { name: string; src: XferSide; dst: XferSide };
  started: number;
  finished?: number;
}

export class NativeError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
  ) {
    super(code);
  }
}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(`app/${path}`, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await res.text();
  const data = text ? (JSON.parse(text) as Record<string, unknown>) : {};
  if (!res.ok) throw new NativeError(res.status, typeof data.error === 'string' ? data.error : 'error');
  return data as T;
}

export const native = {
  state: () => call<AppState>('GET', 'state'),
  /** Puts a text on the clipboard of this computer (the application does it: the page may only right after a press). */
  clipboardWrite: (text: string) => call<{ ok: boolean }>('PUT', 'clipboard', { text }),
  /** The disk of this computer for the second panel of the file manager: where to start, and a folder with its parent ('' at the top). */
  fsHome: () => call<{ home: string; roots: string[]; sep: string }>('GET', 'fs/home'),
  fsList: (path: string) => call<{ path: string; parent: string; entries: FsEntry[] }>('GET', `fs/list?path=${encodeURIComponent(path)}`),
  fsMkdir: (path: string) => call<{ ok: boolean }>('POST', 'fs/mkdir', { path }),
  /** Files copied on a remote computer: a batch is started, the files are handed over one by one (a folder with dir), and the batch is put on the clipboard of the system. */
  clipFilesStart: () => call<{ token: string; max_bytes: number; max_files: number }>('POST', 'clipfiles'),
  clipFilesPut: async (token: string, path: string, body: Blob | null): Promise<void> => {
    const res = await fetch(`app/clipfiles/${token}?path=${encodeURIComponent(path)}${body ? '' : '&dir=1'}`, { method: 'PUT', body: body ?? undefined });
    if (!res.ok) throw new NativeError(res.status, 'clipfiles');
  },
  clipFilesCommit: (token: string) => call<{ names: number }>('POST', `clipfiles/${token}/commit`),
  /** The files that the clipboard of this computer holds as copied files (a paste into a remote desktop): the list with sizes, and an id to fetch them by; no items when it holds none. */
  clipFilesRead: () => call<{ id: string; items: { path: string; size: number; dir?: boolean; mtime: number }[]; total: number; truncated?: boolean; own?: boolean }>('POST', 'clipfiles/read'),
  clipFilesFetch: async (id: string, index: number): Promise<Blob> => {
    const res = await fetch(`app/clipfiles/out/${id}/${index}`);
    if (!res.ok) throw new NativeError(res.status, 'clipfiles');
    return res.blob();
  },
  /** The transfers between the two panels: the application moves the files, the page starts a job, watches it and answers its question. */
  xferStart: (req: XferRequest) => call<XferJob>('POST', 'xfer', req),
  xferList: () => call<{ jobs: XferJob[] }>('GET', 'xfer'),
  xferResolve: (id: number, action: 'replace' | 'skip' | 'both', all: boolean) => call<{ ok: boolean }>('POST', `xfer/${id}/resolve`, { action, all }),
  /** Stops a job that runs, or forgets one that is over. */
  xferCancel: (id: number) => call<{ ok: boolean }>('DELETE', `xfer/${id}`),
  /** The loopback address that shows a web resource (a proxy through the server and its agent); reload: the page that was open last. */
  webOpen: (id: number, address: string, reload = false, tab = '', path = '', tls: { mode: string; pin: string } = { mode: 'off', pin: '' }) =>
    call<{ url: string }>('POST', 'web/open', { server: getActiveServer(), id, address, tls_mode: tls.mode, tls_pin: tls.pin, reload, tab, path }),
  /** Opens an address of another site (a link of a page of a resource that asked for a new tab) in the browser of the system. */
  webExternal: (url: string) => call<{ ok: boolean }>('POST', 'web/external', { url }),
  /** Opens the page of a resource (its proxy is running) in the browser of the system. */
  webBrowser: (id: number) => call<{ ok: boolean }>('POST', 'web/browser', { server: getActiveServer(), id }),
  /** Opens the port of a TCP resource on this computer (only the computer itself can reach it). */
  tcpOpen: (id: number, port: number) => call<TcpStats>('POST', 'tcp/open', { server: getActiveServer(), id, port }),
  tcpStats: (id: number) => call<TcpStats>('GET', `tcp/${id}?server=${encodeURIComponent(getActiveServer())}`),
  tcpClose: (id: number) => call<{ ok: boolean }>('POST', 'tcp/close', { server: getActiveServer(), id }),
  /** A tab of the resource was closed; the proxy of the resource stops with its last tab. */
  webClose: (id: number, tab = '') => call<{ ok: boolean }>('POST', 'web/close', { server: getActiveServer(), id, tab }),
  probe: (address: string) => call<{ fingerprint: string }>('POST', 'probe', { address }),
  connect: (address: string, fingerprint: string, name = '') => call<AppState>('POST', 'connect', { address, fingerprint, name }),
  /** Opens the connection of a saved server and makes it the current one; background: opens it without changing the current one. */
  use: (id: string, background = false) => call<AppState>('POST', 'use', background ? { id, background } : { id }),
  /** Keeps the id and the name that the Linager server told about itself; duplicate_of names a profile of the same server under another address. */
  identity: (serverId: string, name: string, profile = '') =>
    call<{ duplicate_of: string; state: AppState }>('POST', `identity${profile ? `?server=${encodeURIComponent(profile)}` : ''}`, { id: serverId, name }),
  /** The profile `drop` is the same server as `keep` under a new address: `keep` takes the address and is opened there; `drop` goes. */
  merge: (keep: string, drop: string) => call<AppState>('POST', 'merge', { keep, drop }),
  /** Closes the connection of a server (no id: the current one); the other servers stay open. */
  disconnect: (id = '') => call<AppState>('POST', 'disconnect', id ? { id } : {}),
  forget: (id: string) => call<AppState>('POST', 'forget', { id }),
  /** The order of the servers, as the person arranged them (the order of the lists). */
  order: (ids: string[]) => call<AppState>('POST', 'order', { ids }),
  rememberLogin: (login: string) => call<{ ok: boolean }>('POST', `login?server=${encodeURIComponent(getActiveServer())}`, { login }),
  secret: (profile: string) => call<{ password: string }>('GET', `secret?profile=${encodeURIComponent(profile)}`),
  saveSecret: (profile: string, password: string) => call<{ ok: boolean }>('PUT', 'secret', { profile, password }),
  forgetSecret: (profile: string) => call<{ ok: boolean }>('DELETE', `secret?profile=${encodeURIComponent(profile)}`),
  /** Saves a file of the server (a path of its API) to the disk: the application asks where. saved is the path; cancelled when it was. */
  download: (path: string, name: string) => call<{ saved?: string; cancelled?: boolean }>('POST', 'download', { path, name }),
  /** The file of the vault (Keys): the application asks which file (a native dialog) and returns its bytes (base64). */
  vaultOpen: () => call<{ name?: string; data?: string; sum?: string; cancelled?: boolean }>('POST', 'vault/open', {}),
  /** The vault file chosen in the last seven days (every use renews the period): the bytes come back without a dialog. */
  vaultLast: () => call<{ name?: string; data?: string; sum?: string }>('GET', 'vault/last'),
  vaultForget: () => call<{ ok: boolean }>('DELETE', 'vault/last'),
  /** The vault that is open in the windows of the application (kept in its memory): read, put, and taken away at a lock. */
  vaultLiveGet: () => call<Record<string, unknown>>('GET', 'vault/live'),
  vaultLivePut: (record: Record<string, unknown>) => call<{ ok: boolean }>('PUT', 'vault/live', record),
  vaultLiveDelete: () => call<{ ok: boolean }>('DELETE', 'vault/live'),
  /** The application asks where to save the file (a native dialog) and writes the bytes (base64, already encrypted). */
  vaultSave: (name: string, data: string) => call<{ saved?: string; name?: string; sum?: string; cancelled?: boolean }>('POST', 'vault/save', { name, data }),
  /** Writes the vault into the file that is open, with no dialog. `base` is the fingerprint of the file as it was last seen: 409 when the file changed since. */
  vaultWrite: (data: string, base: string, force = false) => call<{ name: string; sum: string }>('PUT', 'vault/write', { data, base, force }),
  /** The connections of the tray (kept by the application, per Linager server): the entries and whether the tray exists. */
  trayGet: () => call<{ entries: TrayEntry[]; native: boolean }>('GET', `tray?server=${encodeURIComponent(getActiveServer())}`),
  /** Sets the modes (terminal, rdp, asst) of a server in the tray; no modes removes it. */
  traySet: (serverId: string, name: string, modes: TrayMode[]) => call<{ ok: boolean }>('PUT', 'tray', { server_id: serverId, name, modes, server: getActiveServer() }),
  /** The start at login (the application starts hidden in the tray). */
  autostartGet: () => call<{ supported: boolean; enabled: boolean }>('GET', 'autostart'),
  autostartSet: (enabled: boolean) => call<{ supported: boolean; enabled: boolean }>('PUT', 'autostart', { enabled }),
  /** The full screen of the window in focus: reads the state, or sets it (the system window goes to the full screen). */
  fullscreenGet: () => call<{ on: boolean }>('GET', 'fullscreen'),
  fullscreenSet: (on: boolean) => call<{ on: boolean }>('PUT', 'fullscreen', { on }),
  /** The window in focus grows or shrinks by dw, dh (the Assistant fits the window to the picture). */
  fitWindow: (dw: number, dh: number) => call<{ ok: boolean }>('PUT', 'window-fit', { dw, dh }),
  /** Opens a native window; in a browser (development) the same page opens in a new tab. */
  /** server: the Linager server (profile) the machine is on; the window is tied to it. By default the one this window talks to. */
  openWindow: async (kind: WindowKind, id: string, title: string, native: boolean, arg = '', fresh = false, server = getActiveServer()): Promise<void> => {
    // the id of a device in the lists carries its server: the window is opened for that one
    const at = splitId(id);
    if (at.server) [id, server] = [at.id, at.server];
    if (kind !== 'settings') title = windowTitle(server, title);
    if (native) {
      // fresh: a window of its own even when one of this kind is open for the server
      await call<{ ok: boolean }>('POST', 'window', { kind, id, title, arg, fresh, server });
      return;
    }
    window.open(`#/w/${kind}/${encodeURIComponent(id)}?title=${encodeURIComponent(title)}&arg=${encodeURIComponent(arg)}&srv=${encodeURIComponent(server)}`, '_blank', 'popup,width=900,height=560');
  },
};

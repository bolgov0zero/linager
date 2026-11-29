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
}

export interface AppState {
  version: string;
  connected: boolean;
  profile?: ProfileView;
  profiles: ProfileView[];
  /** The page runs inside the application window (false: in a browser during development). */
  native: boolean;
}

export type TrayMode = 'terminal' | 'rdp' | 'asst';
export interface TrayEntry { server_id: string; name: string; modes: TrayMode[] }

export type WindowKind = 'terminal' | 'note' | 'files' | 'manager' | 'editor' | 'rdp' | 'asst' | 'settings';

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
  /** The loopback address that shows a web resource (a proxy through the server and its agent); reload: the page that was open last. */
  webOpen: (id: number, address: string, reload = false, tab = '', path = '', tls: { mode: string; pin: string } = { mode: 'off', pin: '' }) =>
    call<{ url: string }>('POST', 'web/open', { id, address, tls_mode: tls.mode, tls_pin: tls.pin, reload, tab, path }),
  /** Opens an address of another site (a link of a page of a resource that asked for a new tab) in the browser of the system. */
  webExternal: (url: string) => call<{ ok: boolean }>('POST', 'web/external', { url }),
  /** Opens the page of a resource (its proxy is running) in the browser of the system. */
  webBrowser: (id: number) => call<{ ok: boolean }>('POST', 'web/browser', { id }),
  /** A tab of the resource was closed; the proxy of the resource stops with its last tab. */
  webClose: (id: number, tab = '') => call<{ ok: boolean }>('POST', 'web/close', { id, tab }),
  probe: (address: string) => call<{ fingerprint: string }>('POST', 'probe', { address }),
  connect: (address: string, fingerprint: string, name = '') => call<AppState>('POST', 'connect', { address, fingerprint, name }),
  use: (id: string) => call<AppState>('POST', 'use', { id }),
  disconnect: () => call<AppState>('POST', 'disconnect', {}),
  forget: (id: string) => call<AppState>('POST', 'forget', { id }),
  rememberLogin: (login: string) => call<{ ok: boolean }>('POST', 'login', { login }),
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
  /** The application asks where to save the file (a native dialog) and writes the bytes (base64, already encrypted). */
  vaultSave: (name: string, data: string) => call<{ saved?: string; name?: string; sum?: string; cancelled?: boolean }>('POST', 'vault/save', { name, data }),
  /** Writes the vault into the file that is open, with no dialog. `base` is the fingerprint of the file as it was last seen: 409 when the file changed since. */
  vaultWrite: (data: string, base: string, force = false) => call<{ name: string; sum: string }>('PUT', 'vault/write', { data, base, force }),
  /** The connections of the tray (kept by the application, per Linager server): the entries and whether the tray exists. */
  trayGet: () => call<{ entries: TrayEntry[]; native: boolean }>('GET', 'tray'),
  /** Sets the modes (terminal, rdp, asst) of a server in the tray; no modes removes it. */
  traySet: (serverId: string, name: string, modes: TrayMode[]) => call<{ ok: boolean }>('PUT', 'tray', { server_id: serverId, name, modes }),
  /** The start at login (the application starts hidden in the tray). */
  autostartGet: () => call<{ supported: boolean; enabled: boolean }>('GET', 'autostart'),
  autostartSet: (enabled: boolean) => call<{ supported: boolean; enabled: boolean }>('PUT', 'autostart', { enabled }),
  /** The full screen of the window in focus: reads the state, or sets it (the system window goes to the full screen). */
  fullscreenGet: () => call<{ on: boolean }>('GET', 'fullscreen'),
  fullscreenSet: (on: boolean) => call<{ on: boolean }>('PUT', 'fullscreen', { on }),
  /** The window in focus grows or shrinks by dw, dh (the Assistant fits the window to the picture). */
  fitWindow: (dw: number, dh: number) => call<{ ok: boolean }>('PUT', 'window-fit', { dw, dh }),
  /** Opens a native window; in a browser (development) the same page opens in a new tab. */
  openWindow: async (kind: WindowKind, id: string, title: string, native: boolean, arg = ''): Promise<void> => {
    if (native) {
      await call<{ ok: boolean }>('POST', 'window', { kind, id, title, arg });
      return;
    }
    window.open(`#/w/${kind}/${encodeURIComponent(id)}?title=${encodeURIComponent(title)}&arg=${encodeURIComponent(arg)}`, '_blank', 'popup,width=900,height=560');
  },
};

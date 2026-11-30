// The open vault shared between the windows of the application. Each window is a page of its own with its own memory, so the vault that
// was opened in the main window would be closed in a terminal or a remote desktop opened in a window of its own. The application keeps
// the open vault in its memory (never on the disk) and the windows follow it: one that finds it opens, a lock in one locks all.
import type { Entry, KdfParams, Session } from './vault';

/** What the application keeps: the entries and the key of the file, as the window that opened the vault holds them. */
export interface LiveRecord {
  /** The revision: it grows with every change, so that a window knows whether what it holds is older. */
  rev: number;
  /** The last use of the vault in any window (ms): the auto-lock counts from it. */
  at: number;
  file: string;
  sum: string;
  session: Session;
  entries: Entry[];
}

const b64 = (u: Uint8Array): string => {
  let s = '';
  for (const b of u) s += String.fromCharCode(b);
  return btoa(s);
};
const unb64 = (s: string): Uint8Array => Uint8Array.from(atob(s), (c) => c.charCodeAt(0));

export function encodeLive(r: LiveRecord): Record<string, unknown> {
  return { rev: r.rev, at: r.at, file: r.file, sum: r.sum, key: b64(r.session.key), salt: b64(r.session.salt), params: r.session.params, entries: r.entries };
}

const num = (x: unknown): number | null => (typeof x === 'number' && Number.isFinite(x) ? x : null);

/** The record that came from the application, checked (each entry with `clean`, the check of the vault); null when there is none or it is not one. */
export function decodeLive(raw: unknown, clean: (x: unknown) => Entry | null): LiveRecord | null {
  if (typeof raw !== 'object' || raw === null) return null;
  const o = raw as Record<string, unknown>;
  const rev = num(o.rev);
  const at = num(o.at);
  const p = o.params as Record<string, unknown> | undefined;
  if (rev === null || at === null || typeof o.key !== 'string' || typeof o.salt !== 'string' || !Array.isArray(o.entries) || !p) return null;
  const m = num(p.m);
  const t = num(p.t);
  const par = num(p.p);
  if (m === null || t === null || par === null) return null;
  let key: Uint8Array;
  let salt: Uint8Array;
  try {
    key = unb64(o.key);
    salt = unb64(o.salt);
  } catch {
    return null;
  }
  if (key.length !== 32) return null;
  const entries: Entry[] = [];
  for (const e of o.entries) {
    const c = clean(e);
    if (!c) return null;
    entries.push(c);
  }
  const params: KdfParams = { m, t, p: par };
  return { rev, at, file: typeof o.file === 'string' ? o.file : '', sum: typeof o.sum === 'string' ? o.sum : '', session: { key, salt, params }, entries };
}

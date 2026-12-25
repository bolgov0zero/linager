// What is typed or pasted into the address line of a file panel: how the line writes the folder shown, how a typed text
// becomes the path of the panel, and what is looked for while it is typed.

/**
 * How the paths of a panel are written:
 * "unix": "/" separated (a Linux or macOS server, the disk of a macOS or Linux computer);
 * "panel-win": a Windows server, "/C:/Users" in the panel (the list of drives is "/"), "C:\Users" in the line;
 * "local-win": the disk of this Windows computer, "C:\Users".
 */
export type PathStyle = 'unix' | 'panel-win' | 'local-win';

export interface Item {
  name: string;
  dir: boolean;
}

const DRIVE = /^[A-Za-z]:/;

/** The folder of a panel as the line writes it (the way it is written on that system, so it can be copied from there). */
export function shownPath(path: string, style: PathStyle): string {
  if (style !== 'panel-win') return path;
  const rest = path.replace(/^\/+/, '').replace(/\/+$/, '');
  if (!rest) return '/';
  const s = rest.replace(/\//g, '\\');
  return /^[A-Za-z]:$/.test(s) ? s + '\\' : s;
}

/** Without the spaces around and the pair of quotes that "Copy as path" of Windows (and a shell) puts around a path. */
function unquote(text: string): string {
  const s = text.trim();
  const q = s[0];
  return s.length > 1 && (q === '"' || q === "'") && s.endsWith(q) ? s.slice(1, -1).trim() : s;
}

/** The names of a path without "." and "..". */
function steps(path: string): string[] {
  const out: string[] = [];
  for (const part of path.split('/')) {
    if (!part || part === '.') continue;
    if (part === '..') out.pop();
    else out.push(part);
  }
  return out;
}

/** The path of the panel that a typed text names ('' when nothing is typed). A text that is not a whole path starts at `current`. */
export function typedPath(text: string, current: string, style: PathStyle): string {
  let s = unquote(text);
  if (!s) return '';
  if (style === 'unix') return '/' + steps(s.startsWith('/') ? s : current + '/' + s).join('/');

  s = s.replace(/\\/g, '/');
  const here = current.replace(/\\/g, '/').replace(/^\/+/, '');
  const drive = DRIVE.test(here) ? here.slice(0, 2) : '';
  if (style === 'local-win') {
    if (s.startsWith('//')) return '\\\\' + steps(s).join('\\'); // a share of another computer
    if (!DRIVE.test(s)) s = s.startsWith('/') ? drive + s : here + '/' + s;
  } else {
    s = s.replace(/^\/+(?=[A-Za-z]:)/, '');
    if (s === '/') return '/';
    if (!DRIVE.test(s)) s = s.startsWith('/') ? drive + s : here + '/' + s;
  }
  const [first = '', ...rest] = steps(s);
  const parts = DRIVE.test(first) ? [first[0].toUpperCase() + first.slice(1), ...rest] : [first, ...rest].filter(Boolean);
  if (style === 'panel-win') return '/' + parts.join('/');
  const joined = parts.join('\\');
  return /^[A-Za-z]:$/.test(joined) ? joined + '\\' : joined;
}

/** The folder a path is in and the last name of it (`name` is '' at the top). */
export function splitPath(path: string, style: PathStyle): { parent: string; name: string } {
  if (style !== 'local-win') {
    const cut = path.lastIndexOf('/');
    const name = path.slice(cut + 1);
    return { parent: name ? path.slice(0, cut) || '/' : path, name };
  }
  const trimmed = path.replace(/\\+$/, '');
  const cut = trimmed.lastIndexOf('\\');
  if (cut < 0 || (trimmed.startsWith('\\\\') && trimmed.slice(2).split('\\').length < 3)) return { parent: path, name: '' };
  const parent = trimmed.slice(0, cut);
  return { parent: /^[A-Za-z]:$/.test(parent) ? parent + '\\' : parent, name: trimmed.slice(cut + 1) };
}

export function childPath(dir: string, name: string, style: PathStyle): string {
  const sep = style === 'local-win' ? '\\' : '/';
  return dir.endsWith(sep) ? dir + name : dir + sep + name;
}

/** The names of Windows do not tell the case. */
export const sameName = (a: string, b: string, style: PathStyle): boolean => (style === 'unix' ? a === b : a.toLowerCase() === b.toLowerCase());

/** The typed text cut at its last separator: the folder written so far and the start of the next name. */
export function splitTyped(text: string, style: PathStyle): { head: string; tail: string } {
  const raw = text.trim().replace(/^["']/, '').replace(/["']$/, '');
  const cut = style === 'unix' ? raw.lastIndexOf('/') : Math.max(raw.lastIndexOf('/'), raw.lastIndexOf('\\'));
  return { head: raw.slice(0, cut + 1), tail: raw.slice(cut + 1) };
}

/** The folders that go on from what is typed: the first `limit` whose name starts with `tail`, in any case of the letters. */
export function matching(folders: string[], tail: string, limit = 8): string[] {
  const t = tail.toLowerCase();
  return folders.filter((n) => n.toLowerCase().startsWith(t)).slice(0, limit);
}

/**
 * The names of a Windows path as the disk writes them (`c:\users` is shown as `C:\Users`, and the tree finds it). A step that
 * cannot be read or is not there leaves the path as typed. A unix path is left alone: there the case is a part of the name.
 */
export async function canonical(path: string, style: PathStyle, list: (dir: string) => Promise<Item[]>): Promise<string> {
  if (style === 'unix') return path;
  const names: string[] = [];
  let at = path;
  for (;;) {
    const { parent, name } = splitPath(at, style);
    if (!name || parent === at || /^[A-Za-z]:\\?$/.test(name)) break;
    names.unshift(name);
    at = parent;
  }
  let out = at;
  for (const name of names) {
    const found = (await list(out).catch(() => [] as Item[])).find((e) => sameName(e.name, name, style));
    if (!found) return path;
    out = childPath(out, found.name, style);
  }
  return out;
}

/** What a panel does to go where the address says. */
export interface Goer {
  list: (dir: string) => Promise<Item[]>;
  /** Shows a folder without a message of its own when it cannot be read. */
  open: (dir: string) => Promise<boolean>;
  /** Marks a file of the folder shown. */
  select: (name: string) => void;
}

/** Goes to a path: a folder is opened; a file opens its folder and is marked. False: there is nothing to open. */
export async function goTyped(target: string, style: PathStyle, panel: Goer): Promise<boolean> {
  const path = await canonical(target, style, panel.list);
  if (await panel.open(path)) return true;
  const { parent, name } = splitPath(path, style);
  if (!name || parent === path) return false;
  const items = await panel.list(parent).catch(() => [] as Item[]);
  const file = items.find((e) => !e.dir && sameName(e.name, name, style));
  if (!file || !(await panel.open(parent))) return false;
  panel.select(file.name);
  return true;
}

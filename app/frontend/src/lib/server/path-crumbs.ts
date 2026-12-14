// The steps of a folder path for the path line of a file panel: what each one is called and where it leads.

export interface Crumb {
  name: string;
  path: string;
}

/** The disk of this computer. `sep` is its separator: on Windows the first step is the drive, elsewhere the root "/". */
export function localCrumbs(path: string, sep: string): Crumb[] {
  const parts = path.split(sep).filter(Boolean);
  if (sep === '\\') return parts.map((name, i) => ({ name, path: i === 0 ? name + sep : parts.slice(0, i + 1).join(sep) }));
  return [{ name: '/', path: '/' }, ...parts.map((name, i) => ({ name, path: '/' + parts.slice(0, i + 1).join('/') }))];
}

/** The path of a server (always with "/"): the steps after the root. */
export function serverCrumbs(path: string): Crumb[] {
  const parts = path.split('/').filter(Boolean);
  return parts.map((name, i) => ({ name, path: '/' + parts.slice(0, i + 1).join('/') }));
}

/**
 * The steps that fit in the address line: the last `keep` stay, the earlier ones go under "…" (a menu). With room for all of them nothing
 * is folded.
 */
export function foldCrumbs(crumbs: Crumb[], keep: number): { hidden: Crumb[]; shown: Crumb[] } {
  const n = Math.max(0, crumbs.length - Math.max(1, keep));
  return { hidden: crumbs.slice(0, n), shown: crumbs.slice(n) };
}

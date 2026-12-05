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

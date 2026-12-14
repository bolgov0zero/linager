// The order of the entries of a folder, as in the Explorer of Windows: folders stay on top, whatever the column; inside each group the
// column decides, and a second click on it turns the order round. The entries of the disk of this computer and of a server have
// different shapes, so the columns are read through `cols`.

export type SortKey = 'name' | 'date' | 'type' | 'size';
export type SortDir = 1 | -1;

export interface SortCols<T> {
  name: (e: T) => string;
  dir: (e: T) => boolean;
  mtime: (e: T) => number;
  size: (e: T) => number;
  type: (e: T) => string;
}

const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });

/** A sorted copy. Folders have no size: with the size column they stay in the order of their names. */
export function sortEntries<T>(list: readonly T[], key: SortKey, dir: SortDir, cols: SortCols<T>): T[] {
  const byName = (a: T, b: T): number => collator.compare(cols.name(a), cols.name(b));
  const by = (a: T, b: T, k: SortKey): number => {
    if (k === 'size') return cols.size(a) - cols.size(b);
    if (k === 'date') return cols.mtime(a) - cols.mtime(b);
    if (k === 'type') return collator.compare(cols.type(a), cols.type(b));
    return byName(a, b);
  };
  return list.slice().sort((a, b) => {
    const da = cols.dir(a), db = cols.dir(b);
    if (da !== db) return da ? -1 : 1;
    const k = da && key === 'size' ? 'name' : key;
    return dir * (by(a, b, k) || byName(a, b));
  });
}

/** The state of the order after a click on a column: the same column turns round, another one starts from the beginning. */
export function clickSort(now: { key: SortKey; dir: SortDir }, key: SortKey): { key: SortKey; dir: SortDir } {
  return now.key === key ? { key, dir: now.dir === 1 ? -1 : 1 } : { key, dir: 1 };
}

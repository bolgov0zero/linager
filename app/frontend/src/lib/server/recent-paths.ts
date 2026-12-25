// The paths a file panel went to lately, for the arrow of its address line. They are kept by the application, one list per
// machine; a choice has a limit there (app/internal/profiles/prefs.go), so the list is kept short.

const KEEP = 8;
const MAX_VALUE = 4000;
const MAX_KEY = 64;

export const recentKey = (machine: string): string => `fr:${machine}`.slice(0, MAX_KEY);

/** The list with `path` on top. */
export const addRecent = (list: string[], path: string): string[] => (path ? [path, ...list.filter((p) => p !== path)].slice(0, KEEP) : list);

export function readRecent(value: string | null): string[] {
  try {
    const v: unknown = JSON.parse(value ?? '[]');
    return Array.isArray(v) ? v.filter((p): p is string => typeof p === 'string').slice(0, KEEP) : [];
  } catch {
    return [];
  }
}

/** The list as it is kept: the oldest paths are dropped when it does not fit. */
export function writeRecent(list: string[]): string {
  const size = (s: string): number => new TextEncoder().encode(s).length;
  let n = list.length;
  let out = JSON.stringify(list);
  while (n > 0 && size(out) > MAX_VALUE) out = JSON.stringify(list.slice(0, --n));
  return out;
}

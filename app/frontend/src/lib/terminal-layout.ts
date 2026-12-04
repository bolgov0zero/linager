// Where the terminals of one tab stand: one fills it, two are side by side, three are two above one wide, four are a grid.
export const MAX_SHELLS = 4;

/** One shell of a terminal: which server it is on. The number names it for as long as it lives. */
export interface Shell {
  sid: number;
  serverId: string;
  name: string;
}

/** The column or the row a tile takes: the first, the second, or all of the width or height. */
export type Span = 0 | 1 | 'all';

export function tiles(n: number): { col: Span; row: Span }[] {
  if (n <= 1) return [{ col: 'all', row: 'all' }];
  if (n === 2) return [{ col: 0, row: 'all' }, { col: 1, row: 'all' }];
  if (n === 3) return [{ col: 0, row: 0 }, { col: 1, row: 0 }, { col: 'all', row: 1 }];
  return [{ col: 0, row: 0 }, { col: 1, row: 0 }, { col: 0, row: 1 }, { col: 1, row: 1 }];
}

/** The width of a divider between the tiles, in pixels. */
export const GAP = 5;

/** Start and size of a span as CSS lengths; part is what the first column or row takes (0..1). */
export function place(span: Span, part: number): { start: string; size: string } {
  const p = Math.round(part * 10000) / 100;
  const half = GAP / 2;
  if (span === 'all') return { start: '0', size: '100%' };
  if (span === 0) return { start: '0', size: `calc(${p}% - ${half}px)` };
  return { start: `calc(${p}% + ${half}px)`, size: `calc(${Math.round((100 - p) * 100) / 100}% - ${half}px)` };
}

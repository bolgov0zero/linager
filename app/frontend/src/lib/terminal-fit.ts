// The terminal draws whole rows, so a height that is not a whole number of rows leaves a strip below the last one. It shows when a
// program has a background of its own (mc, htop, tmux): the strip has the colour of the terminal, not of the program. The line
// spacing stays as it is; the size of the text moves a little (a few percent) to the one with which the rows fill the height best.

/** How far from the usual size the text may go, as a part of it. */
export const SPAN = 0.05;
/** The step of the sizes tried, in pixels. */
export const STEP = 0.1;

/** The sizes tried, the usual one first. */
export function candidates(base: number): number[] {
  const out = [base];
  const n = Math.floor((base * SPAN) / STEP + 1e-9);
  for (let i = 1; i <= n; i++) out.push(+(base - i * STEP).toFixed(2), +(base + i * STEP).toFixed(2));
  return out;
}

/**
 * The size of the text with which the whole rows leave the least of `height` over. `cellOf` is the height of a row at a size (it is
 * read from the terminal and may be the same for sizes that are close). Of equal leftovers the size nearest to the usual one wins.
 * Without a height or a measure the usual size is kept.
 */
export function pickFont(base: number, height: number, cellOf: (size: number) => number): number {
  if (!(height > 0)) return base;
  let best = base;
  let bestLeft = Infinity;
  for (const size of candidates(base)) {
    const cell = cellOf(size);
    if (!(cell > 0)) continue;
    const left = height - Math.floor(height / cell) * cell;
    if (left < bestLeft - 1e-6) {
      best = size;
      bestLeft = left;
    }
  }
  return best;
}

// The top of the scale of a chart that has no natural one (the speed of the network): a round number (1, 2 or 5 times a power of
// ten) not below the highest value, so that the marks of the scale (0, half, top) read as plain numbers.

export function niceTop(value: number): number {
  if (!(value > 0) || !Number.isFinite(value)) return 1;
  const exp = Math.pow(10, Math.floor(Math.log10(value)));
  for (const m of [1, 2, 5, 10]) if (value <= m * exp * (1 + 1e-9)) return m * exp;
  return 10 * exp;
}

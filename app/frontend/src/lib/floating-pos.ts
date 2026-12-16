// Where the panel over a full screen picture stands (the logic apart from the component, so that it can be tested without the interface).
// `x` is the middle of the panel, not its left edge: folded into the square or unfolded, its middle stays where it was.

export interface Spot {
  x: number;
  y: number;
}

/** The place nearest to `at` where a panel of w by h is wholly inside an area of areaW by areaH. */
export function keepInside(at: Spot, w: number, h: number, areaW: number, areaH: number): Spot {
  const half = w / 2;
  return {
    x: w >= areaW ? areaW / 2 : Math.min(Math.max(at.x, half), areaW - half),
    y: Math.min(Math.max(at.y, 0), Math.max(0, areaH - h)),
  };
}

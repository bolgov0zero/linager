// The limits of the width of a sidebar (the logic apart from the state, so that it can be tested without the interface).
export const SIDE_MIN = 180;
export const SIDE_MAX = 520;
export const SIDE_DEFAULT = 236;
/** The room that must stay for what is right of the sidebar. */
export const MAIN_MIN = 360;

/** The width the sidebar may have: between the least and the most, and never so wide that less than MAIN_MIN is left of `room` (when known). */
export function clampSide(w: number, room = Infinity): number {
  const max = Math.max(SIDE_MIN, Math.min(SIDE_MAX, room - MAIN_MIN));
  return Math.round(Math.min(Math.max(w, SIDE_MIN), max));
}

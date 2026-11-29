// The width of the sidebars of the Console, of the Servers and of the Web. One width for all three, so that the sidebar does not jump when
// the person goes from one section to another; it is kept between starts with the other choices (prefs).
import { getPref, setPref } from './prefs';
import { clampSide, SIDE_DEFAULT } from './side-clamp';

export { SIDE_DEFAULT, SIDE_MAX, SIDE_MIN } from './side-clamp';

const KEY = 'linager.sideWidth';

function load(): number {
  const n = Number(getPref(KEY));
  return Number.isFinite(n) && n > 0 ? clampSide(n) : SIDE_DEFAULT;
}

/** The width in force; the sidebars read `side.w`. */
export const side = $state({ w: load() });

/** Sets the width (live while dragging); `save` writes it to the choices (when the drag ends). */
export function setSideWidth(w: number, room = Infinity, save = false): void {
  side.w = clampSide(w, room);
  if (save) setPref(KEY, String(side.w));
}

export function resetSideWidth(): void {
  side.w = SIDE_DEFAULT;
  setPref(KEY, String(SIDE_DEFAULT));
}

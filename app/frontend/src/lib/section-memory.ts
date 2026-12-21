// What a button of the top bar does to the server page. The section "Servers" gives back the server that was open when
// it was left; pressed on a server page it already shows, it goes to the list. Kept while the application runs.

export interface Place {
  id: string;
  tab: string;
}

export interface Step {
  /** What to show: what is there already, the list, or a server again. */
  show: 'same' | 'list' | Place;
  /** The server to give back later. */
  left: Place | null;
}

export function onSection(was: string, next: string, open: Place | null, left: Place | null): Step {
  if (next !== 'dash') return open ? { show: 'list', left: open } : { show: 'same', left };
  if (open) return was === 'dash' ? { show: 'list', left: null } : { show: 'same', left };
  return was !== 'dash' && left ? { show: left, left } : { show: 'same', left };
}

/**
 * The server whose saved choices (folder, layout, closed folders) the list of devices reads. It is the server the window is on, not the
 * active one: a device page makes its own server active and hands the window back only a moment after it is gone, so the list that is
 * built right then would take the choices of the server of the device that was just left.
 */
export function prefServer(current: string, active: string): string {
  return current || active;
}

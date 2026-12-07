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

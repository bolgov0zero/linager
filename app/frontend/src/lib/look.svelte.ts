// What the person chose about the look beyond the theme: whether the marks of the operating systems and of the tags are shown
// beside the names of the devices. The settings are a window of their own, so the other windows hear of a change, or read the
// choice again when they come back to the front.
import { flagValue, parseFlag } from './display-pref';
import { getPref, setPref } from './prefs';

const KEYS = { osIcons: 'linager.look.osIcons', tags: 'linager.look.tags' } as const;
type Mark = keyof typeof KEYS;

export const look = $state({ osIcons: true, tags: true });

const channel = typeof BroadcastChannel === 'undefined' ? null : new BroadcastChannel('linager.look');

async function reread(): Promise<void> {
  try {
    const res = await fetch('app/prefs');
    if (!res.ok) return;
    const saved = (await res.json()) as Record<string, string>;
    look.osIcons = parseFlag(saved[KEYS.osIcons] ?? null, true);
    look.tags = parseFlag(saved[KEYS.tags] ?? null, true);
  } catch {
    // no application behind the page
  }
}

/** Called once, after the saved choices are read. */
export function initLook(): void {
  look.osIcons = parseFlag(getPref(KEYS.osIcons), true);
  look.tags = parseFlag(getPref(KEYS.tags), true);
  if (channel) channel.onmessage = (e: MessageEvent<{ mark: Mark; on: boolean }>) => (look[e.data.mark] = e.data.on === true);
  window.addEventListener('focus', () => void reread());
}

function set(mark: Mark, on: boolean): void {
  look[mark] = on;
  setPref(KEYS[mark], flagValue(on));
  channel?.postMessage({ mark, on });
}
export const setOsIcons = (on: boolean): void => set('osIcons', on);
export const setTagMarks = (on: boolean): void => set('tags', on);

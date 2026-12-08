// What the person chose about the look beyond the theme: whether the marks of the operating systems are shown. The
// settings are a window of their own, so the other windows hear of a change, or read the choice again when they come
// back to the front.
import { flagValue, parseFlag } from './display-pref';
import { getPref, setPref } from './prefs';

const KEY = 'linager.look.osIcons';

export const look = $state({ osIcons: true });

const channel = typeof BroadcastChannel === 'undefined' ? null : new BroadcastChannel('linager.look');

async function reread(): Promise<void> {
  try {
    const res = await fetch('app/prefs');
    if (res.ok) look.osIcons = parseFlag(((await res.json()) as Record<string, string>)[KEY] ?? null, true);
  } catch {
    // no application behind the page
  }
}

/** Called once, after the saved choices are read. */
export function initLook(): void {
  look.osIcons = parseFlag(getPref(KEY), true);
  if (channel) channel.onmessage = (e: MessageEvent<boolean>) => (look.osIcons = e.data === true);
  window.addEventListener('focus', () => void reread());
}

export function setOsIcons(on: boolean): void {
  look.osIcons = on;
  setPref(KEY, flagValue(on));
  channel?.postMessage(on);
}

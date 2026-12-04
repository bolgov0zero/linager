// What the terminal puts on the clipboard of this computer when the program on the server has taken the mouse (tmux, an editor, a
// full screen program), or asks for it itself with OSC 52.

/** The longest text taken from OSC 52, in bytes. */
export const OSC52_MAX = 1024 * 1024;

/**
 * The text a program on the server asks to put on the clipboard: the data of OSC 52 is "targets;base64". null: there is nothing
 * to do. A request to read the clipboard ("?") is never answered: what is on it is not the server's to know.
 */
export function osc52Text(data: string): string | null {
  const i = data.indexOf(';');
  if (i < 0) return null;
  const encoded = data.slice(i + 1);
  if (encoded === '' || encoded === '?' || encoded.length > Math.ceil(OSC52_MAX / 3) * 4) return null;
  try {
    const bytes = Uint8Array.from(atob(encoded), (c) => c.charCodeAt(0));
    return new TextDecoder().decode(bytes) || null;
  } catch {
    return null; // not base64
  }
}

/** The press begins a selection of the terminal itself although the program has the mouse: Option on a Mac, Shift elsewhere. */
export function forcesSelection(e: { button: number; altKey: boolean; shiftKey: boolean }, mac: boolean): boolean {
  return e.button === 0 && (mac ? e.altKey : e.shiftKey);
}

// A login or a password copied from the key panel goes to the clipboard of the computer, and is taken out of it again after
// SECRET_CLIP_SECONDS. The count stands in a store, so that the button that was pressed can show it, even if the panel was closed and
// opened since. A new copy starts the count again; what the person copied in the meantime from somewhere else is not wiped when the
// clipboard can be read and no longer holds this text.
import { writable } from 'svelte/store';

export const SECRET_CLIP_SECONDS = 30;

export interface SecretClip {
  /** What was copied: the id of the key and "l" (the login) or "p" (the password). */
  id: string;
  /** Seconds left before the clipboard is wiped. */
  left: number;
}

export const secretClip = writable<SecretClip | null>(null);

let timer: ReturnType<typeof setInterval> | undefined;

/** True when the clipboard should be wiped: it still holds our text, or it cannot be read (a secret is worse left than a wiped text). */
export async function mayWipe(text: string, read: (() => Promise<string>) | undefined): Promise<boolean> {
  if (!read) return true;
  try {
    return (await read()) === text;
  } catch {
    return true;
  }
}

/** Copies the text; false when the clipboard is not available. */
export async function copySecret(id: string, text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    return false;
  }
  clearInterval(timer);
  secretClip.set({ id, left: SECRET_CLIP_SECONDS });
  let left = SECRET_CLIP_SECONDS;
  timer = setInterval(() => {
    left--;
    if (left > 0) {
      secretClip.set({ id, left });
      return;
    }
    clearInterval(timer);
    secretClip.set(null);
    void (async () => {
      if (await mayWipe(text, navigator.clipboard?.readText?.bind(navigator.clipboard))) await navigator.clipboard.writeText('').catch(() => undefined);
    })();
  }, 1000);
  return true;
}

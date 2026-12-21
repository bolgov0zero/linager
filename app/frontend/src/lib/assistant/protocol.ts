/** The wire format of the Assistant socket: every binary message is one frame, a type byte and a payload. */

/** Server to browser. */
export const MSG_HELLO = 1;
export const MSG_TILES = 2;
export const MSG_STATS = 3;
export const MSG_END = 4;
export const MSG_CLIP = 5;
/** The screen of the computer is off and is being woken (`{on: true}`), or it is awake again (`{on: false}`). */
export const MSG_WAKING = 6;
/** The answer to a MSG_TYPE: `{ok: true}`, or `{ok: false, reason}` with "desktop" (the screen is not a sign-in or a UAC prompt now), "unsupported" or "failed". */
export const MSG_TYPED = 7;
/** Who else has this session open: `{others: [login, ...]}`. Made by the panel, sent on every arrival and departure. */
/** A computer of Quick Support asks its person to allow the connection ('waiting'), or was answered ('granted'). */
export const MSG_CONSENT = 9;
export const MSG_PEERS = 8;
/** The server is still there; sent to the Assistant of a Quick Support computer every few seconds. */
export const MSG_BEAT = 10;
/** What became of a message to the person at the computer: `{id, state: 'shown' | 'answered' | 'unavailable', answer?}`. */
export const MSG_REPLY = 11;
/** A picture of the VP9 stream: flags (bit 0: a key frame), width and height (16 bits each), the frame. */
export const MSG_VIDEO = 12;
/** The number of the picture just sent: `{seq}`; answered with MSG_ACK once it is shown. */
export const MSG_MARK = 13;
/** The shape of the pointer of the computer, see cursorStyle. */
export const MSG_CURSOR = 14;
/** A block of the sound of the computer (mono ADPCM, see audio.ts). An empty one says there is no sound to take (no sound card). */
export const MSG_AUDIO = 15;
/** Browser to server. */
export const MSG_INPUT = 16;
export const MSG_CLIP_SET = 18;
export const MSG_CLIP_GET = 19;
export const MSG_MONITOR = 20;
export const MSG_PAUSE = 21;
/** The pictures up to `seq` are shown; `key` asks for a whole one (the video decoder lost its place). */
export const MSG_ACK = 25;
/** Type a text on the sign-in or the UAC screen (a login or a password of a key); never logged. */
export const MSG_TYPE = 22;
/** A message to the person at the computer: `{id, kind: 'info' | 'ask', text}` (the server adds the name). */
export const MSG_MESSAGE = 24;
/** Block (`{on: true}`) or free the keyboard and the mouse of the computer itself; the state comes back in MSG_PEERS (`locked`, `locked_by`). */
export const MSG_LOCK = 26;
/** Send the sound of the computer (`{on: true}`) or stop. It is off until asked for. */
export const MSG_AUDIO_CTL = 27;

export type MessageKind = 'info' | 'ask';
/** The longest text of a message, in characters. */
export const MESSAGE_MAX = 300;
export interface Reply { id: number; state: 'shown' | 'answered' | 'unavailable'; answer?: 'ok' | 'yes' | 'no' }
/** A message; null when the text is empty, too long, has too many lines or control characters. */
export function encodeMessage(id: number, kind: MessageKind, text: string): Uint8Array<ArrayBuffer> | null {
  const v = text.replace(/\r\n/g, '\n').trim();
  // eslint-disable-next-line no-control-regex
  if (!v || [...v].length > MESSAGE_MAX || v.split('\n').length > 9 || /[\u0000-\u0009\u000b-\u001f\u007f\u202a-\u202e\u2066-\u2069]/.test(v)) return null;
  return withJson(MSG_MESSAGE, { id, kind, text: v });
}

/** The biggest text the browser sends to the clipboard of the computer (the payload of a ClipSet message). */
export const CLIP_MAX = 1024 * 1024;

/** WebSocket close code of the panel when the session is already open in another Assistant window. */
export const ASSIST_LIMIT_CODE = 4031;
/** The close code of a connection that moves to another window: a computer of Quick Support keeps what its person allowed. */
export const ASSIST_MOVED_CODE = 4032;
/** The close code of a connection given up because the server fell silent: it counts as lost, not as closed by the person. */
export const ASSIST_LOST_CODE = 4033;
/** How long a lost Assistant of a Quick Support computer has to come back without a new question, and how long a silence means lost. */
export const RESUME_MS = 10_000;
export const SILENT_MS = 9_000;

/** A monitor of the computer; the list has the primary one first. */
export interface Monitor { x: number; y: number; w: number; h: number; primary: boolean }
/** `monitors` may be missing or have one entry; `monitor` is the index of the picked one, -1 for all of them as one picture. */
export interface Hello { w: number; h: number; session: number | string; user: string; monitors?: Monitor[]; monitor?: number; /** "linux" or "mac"; empty for Windows. */ platform?: string; /** The screen can only be watched (a Mac without the Accessibility permission). */ no_input?: boolean; /** A message can be shown to the person there. */ messages?: boolean; /** The computer can send VP9. */ vp9?: boolean; /** Its wallpaper and effects can be switched off. */ effects?: boolean; /** Nothing is controlled, a click only marks a place (a phone without control). */ pointer?: boolean; /** The keyboard and the mouse of the computer itself can be blocked. */ lock?: boolean; /** The sound of the computer can be sent. */ audio?: boolean }
/** `desktop` is "default" normally, "winlogon" on the lock, sign-in or UAC screen, "screen-saver" with a screen saver. */
export interface Stats { fps: number; kbps: number; q: number; desktop?: string; codec?: 'tiles' | 'vp9' }
export interface Tile { x: number; y: number; w: number; h: number; jpeg: Uint8Array }

/** The tiles of a Tiles payload: u16 count, then x, y, w, h (u16) and the length (u32, big endian) with the JPEG bytes. Null when the payload is cut or lies about a length. */
export function parseTiles(data: Uint8Array): Tile[] | null {
  if (data.length < 2) return null;
  const view = new DataView(data.buffer, data.byteOffset, data.byteLength);
  const count = view.getUint16(0);
  const tiles: Tile[] = [];
  let at = 2;
  for (let i = 0; i < count; i++) {
    if (at + 12 > data.length) return null;
    const len = view.getUint32(at + 8);
    const start = at + 12;
    if (len > data.length - start) return null;
    tiles.push({ x: view.getUint16(at), y: view.getUint16(at + 2), w: view.getUint16(at + 4), h: view.getUint16(at + 6), jpeg: data.subarray(start, start + len) });
    at = start + len;
  }
  return tiles;
}

/** An input event as a message: the type byte, then JSON. */
export function encodeInput(event: Record<string, unknown>): Uint8Array<ArrayBuffer> {
  return withJson(MSG_INPUT, event);
}

/** True when the computer shows something other than the user's desktop (the lock or sign-in screen, a UAC prompt). */
/** The desktop a text may be typed on: the lock screen, the sign-in or a UAC prompt (the helper checks it again when it types). */
export const isSignInDesktop = (desktop: string | undefined | null): boolean => desktop === 'winlogon';

/** The longest text of one typing (a password of a key). */
export const TYPING_MAX = 512;

/** A text to type on the sign-in or UAC screen, then Tab or Enter or nothing. Null when the text is empty, too long or has control characters. */
export function encodeTyping(text: string, after: '' | 'tab' | 'enter', label: string): Uint8Array<ArrayBuffer> | null {
  // eslint-disable-next-line no-control-regex
  if (!text || [...text].length > TYPING_MAX || /[\u0000-\u001f\u007f]/.test(text)) return null;
  return withJson(MSG_TYPE, { text, after: after || undefined, label: [...label.replace(/[\u0000-\u001f\u007f]/g, ' ')].slice(0, 80).join('') });
}

export const isSecureDesktop = (desktop: string | undefined | null): boolean => !!desktop && desktop !== 'default';

/** The monitors of a Hello as a clean list: entries that are not rectangles are dropped. */
export function cleanMonitors(list: unknown): Monitor[] {
  if (!Array.isArray(list)) return [];
  const out: Monitor[] = [];
  for (const m of list) {
    if (!m || typeof m !== 'object') continue;
    const { x, y, w, h, primary } = m as Record<string, unknown>;
    if (!(Number(w) > 0) || !(Number(h) > 0)) continue;
    out.push({ x: Number(x) || 0, y: Number(y) || 0, w: Number(w), h: Number(h), primary: primary === true });
  }
  return out;
}

function withJson(type: number, value: unknown): Uint8Array<ArrayBuffer> {
  const json = new TextEncoder().encode(JSON.stringify(value));
  const out = new Uint8Array(json.length + 1);
  out[0] = type;
  out.set(json, 1);
  return out;
}

/** Picks a monitor: its index, or -1 for all of them as one picture. */
/** Stops the pictures (the tab is hidden) or lets them go on. */
export function encodePause(on: boolean): Uint8Array<ArrayBuffer> {
  return withJson(MSG_PAUSE, { on });
}

export function encodeMonitor(index: number): Uint8Array<ArrayBuffer> {
  return withJson(MSG_MONITOR, { i: Math.trunc(index) });
}

/** The text for the clipboard of the computer. Null when the message would be longer than the limit. */
export function encodeClipSet(text: string): Uint8Array<ArrayBuffer> | null {
  const out = withJson(MSG_CLIP_SET, { text });
  return out.length - 1 > CLIP_MAX ? null : out;
}

/** The request for the clipboard of the computer: the type byte alone. */
export function encodeClipGet(): Uint8Array<ArrayBuffer> {
  return new Uint8Array([MSG_CLIP_GET]);
}

/** Turns wheel deltas into whole notches, keeping the remainder so a smooth trackpad still scrolls. */
export class WheelNotches {
  private fx = 0;
  private fy = 0;

  /** deltaMode follows WheelEvent: 0 pixels (100 a notch), 1 lines (3 a notch), 2 pages (10 notches). Positive is down or right. */
  push(dx: number, dy: number, deltaMode: number): { dx: number; dy: number } {
    const unit = deltaMode === 1 ? 1 / 3 : deltaMode === 2 ? 10 : 1 / 100;
    this.fx += dx * unit;
    this.fy += dy * unit;
    const nx = clampNotch(Math.trunc(this.fx));
    const ny = clampNotch(Math.trunc(this.fy));
    this.fx -= Math.trunc(this.fx);
    this.fy -= Math.trunc(this.fy);
    return { dx: nx, dy: ny };
  }
}

const clampNotch = (n: number): number => Math.max(-10, Math.min(10, n));

/** The logins of the other operators of a Peers message: strings only, no more than eight, without control characters. */
export function cleanPeers(v: unknown): string[] {
  const list = v && typeof v === 'object' ? (v as { others?: unknown }).others : null;
  if (!Array.isArray(list)) return [];
  // eslint-disable-next-line no-control-regex
  return list.filter((x): x is string => typeof x === 'string').map((x) => x.replace(/[\u0000-\u001f\u007f]/g, ' ').trim()).filter(Boolean).slice(0, 8);
}

/** Who has blocked the keyboard and the mouse of the computer, from a Peers message: the name (or "" when it is not given), null when they are free. */
export function lockedBy(v: unknown): string | null {
  if (!v || typeof v !== 'object' || (v as { locked?: unknown }).locked !== true) return null;
  const by = (v as { locked_by?: unknown }).locked_by;
  // eslint-disable-next-line no-control-regex
  return typeof by === 'string' ? by.replace(/[\u0000-\u001f\u007f]/g, ' ').trim().slice(0, 80) : '';
}

export const encodeLock = (on: boolean): Uint8Array<ArrayBuffer> => withJson(MSG_LOCK, { on });
export const encodeAudioCtl = (on: boolean): Uint8Array<ArrayBuffer> => withJson(MSG_AUDIO_CTL, { on });

/** "anna, boris" or "anna, boris +2". */
export function peersLabel(list: readonly string[], shown = 2): string {
  const head = list.slice(0, shown).join(', ');
  return list.length > shown ? `${head} +${list.length - shown}` : head;
}

/** The head and the frame of a MSG_VIDEO payload; null when it is cut. */
export function parseVideo(data: Uint8Array): { w: number; h: number; key: boolean; frame: Uint8Array } | null {
  if (data.length <= 5) return null;
  const view = new DataView(data.buffer, data.byteOffset, data.byteLength);
  const w = view.getUint16(1);
  const h = view.getUint16(3);
  return w > 0 && h > 0 ? { w, h, key: (data[0] & 1) !== 0, frame: data.subarray(5) } : null;
}

export function encodeAck(seq: number, key = false): Uint8Array<ArrayBuffer> {
  const json = new TextEncoder().encode(JSON.stringify(key ? { seq, key } : { seq }));
  const out = new Uint8Array(json.length + 1);
  out[0] = MSG_ACK;
  out.set(json, 1);
  return out;
}

/** A pointer of the computer: `default`, or its picture (a PNG in base64) with the hot spot. */
export interface CursorShape { default?: boolean; w?: number; h?: number; x?: number; y?: number; png?: string }

/** The CSS cursor of a shape; null for the ordinary pointer. What comes from the computer is checked: it goes into a style. */
export function cursorStyle(c: CursorShape | null): string | null {
  if (!c || c.default || typeof c.png !== 'string' || c.png.length > 200_000 || !/^[A-Za-z0-9+/]+={0,2}$/.test(c.png)) return null;
  const spot = (v: unknown, side: unknown): number => Math.max(0, Math.min(Number.isInteger(v) ? (v as number) : 0, (Number.isInteger(side) ? (side as number) : 1) - 1));
  return `url("data:image/png;base64,${c.png}") ${spot(c.x, c.w)} ${spot(c.y, c.h)}, default`;
}

/** The type of the picture of a tile, told by its first bytes. */
export const tileType = (data: Uint8Array): string => (data[0] === 0x89 && data[1] === 0x50 ? 'image/png' : 'image/jpeg');

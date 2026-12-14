// The events of the server (server-sent events). A page keeps ONE connection for all its subscribers: the web view allows only six
// connections to an address, for all the windows of the application together, and a stream of events holds one for as long as it
// is open. With a stream for every part of the interface the six ran out and every other request waited.

/** What an event carries (the JSON of its data), when it carries something. */
export type LiveData = Record<string, unknown> | undefined;

interface Subscriber {
  handler: (data?: LiveData) => void;
  types: readonly string[];
}

const subscribers = new Set<Subscriber>();
let source: EventSource | null = null;
let retry: ReturnType<typeof setTimeout> | undefined;
/** The types the open connection listens to. */
let listening = new Set<string>();
/** The connection broke and has not come back yet: what was told meanwhile is lost. */
let dropped = false;

function dispatch(type: string, data?: LiveData): void {
  for (const s of [...subscribers]) if (s.types.includes(type)) s.handler(data);
}

/** The data of an event as an object (nothing when it has none, or when it is not JSON). */
function parse(ev: unknown): LiveData {
  const raw = (ev as { data?: unknown } | undefined)?.data;
  if (typeof raw !== 'string' || raw.length < 3) return undefined;
  try {
    const v: unknown = JSON.parse(raw);
    return v && typeof v === 'object' ? (v as Record<string, unknown>) : undefined;
  } catch {
    return undefined;
  }
}

function listen(types: readonly string[]): void {
  for (const type of types) {
    if (!source || listening.has(type)) continue;
    listening.add(type);
    source.addEventListener(type, (ev) => dispatch(type, parse(ev)));
  }
}

function open(): void {
  retry = undefined;
  const mine = new EventSource('api/live');
  source = mine;
  listening = new Set();
  for (const s of subscribers) listen(s.types);
  // not an event of the server: whoever must not miss a change asks again when the connection is back
  mine.onopen = () => {
    if (dropped) dispatch('reconnect');
    dropped = false;
  };
  mine.onerror = () => {
    dropped = true;
    mine.close();
    if (source !== mine) return;
    source = null;
    if (subscribers.size > 0) retry = setTimeout(open, 3000);
  };
}

/** Calls handler at every event of these types until the returned function is called. */
export function subscribeLive(handler: (data?: LiveData) => void, types: readonly string[] = ['metrics', 'status', 'dashboard']): () => void {
  const mine: Subscriber = { handler, types };
  subscribers.add(mine);
  if (source) listen(types);
  else if (retry === undefined) open();
  return () => {
    if (!subscribers.delete(mine) || subscribers.size > 0) return;
    source?.close();
    source = null;
    clearTimeout(retry);
    retry = undefined;
  };
}

/** The window is not on the screen (minimised, hidden in the tray, another Space): nobody looks at what a page shows. */
export const pageHidden = (): boolean => typeof document !== 'undefined' && document.hidden;

/**
 * setInterval for what only shows on the screen (the lists and the numbers): the tick is skipped while the window is hidden, and the
 * parts that follow "reconnect" read again when it is back. The tray of the application reads the state by itself, in Go.
 */
export function visibleInterval(handler: () => void, ms: number): ReturnType<typeof setInterval> {
  return setInterval(() => {
    if (!pageHidden()) handler();
  }, ms);
}

if (typeof document !== 'undefined') {
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) dispatch('reconnect');
  });
}

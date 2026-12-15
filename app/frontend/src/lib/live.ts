// The events of the server (server-sent events). A page keeps ONE connection for all its subscribers: the web view allows only six
// connections to an address, for all the windows of the application together, and a stream of events holds one for as long as it
// is open. With a stream for every part of the interface the six ran out and every other request waited.

import { at, getActiveServer } from './server-ctx.ts';

/** What an event carries (the JSON of its data), when it carries something. */
export type LiveData = Record<string, unknown> | undefined;

interface Subscriber {
  handler: (data?: LiveData) => void;
  types: readonly string[];
}

/** The stream of one Linager server: its subscribers and its connection ("" is the current server of the application). */
interface Hub {
  server: string;
  subscribers: Set<Subscriber>;
  source: EventSource | null;
  retry: ReturnType<typeof setTimeout> | undefined;
  /** The types the open connection listens to. */
  listening: Set<string>;
  /** The connection broke and has not come back yet: what was told meanwhile is lost. */
  dropped: boolean;
}

const hubs = new Map<string, Hub>();
const hubOf = (server: string): Hub => {
  let h = hubs.get(server);
  if (!h) {
    h = { server, subscribers: new Set(), source: null, retry: undefined, listening: new Set(), dropped: false };
    hubs.set(server, h);
  }
  return h;
};

function dispatch(h: Hub, type: string, data?: LiveData): void {
  for (const s of [...h.subscribers]) if (s.types.includes(type)) s.handler(data);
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

function listen(h: Hub, types: readonly string[]): void {
  for (const type of types) {
    if (!h.source || h.listening.has(type)) continue;
    h.listening.add(type);
    h.source.addEventListener(type, (ev) => dispatch(h, type, parse(ev)));
  }
}

function open(h: Hub): void {
  h.retry = undefined;
  const mine = new EventSource(at('api/live', h.server));
  h.source = mine;
  h.listening = new Set();
  for (const s of h.subscribers) listen(h, s.types);
  // not an event of the server: whoever must not miss a change asks again when the connection is back
  mine.onopen = () => {
    if (h.dropped) dispatch(h, 'reconnect');
    h.dropped = false;
  };
  mine.onerror = () => {
    h.dropped = true;
    mine.close();
    if (h.source !== mine) return;
    h.source = null;
    if (h.subscribers.size > 0) h.retry = setTimeout(() => open(h), 3000);
  };
}

/**
 * Calls handler at every event of these types until the returned function is called. The events are those of one Linager server: the
 * one the application is on now, or the one named (a page that follows several servers subscribes once for each).
 */
export function subscribeLive(handler: (data?: LiveData) => void, types: readonly string[] = ['metrics', 'status', 'dashboard'], server = getActiveServer()): () => void {
  const h = hubOf(server);
  const mine: Subscriber = { handler, types };
  h.subscribers.add(mine);
  if (h.source) listen(h, types);
  else if (h.retry === undefined) open(h);
  return () => {
    if (!h.subscribers.delete(mine) || h.subscribers.size > 0) return;
    h.source?.close();
    h.source = null;
    clearTimeout(h.retry);
    h.retry = undefined;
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
    if (!document.hidden) for (const h of hubs.values()) dispatch(h, 'reconnect');
  });
}

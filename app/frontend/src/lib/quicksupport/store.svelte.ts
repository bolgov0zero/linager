// The computers of Quick Support the person may reach: they are there only while their program runs, so the list is read again
// at every event of the server about them (and now and then, in case an event was lost).
import { qsApi, subscribeLive, type QSComputer } from '../api';
import { visibleInterval } from '../live';

export const qs = $state<{ computers: QSComputer[]; loaded: boolean; /** The computers the person has looked at in the Console. */ seen: string[] }>({ computers: [], loaded: false, seen: [] });

/** A computer that connected since the list of Quick Support was last on the screen: the mark blinks for it. */
export const unseenQS = (): boolean => qs.computers.some((c) => !qs.seen.includes(c.id));

/** The list is on the screen now. */
export function markQSSeen(): void {
  if (unseenQS()) qs.seen = qs.computers.map((c) => c.id);
}

export const qsComputer = (id: string): QSComputer | undefined => qs.computers.find((c) => c.id === id);

let reading = 0;
export async function loadQS(): Promise<void> {
  const mine = ++reading;
  try {
    const list = (await qsApi.computers()).computers;
    if (mine !== reading) return; // an older answer that came late
    // by the name of the computer
    qs.computers = list.sort((a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: 'base' }) || a.id.localeCompare(b.id));
    qs.loaded = true;
    // one that left and comes back is new again
    const here = qs.seen.filter((id) => list.some((c) => c.id === id));
    if (here.length !== qs.seen.length) qs.seen = here;
  } catch {
    // the list stays as it was
  }
}

let watchers = 0;
let unwatch: (() => void) | undefined;

/** Keeps the list fresh until the returned function is called. Many parts may ask: the list is watched once for all of them. */
export function watchQS(): () => void {
  if (watchers++ === 0) {
    const stop = subscribeLive(() => void loadQS(), ['quicksupport']);
    const poll = visibleInterval(() => void loadQS(), 15_000);
    unwatch = () => {
      stop();
      clearInterval(poll);
    };
  }
  void loadQS();
  let done = false;
  return () => {
    if (done) return;
    done = true;
    if (--watchers === 0) unwatch?.();
  };
}

/** The computer matches the search of the Console: its name, the person at it, the address, the file or a tag. */
export function qsMatches(c: QSComputer, q: string): boolean {
  const s = q.trim().toLowerCase();
  return !s || [c.name, c.user, c.address, c.label, ...c.tags.map((x) => x.name)].some((v) => v.toLowerCase().includes(s));
}

// The computers of Quick Support the person may reach: they are there only while their program runs, so the list is read again
// at every event of the server about them (and now and then, in case an event was lost).
import { qsApi, subscribeLive, type QSComputer } from '../api';

export const qs = $state<{ computers: QSComputer[]; loaded: boolean }>({ computers: [], loaded: false });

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
  } catch {
    // the list stays as it was
  }
}

/** Keeps the list fresh until the returned function is called. */
export function watchQS(): () => void {
  void loadQS();
  const stop = subscribeLive(() => void loadQS(), ['quicksupport']);
  const poll = setInterval(() => void loadQS(), 15_000);
  return () => {
    stop();
    clearInterval(poll);
  };
}

/** The computer matches the search of the Console: its name, the person at it, the address, the file or a tag. */
export function qsMatches(c: QSComputer, q: string): boolean {
  const s = q.trim().toLowerCase();
  return !s || [c.name, c.user, c.address, c.label, ...c.tags.map((x) => x.name)].some((v) => v.toLowerCase().includes(s));
}

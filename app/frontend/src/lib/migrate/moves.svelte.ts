// The moves of devices to another Linager server that are under way or just over, of every open server where the person
// is an administrator (docs/ru/migration.md). Each server keeps the jobs of the devices that leave it; this reads them,
// ends a move whose last word was lost, and cancels or repeats one.
import { api, forServer, type MigrationJob } from '../api';
import { cardId } from '../fleet';
import { isAdminOn } from '../me.svelte';
import { servers } from '../servers.svelte';

export interface Move extends MigrationJob {
  /** The server the device leaves (the profile) and its id in the lists. */
  sid: string;
  card: string;
}

export const moves = $state<{ list: Move[] }>({ list: [] });

export const activeMove = (m: MigrationJob): boolean => m.state !== 'done' && m.state !== 'failed' && m.state !== 'canceled';
/** A move can be stopped until the device is told to go. */
export const cancelable = (m: MigrationJob): boolean => activeMove(m) && m.state !== 'switching';

/** The profile of the server with this id (the id a server calls itself by), among the open ones. */
async function profileOf(serverId: string): Promise<string> {
  for (const s of servers.list.filter((x) => x.state === 'ok')) {
    try {
      if ((await forServer(s.id, api).serverIdentity()).id === serverId) return s.id;
    } catch {
      // a server that does not answer is not the one we can ask
    }
  }
  return '';
}

/** A device that was told to go and is silent at the source: the target knows whether it has come. */
async function finishLost(list: Move[]): Promise<void> {
  for (const m of list.filter((x) => x.state === 'switching' && !x.online)) {
    try {
      const target = await profileOf(m.target_id);
      if (!target) continue;
      if ((await forServer(target, api).incoming()).some((i) => i.pubkey === m.pubkey && i.arrived)) await forServer(m.sid, api).migrationFinish(m.id);
    } catch {
      // asked again with the next reading
    }
  }
}

export async function loadMoves(): Promise<void> {
  const next: Move[] = [];
  await Promise.all(servers.list.filter((s) => s.state === 'ok' && isAdminOn(s.id)).map(async (s) => {
    try {
      for (const j of await forServer(s.id, api).migrations()) next.push({ ...j, sid: s.id, card: cardId(s.id, j.id) });
    } catch {
      // a server without migration, or one that does not answer: it has no moves to show
      next.push(...moves.list.filter((m) => m.sid === s.id));
    }
  }));
  next.sort((a, b) => a.created_at.localeCompare(b.created_at) || a.name.localeCompare(b.name));
  moves.list = next;
  void finishLost(next);
}

/** Stops the move of a device; the target is asked to forget it, which it also does by itself in time. */
export async function cancelMove(m: Move): Promise<void> {
  await forServer(m.sid, api).migrationCancel(m.id);
  if (!activeMove(m)) return; // a finished one was only taken off the list
  try {
    const target = await profileOf(m.target_id);
    if (target) await forServer(target, api).incomingDrop([m.pubkey]);
  } catch {
    // the source does not send the device any more, so nothing comes
  }
}

/** Starts a failed or canceled move again: the target must expect the device once more. */
export async function retryMove(m: Move): Promise<void> {
  const target = await profileOf(m.target_id);
  const source = forServer(m.sid, api);
  if (target) {
    // what the target expected may be gone (canceled, a month old)
    const passport = (await source.migrationManifest([m.id])).devices[0]?.passport;
    if (passport && !(await forServer(target, api).incoming()).some((i) => i.pubkey === m.pubkey)) await forServer(target, api).incomingExpect([passport], false, null);
  }
  await source.migrationRetry(m.id);
}

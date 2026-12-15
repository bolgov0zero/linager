// The devices, the folders and the state of every Linager server that is open, in one place for the Devices and the Console.
// Each server is read with its own sign-in (`forServer`); a server that does not answer, or needs a sign-in, leaves the list and says so in
// `servers` (its state), and the others go on. The ids are made unique across the servers by fleet.ts.
import { untrack } from 'svelte';
import { api, forServer, subscribeLive, type Group, type HealthIssue, type ServerCard, type TagItem } from './api';
import { applyMetrics } from './live-cards';
import { cardId, mapNum, plainNum, splitId } from './fleet';
import { servers, setServerState, stateOfError } from './servers.svelte';

/** A device with its server: `id` is the id of the lists, `dev` the id on its server, `sid` the profile of the server. */
export interface FleetCard extends ServerCard {
  sid: string;
  dev: string;
}
export interface FleetGroup extends Group {
  sid: string;
  /** The number of the folder on its server. */
  n: number;
}
export interface FleetHealth {
  level: 'warn' | 'crit';
  issues: HealthIssue[];
}

export const fleet = $state<{ cards: FleetCard[]; groups: FleetGroup[]; health: Record<string, FleetHealth | null>; loaded: boolean; failed: boolean }>({
  cards: [],
  groups: [],
  health: {},
  loaded: false,
  failed: false,
});

/** The servers whose devices are listed: open, and signed in. */
export const listedServers = (): string[] => servers.list.filter((s) => s.open && s.state === 'ok').map((s) => s.id);

const tagOf = (sid: string, x: TagItem): TagItem => ({ ...x, id: mapNum(sid, x.id) });

/** Reads one server and puts its devices and folders in place of the old ones. */
export async function loadServer(sid: string): Promise<void> {
  try {
    const a = forServer(sid, api);
    const [d, g] = await Promise.all([a.dashboard(), a.groups()]);
    const cards: FleetCard[] = d.items.map((c) => ({
      ...c,
      id: cardId(sid, c.id),
      sid,
      dev: c.id,
      group_id: c.group_id === null ? null : mapNum(sid, c.group_id),
      tag_items: c.tag_items?.map((x) => tagOf(sid, x)),
    }));
    const groups: FleetGroup[] = g.map((x) => ({ ...x, sid, n: x.id, id: mapNum(sid, x.id), parent_id: x.parent_id === null ? null : mapNum(sid, x.parent_id) }));
    fleet.cards = [...fleet.cards.filter((c) => c.sid !== sid), ...cards];
    fleet.groups = [...fleet.groups.filter((x) => x.sid !== sid), ...groups];
    fleet.health[sid] = d.server_health ?? null;
  } catch (e) {
    // a server that is gone leaves the list; the menu of the servers says why
    fleet.cards = fleet.cards.filter((c) => c.sid !== sid);
    fleet.groups = fleet.groups.filter((x) => x.sid !== sid);
    delete fleet.health[sid];
    setServerState(sid, stateOfError(e));
  }
}

/** Reads every listed server (and forgets the devices of the ones that are not listed any more). */
export async function loadFleet(): Promise<void> {
  const ids = listedServers();
  fleet.cards = fleet.cards.filter((c) => ids.includes(c.sid));
  fleet.groups = fleet.groups.filter((x) => ids.includes(x.sid));
  await Promise.allSettled(ids.map(loadServer));
  fleet.failed = ids.length > 0 && fleet.cards.length === 0 && listedServers().length === 0;
  fleet.loaded = true;
}

/** The measurement of an event goes into the card of its device (the events name the device by its id on its server). */
const takeMetrics = (sid: string, data: Record<string, unknown> | undefined): boolean =>
  typeof data?.server_id === 'string' && applyMetrics(fleet.cards, { ...data, server_id: cardId(sid, data.server_id) });

let users = 0;
let stopAll: (() => void) | null = null;

/**
 * Keeps the fleet up to date while a page needs it: reads it, follows the streams of the servers, and reads again when the servers that
 * are listed change. Several pages may ask; the work is done once. Returns the way to let it go.
 */
export function useFleet(): () => void {
  users++;
  if (users === 1) {
    const stops = new Map<string, () => void>();
    const timers = new Map<string, ReturnType<typeof setTimeout>>();
    const root = $effect.root(() => {
      $effect(() => {
        const ids = listedServers();
        // a stream for each server that is listed, and none for the others
        for (const [sid, stop] of stops) if (!ids.includes(sid)) { stop(); stops.delete(sid); }
        for (const sid of ids) {
          if (stops.has(sid)) continue;
          stops.set(sid, subscribeLive((data) => {
            if (data?.sample !== undefined && takeMetrics(sid, data)) return;
            // the stream says that something changed: the server is read again (at most once a second)
            if (!timers.has(sid)) timers.set(sid, setTimeout(() => { timers.delete(sid); void loadServer(sid); }, 1000));
          }, ['metrics', 'status', 'dashboard', 'reconnect'], sid));
        }
        untrack(() => void loadFleet());
      });
    });
    stopAll = () => {
      root();
      for (const stop of stops.values()) stop();
      for (const t of timers.values()) clearTimeout(t);
    };
  }
  return () => {
    users--;
    if (users === 0) {
      stopAll?.();
      stopAll = null;
    }
  };
}

/** The plain id of a card's device and its server, to call the server. */
export const callOf = (c: { id: string }): { server: string; id: string } => splitId(c.id);
export { plainNum };

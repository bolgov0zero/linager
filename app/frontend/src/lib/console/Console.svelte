<script lang="ts">
  import { onMount, tick, untrack } from 'svelte';
  import SideGrip from '../SideGrip.svelte';
  import { side } from '../side-width.svelte';
  import { api, forServer, subscribeLive, type ServerCard, type TagItem } from '../api';
  import { visibleInterval } from '../live';
  import { cardId, splitId } from '../fleet';
  import { fleet, listedServers, useFleet, type FleetCard } from '../fleet.svelte';
  import { serverTitle, servers as sv, type ServerState } from '../servers.svelte';
  import { confirmAsk } from '../dialogs.svelte';
  import { errorText } from '../errors';
  import { buildTree, chainOf, type FolderNode } from '../folders';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { native } from '../native';
  import { canAssistantFor, canManage, hasDevices, hasModuleFor, isAdminOn } from '../me.svelte';
  import { nav, openServer, route as page } from '../route.svelte';
  import SearchField from '../SearchField.svelte';
  import TagBadges from '../TagBadges.svelte';
  import AssistantPane from '../assistant/AssistantPane.svelte';
  import DesktopPane from '../desktop/DesktopPane.svelte';
  import { assistantOffered, isMacOs, isWindows, levelOf } from '../status';
  import OsIcon from '../OsIcon.svelte';
  import { OS_GLYPHS } from '../os-glyphs';
  import { tagColor } from '../tag-colors';
  import { letterOf } from '../tag-badges';
  import { activeCount, countOf, emptyFilter, osOf, passes, passesQS, pruneTags, toggled, type ConFilter, type FilterOs, type FilterStatus, type Subject } from './filter';
  import Terminal from '../Terminal.svelte';
  import { MAX_SHELLS, type Shell } from '../terminal-layout';
  import { activate, adoptServerOnTabs, broadcasting, closeShell, closeTab, con, dropGoneQS, duplicateTab, favKey, holds, mergeTabs, moveTab, setBroadcast, setRatio, splitApart, swapShells, openQSTab, openTab, openWebTab, openWebTabAt, setFilter, setMode, syncNames, syncWeb, toggleGroup, type ConMode, type ConTab, type RailMode, type TabMode } from './store.svelte';
  import { showToast } from '../toast';
  import { dropWeb, loadWeb, putWeb, resource, web, webOf, type WebRes } from '../web/store.svelte';
  import { canOpen, levelOf as webLevel, matches as webMatches } from '../web/web';
  import WebForm from '../web/WebForm.svelte';
  import WebPane from '../web/WebPane.svelte';
  import TcpPane from '../web/TcpPane.svelte';
  import { tcpLive } from '../web/tcp-live.svelte';
  import { sortable } from '../sortable';
  import { markQSSeen, qs, qsMatches, unseenQS, watchQS } from '../quicksupport/store.svelte';
  import QSRow from '../quicksupport/QSRow.svelte';

  let { nativeWindows, onserver }: {
    nativeWindows: boolean;
    /** The action of a server that is not signed in: sign in, retry, check its certificate. */
    onserver?: (sid: string, state: ServerState) => void;
  } = $props();

  // the devices and folders of every Linager server that is open (fleet.svelte.ts); one server looks as it always did
  const cards = $derived(fleet.cards);
  const groups = $derived(fleet.groups);
  const many = $derived(sv.list.length > 1);
  const anyAdmin = $derived(sv.list.some((s) => s.state === 'ok' && isAdminOn(s.id)));
  // the records the user marked (a server in a mode), kept on the server: every client of the user shows the same ones
  let favs = $state<Set<string>>(new Set());
  let tip = $state<{ x: number; y: number; mode: RailMode } | null>(null);
  const loaded = $derived(fleet.loaded);
  const failed = $derived(fleet.failed);
  let q = $state('');
  let filtersOpen = $state(false);
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  // a session is built when its tab is first on the screen, and then kept alive (a restored tab does not connect by itself)
  let visited = $state<Record<number, boolean>>({});
  // the panes that can take the keys: the shell of a terminal, the remote screen, the page of a web resource
  let termRef = $state<{ focus: () => void } | undefined>();
  const panes: Record<number, { focus: () => void } | null | undefined> = {};
  let strip = $state<HTMLDivElement | null>(null);
  let overflow = $state(false);

  const MODES: { id: ConMode; icon: string; ready: boolean }[] = [
    { id: 'term', icon: 'terminal', ready: true },
    { id: 'rdp', icon: 'monitor', ready: true },
    { id: 'asst', icon: 'life-buoy', ready: true },
  ];

  // the rail: the favourites, the modes of connection (a record of the list opens in one of them) and the web resources
  const RAIL: { id: RailMode; icon: string; ready: boolean }[] = [
    { id: 'fav', icon: 'star', ready: true },
    { id: 'term', icon: 'terminal', ready: true },
    { id: 'rdp', icon: 'monitor', ready: true },
    { id: 'asst', icon: 'life-buoy', ready: true },
    { id: 'web', icon: 'waypoints', ready: true },
  ];

  /** The server has the mode: a terminal everywhere, the remote desktop on Windows, the Assistant on Windows. */
  function has(c: ServerCard, mode: ConMode): boolean {
    const sid = (c as FleetCard).sid;
    if (mode === 'term') return hasModuleFor(sid, 'terminal');
    if (mode === 'asst') return canAssistantFor(sid) && assistantOffered(c.os, c.sample);
    return hasModuleFor(sid, 'desktop') && isWindows(c.os) && c.sample?.desktop_off !== true;
  }
  // the servers that have a session open (not a web resource, not Quick Support), and the mode the mark of the row takes its colour
  // from: the session that is on the screen, else the first one
  const openMap = $derived.by(() => {
    const m = new Map<string, ConMode>();
    const own = con.tabs.filter((x) => x.mode !== 'web' && !x.qs);
    for (const x of own) if (x.id === con.active) m.set(x.serverId, x.mode as ConMode);
    for (const x of own) if (!m.has(x.serverId)) m.set(x.serverId, x.mode as ConMode);
    return m;
  });
  const webOpen = $derived(new Set(con.tabs.filter((x) => x.mode === 'web' && x.resId !== undefined).map((x) => x.resId)));
  const qsOpen = $derived(new Set(con.tabs.filter((x) => x.qs).map((x) => x.serverId)));
  const subjectOf = (c: ServerCard): Subject => ({ os: osOf(isWindows(c.os), isMacOs(c.os)), online: c.online, tags: (c.tag_items ?? []).map((x) => x.id), open: openMap.has(c.id) });
  const subjects = $derived(cards.map(subjectOf));
  // the tags of the servers that are listed (what the person may see), the commonest first
  const tagList = $derived.by(() => {
    const known = new Map<number, TagItem>();
    for (const c of cards) for (const x of c.tag_items ?? []) known.set(x.id, x);
    return [...known.values()].sort((x, y) => countOf(emptyFilter(), subjects, 'tags', y.id) - countOf(emptyFilter(), subjects, 'tags', x.id) || x.name.localeCompare(y.name));
  });
  // a tag that was deleted since the choice was kept does not hide the list
  const flt = $derived(loaded ? pruneTags(con.filter, new Set(tagList.map((x) => x.id))) : con.filter);
  const textMatch = (c: ServerCard): boolean => !q.trim() || `${c.name} ${c.address}`.toLowerCase().includes(q.trim().toLowerCase());
  const shownCards = $derived(cards.filter((c) => passes(flt, subjectOf(c)) && textMatch(c)));

  /** The records of a rail mode: the servers that have the mode; in the favourites, the marked ones of every mode. */
  type Rec = { card: ServerCard; mode: ConMode };
  function recsOf(rail: RailMode): Rec[] {
    if (rail === 'web') return [];
    const modes: ConMode[] = rail === 'fav' ? ['term', 'rdp', 'asst'] : [rail];
    const out: Rec[] = [];
    for (const card of shownCards) for (const mode of modes) if (has(card, mode) && (rail !== 'fav' || favs.has(favKey(card.id, mode)))) out.push({ card, mode });
    return out;
  }
  /** The web resources of a rail mode: all of them in the mode "Web", the marked ones in the favourites. */
  const webShown = $derived(web.list.filter((r) => webMatches(r, q)));
  const webRecs = (rail: RailMode): WebRes[] => (rail === 'web' ? webShown : rail === 'fav' ? webShown.filter((r) => r.favorite) : []);
  // the computers of Quick Support stand on top of the mode "Assistant" and of the favourites (all that are connected, nothing to
  // mark: a program started again is another computer); they are Windows, and connected as long as they are listed
  const qsShown = $derived(qs.computers.filter((c) => qsMatches(c, q) && passesQS(flt, !c.os.startsWith('Android'), qsOpen.has(c.id))));
  const counts = $derived(Object.fromEntries(RAIL.map((m) => [m.id, recsOf(m.id).length + webRecs(m.id).length + (m.id === 'asst' || m.id === 'fav' ? qsShown.length : 0)])) as Record<RailMode, number>);
  const qsOnTop = $derived(con.mode === 'asst' || con.mode === 'fav' ? qsShown : []);
  // the sidebar is the tree of the folders: a folder shows how many servers are under it (the subfolders included) and folds
  // as a whole; a folder with nothing to show under it is left out
  type Entry =
    | { k: 'f'; key: string; name: string; depth: number; count: number }
    | { k: 'u'; key: string; name: string; depth: number; count: number }
    | { k: 's'; key: string; card: ServerCard; mode: ConMode; depth: number }
    | { k: 'w'; key: string; res: WebRes; depth: number }
    /** A Linager server (several are open): its node, with its state when it is not signed in. */
    | { k: 'v'; key: string; sid: string; title: string; state: ServerState; count: number };
  const entries = $derived.by(() => {
    const visible = recsOf(con.mode);
    const wv = webRecs(con.mode);
    const out: Entry[] = [];
    /** The tree of one server (`sid` undefined: the only one), its devices standing `base` levels in. */
    const tree = (sid: string | undefined, base: number): void => {
      const gs = groups.filter((g) => !sid || g.sid === sid);
      const vs = visible.filter((r) => !sid || (r.card as FleetCard).sid === sid);
      const ws = wv.filter((r) => !sid || r.sid === sid);
      const knownIds = new Set(gs.map((g) => g.id));
      const under = new Map<number, number>();
      for (const r of vs) for (const id of chainOf(gs, r.card.group_id)) under.set(id, (under.get(id) ?? 0) + 1);
      for (const r of ws) for (const id of chainOf(gs, r.group_id)) under.set(id, (under.get(id) ?? 0) + 1);
      const walk = (nodes: FolderNode[]): void => {
        for (const n of nodes) {
          const total = under.get(n.id) ?? 0;
          if (total === 0) continue;
          const key = String(n.id);
          out.push({ k: 'f', key, name: n.name, depth: n.depth + base, count: total });
          if (!con.collapsed[key]) {
            walk(n.children);
            for (const r of vs) if (r.card.group_id === n.id) out.push({ k: 's', key: favKey(r.card.id, r.mode), card: r.card, mode: r.mode, depth: n.depth + base + 1 });
            for (const r of ws) if (r.group_id === n.id) out.push({ k: 'w', key: 'w' + r.id, res: r, depth: n.depth + base + 1 });
          }
        }
      };
      walk(buildTree(gs));
      const free = vs.filter((r) => r.card.group_id === null);
      const wfree = ws.filter((r) => r.group_id === null || !knownIds.has(r.group_id));
      if (free.length + wfree.length > 0) {
        // a server without folders has no header "no folder": its devices stand right under its node
        const head = !sid || gs.length > 0;
        const nk = sid ? `none:${sid}` : 'none';
        if (head) out.push({ k: 'u', key: nk, name: t('pult.noGroup'), depth: base, count: free.length + wfree.length });
        if (!head || !con.collapsed[nk]) {
          for (const r of free) out.push({ k: 's', key: favKey(r.card.id, r.mode), card: r.card, mode: r.mode, depth: head ? base + 1 : base });
          for (const r of wfree) out.push({ k: 'w', key: 'w' + r.id, res: r, depth: head ? base + 1 : base });
        }
      }
    };
    if (!many) {
      tree(undefined, 0);
      return out;
    }
    for (const h of sv.list) {
      const mine = visible.filter((r) => (r.card as FleetCard).sid === h.id).length + wv.filter((r) => r.sid === h.id).length;
      // a server with nothing to show for what is asked (a filter, another mode) is left out; one that is not signed in stays, with its state
      if (h.state === 'ok' && mine === 0 && (q.trim() !== '' || activeCount(flt) > 0)) continue;
      out.push({ k: 'v', key: `srv:${h.id}`, sid: h.id, title: h.title, state: h.state, count: mine });
      if (h.state === 'ok' && !con.collapsed[`srv:${h.id}`]) tree(h.id, 1);
    }
    return out;
  });
  const filterCount = $derived(activeCount(flt));
  // the numbers beside the choices of the panel: with the choice on, the other choices as they are, and the search
  const facetSubjects = $derived(cards.filter(textMatch).map(subjectOf));
  const facet = (g: 'os' | 'status' | 'tags' | 'open', v?: string | number): number => countOf(flt, facetSubjects, g, v);
  const osChoices = $derived<FilterOs[]>(['linux', 'windows', ...(cards.some((c) => isMacOs(c.os)) || flt.os.includes('macos') ? (['macos'] as FilterOs[]) : [])]);
  const OS_GLYPH: Record<FilterOs, 'linux' | 'windows' | 'mac'> = { linux: 'linux', windows: 'windows', macos: 'mac' };
  const setList = (key: 'os' | 'status' | 'tags', v: FilterOs | FilterStatus | number): void => setFilter({ [key]: toggled(flt[key] as (FilterOs | FilterStatus | number)[], v) } as Partial<ConFilter>);
  const byId = $derived(new Map(cards.map((c) => [c.id, c])));

  /** The records the person marked, of every server (a server keeps its own). */
  async function loadFavs(): Promise<void> {
    const next = new Set<string>();
    await Promise.all(listedServers().map(async (sid) => {
      try {
        for (const x of await forServer(sid, api).favorites()) next.add(favKey(cardId(sid, x.server_id), x.mode));
      } catch {
        // a server that does not answer has no marks in the list for now
      }
    }));
    favs = next;
  }
  onMount(() => {
    const stopFleet = useFleet();
    void loadWeb();
    const stopQS = watchQS();
    const poll = visibleInterval(() => {
      void loadFavs();
      void loadWeb();
    }, 60_000);
    return () => {
      stopFleet();
      stopQS();
      clearInterval(poll);
    };
  });
  // the marks and the resources are read again when the servers that are listed change; a resource given or taken away shows at once
  // (the stream of each server says so), not at the next poll
  $effect(() => {
    const ids = listedServers();
    void loadFavs();
    void loadWeb();
    const stops = ids.flatMap((sid) => [
      subscribeLive(() => { void loadFavs(); void loadWeb(); }, ['access', 'reconnect'], sid),
      // a resource was added, changed (its operators too) or deleted by somebody
      subscribeLive(() => void loadWeb(), ['web'], sid),
    ]);
    return () => stops.forEach((stop) => stop());
  });
  // the names of the tabs follow the names of the devices
  $effect(() => {
    if (loaded && !failed) syncNames(new Map(cards.map((c) => [c.id, c.name])));
  });
  // tabs kept before the application knew several servers are of the server it was on
  $effect(() => {
    if (loaded && sv.current) untrack(() => adoptServerOnTabs(sv.current));
  });

  // a resource was renamed or removed: its tab follows (only once the list is really there)
  $effect(() => {
    if (web.loaded && !web.failed) syncWeb(web.list);
  });
  // the mark of Quick Support blinks until the person has had the mode "Assistant" on the screen
  $effect(() => {
    if ((con.mode === 'asst' || con.mode === 'fav') && nav.section === 'console' && page.page !== 'server') markQSSeen();
  });
  // a computer of Quick Support whose program was closed leaves: its tab goes with it
  $effect(() => {
    if (!qs.loaded) return;
    const connected = new Set(qs.computers.map((c) => c.id));
    untrack(() => {
      for (const name of dropGoneQS(connected)) showToast(t('qs.gone', { name }));
    });
  });
  // the tab on the screen is built
  $effect(() => {
    if (con.active) visited[con.active] = true;
  });
  // a tab that comes to the screen has the keyboard at once, whatever its kind of connection
  $effect(() => {
    const id = con.active;
    if (!id || nav.section !== 'console' || page.page === 'server') return;
    void tick().then(() =>
      setTimeout(() => {
        const tab = untrack(() => con.tabs.find((x) => x.id === id));
        if (!tab || untrack(() => con.active) !== id) return;
        (tab.mode === 'term' ? termRef : panes[id])?.focus();
      }, 0),
    );
  });

  function measure(): void {
    overflow = !!strip && strip.scrollWidth > strip.clientWidth + 1;
  }
  $effect(() => {
    void con.tabs.length;
    void tick().then(measure);
  });
  $effect(() => {
    // the active tab stays in view
    const id = con.active;
    void tick().then(() => strip?.querySelector<HTMLElement>(`[data-tab="${id}"]`)?.scrollIntoView({ block: 'nearest', inline: 'nearest' }));
  });

  // A mode with nothing to list is not offered: no device that opens that way (none at all, or no right to it), no resource. The
  // favourites stay. Until the lists are read, or when they could not be, every mode stays, so that nothing jumps.
  const known = $derived(loaded && !failed && web.loaded && qs.loaded);
  const filled = (m: RailMode): boolean => m === 'fav' || (m === 'web' ? web.failed || web.list.length > 0 : cards.some((c) => has(c, m)) || (m === 'asst' && qs.computers.length > 0));
  const rail = $derived(known ? RAIL.filter((m) => filled(m.id)) : RAIL);
  $effect(() => {
    if (rail.some((m) => m.id === con.mode)) return;
    untrack(() => setMode(rail.find((m) => m.id !== 'fav')?.id ?? 'fav'));
  });

  const modeLabel = (m: RailMode): string => t(`pult.mode.${m}`);
  const open = (c: ServerCard, mode: ConMode): void => openTab(c.id, c.name, mode);
  function showTip(mode: RailMode, el: HTMLElement): void {
    const r = el.getBoundingClientRect();
    tip = { x: r.right + 8, y: r.top + r.height / 2, mode };
  }
  /** Marks or unmarks a record; the list changes at once and goes back if the server did not take it. */
  async function toggleFav(serverId: string, mode: ConMode): Promise<void> {
    const k = favKey(serverId, mode);
    const on = !favs.has(k);
    const next = new Set(favs);
    if (on) next.add(k);
    else next.delete(k);
    favs = next;
    try {
      const at = splitId(serverId);
      await forServer(at.server, api).setFavorite(at.id, mode, on);
    } catch {
      void loadFavs();
    }
  }
  function rowMenu(c: ServerCard, mode: ConMode, ev: MouseEvent): void {
    ev.preventDefault();
    menu = { x: ev.clientX, y: ev.clientY, items: [
      { key: 'fav', label: t('pult.favorite'), icon: 'star', selected: favs.has(favKey(c.id, mode)), onselect: () => void toggleFav(c.id, mode) },
      ...(mode === 'asst' && hasModuleFor((c as FleetCard).sid, 'assistant') && hasModuleFor((c as FleetCard).sid, 'assistant_view') ? [{ key: 'watch', label: t('dash.menu.asstWatch'), icon: 'eye', disabled: !c.online, onselect: () => openTab(c.id, c.name, 'asst', true) }] : []),
      ...(hasModuleFor((c as FleetCard).sid, 'files') ? [{ key: 'files', label: t('pult.files'), icon: 'folder', separated: true, disabled: !c.online, onselect: () => void native.openWindow('files', c.id, c.name, nativeWindows) }] : []),
      ...(canManage() ? [{ key: 'mgr', label: t('term.manager'), icon: 'activity', separated: !hasModuleFor((c as FleetCard).sid, 'files'), disabled: !c.online, onselect: () => void native.openWindow('manager', c.id, c.name, nativeWindows) }] : []),
      ...(hasDevices() ? [{ key: 'page', label: t('pult.page'), icon: 'computer', separated: true, onselect: () => openServer(c.id) }] : []),
    ] };
  }
  /** The session moves to a window of its own: one session can be open in one place only, so its tab closes. */
  function inWindow(tab: ConTab, kind: 'terminal' | 'rdp' | 'asst'): void {
    closeTab(tab.id);
    void native.openWindow(kind, tab.serverId, tab.name, nativeWindows);
  }
  /** A tile moves to a window of its own. A terminal gets a new window every time: a server may have several, and raising an
   *  open one would lose this one. */
  function shellInWindow(tab: ConTab, sid: number, user: string): void {
    const shell = tab.shells?.find((x) => x.sid === sid);
    if (!shell) return;
    closeShell(tab.id, sid);
    void native.openWindow('terminal', shell.serverId, shell.name, nativeWindows, user, true);
  }
  /** The name on a tab: the later terminals of a server are numbered, a tab of several tiles says how many more it has. */
  function labelOf(tab: ConTab): string {
    const name = tab.name;
    if (tab.mode !== 'term') return name;
    if ((tab.shells?.length ?? 1) > 1) return `${name} +${tab.shells!.length - 1}`;
    const n = con.tabs.filter((x) => x.mode === 'term' && x.serverId === tab.serverId && (x.shells?.length ?? 1) === 1 && x.id < tab.id).length;
    return n > 0 ? `${name} (${n + 1})` : name;
  }
  // with several Linager servers the hint of a tab says which one the device is on; the tab itself has the name of the device only
  const whereOf = (tab: ConTab): string => (many && !tab.qs ? serverMark(tab.serverId) : '');
  /** The name of the Linager server of a device of the lists ("" for a plain id). */
  const serverMark = (cid: string): string => {
    const sid = splitId(cid).server;
    const e = sv.list.find((x) => x.id === sid);
    return e ? serverTitle(e) : '';
  };
  function tabMenu(tab: ConTab, ev: MouseEvent): void {
    ev.preventDefault();
    if (tab.mode !== 'term') return;
    menu = { x: ev.clientX, y: ev.clientY, items: [
      { key: 'dup', label: t('pult.dup'), icon: 'copy', onselect: () => duplicateTab(tab.id, activeShell[tab.id]) },
      ...((tab.shells?.length ?? 1) > 1 ? [{ key: 'apart', label: t('pult.apart'), icon: 'layout-grid', onselect: () => splitApart(tab.id) }] : []),
    ] };
  }
  // a tab dropped on the middle of another one joins it
  const canJoin = (from: number, onto: number): boolean => con.tabs[from]?.mode === 'term' && con.tabs[onto]?.mode === 'term';
  function join(from: number, onto: number): void {
    const a = con.tabs[from];
    const b = con.tabs[onto];
    if (a && b && !mergeTabs(a.id, b.id)) showToast(t('term.tooManyTiles', { n: MAX_SHELLS }));
  }

  // ---- the terminals: all of them stand side by side in one place, so that a shell moves between tabs without restarting ----
  const termTab = $derived(con.tabs.find((x) => x.id === con.active && x.mode === 'term'));
  // a shell is built when it is first on the screen, and then kept alive (a restored tab does not connect by itself)
  let built = $state<Record<number, boolean>>({});
  $effect(() => {
    for (const shell of termTab?.shells ?? []) built[shell.sid] = true;
  });
  const alive = $derived<Shell[]>(con.tabs.flatMap((x) => x.shells ?? []).filter((x) => built[x.sid]));
  /** The active tile of every tab (what "Duplicate" takes). */
  const activeShell: Record<number, number> = {};
  // The panes keep one order, whatever the order of the tabs: moving a pane in the page would restart a session (a custom element of
  // the remote desktop is closed when it leaves the page).
  const panels = $derived([...con.tabs].sort((a, b) => a.id - b.id));
  const tabIcon = (m: ConMode): string => MODES.find((x) => x.id === m)!.icon;
  const iconOfTab = (tab: { mode: TabMode; icon?: string; watch?: boolean; tcp?: boolean }): string => (tab.mode === 'web' ? (tab.icon ?? (tab.tcp ? 'cable' : 'globe')) : tab.watch ? 'eye' : tabIcon(tab.mode));

  // ---- the web resources ----
  let webForm = $state<WebRes | null>(null);
  const openRes = (r: WebRes): void => openWebTab(r.id, r.name, r.server_id, r.icon, r.kind === 'tcp');
  /** Closing a tunnel that has connections cuts them: it is asked first. */
  async function askClose(tab: ConTab): Promise<void> {
    const n = tab.tcp ? (tcpLive[tab.id] ?? 0) : 0;
    if (n > 0 && !(await confirmAsk({ title: t('tcp.close.title'), text: t('tcp.close.text', { n }), ok: t('tcp.close'), danger: true }))) return;
    delete tcpLive[tab.id];
    closeTab(tab.id);
  }
  /** Marks or unmarks a resource; the list changes at once and goes back if the server did not take it. */
  async function toggleWebFav(r: WebRes): Promise<void> {
    putWeb({ ...r, favorite: !r.favorite });
    try {
      await forServer(r.sid, api).webFavorite(r.rid, !r.favorite);
    } catch {
      void loadWeb();
    }
  }
  async function removeRes(r: WebRes): Promise<void> {
    if (!(await confirmAsk({ title: t('web.del.title', { name: r.name }), text: t('web.del.text'), ok: t('web.delete'), danger: true }))) return;
    try {
      await forServer(r.sid, api).webDelete(r.rid);
      dropWeb(r.id);
      showToast(t('web.deleted', { name: r.name }));
    } catch (e) {
      showToast(errorText(e));
    }
  }
  function webMenu(r: WebRes, ev: MouseEvent): void {
    ev.preventDefault();
    const items: CtxItem[] = [
      { key: 'fav', label: t('pult.favorite'), icon: 'star', selected: r.favorite, onselect: () => void toggleWebFav(r) },
      { key: 'check', label: t('web.check.one'), icon: 'refresh-cw', separated: true, disabled: !canOpen(r), onselect: () => void forServer(r.sid, api).webCheckOne(r.rid).then((x) => putWeb(webOf(r.sid, x))).catch(() => undefined) },
    ];
    if (isAdminOn(r.sid)) {
      items.push({ key: 'edit', label: t('web.edit'), icon: 'pencil', separated: true, onselect: () => (webForm = r) });
      items.push({ key: 'del', label: t('web.delete'), icon: 'trash-2', danger: true, separated: true, onselect: () => void removeRes(r) });
    }
    menu = { x: ev.clientX, y: ev.clientY, items };
  }
</script>

<div class="con">
  <nav class="con-rail" aria-label={t('pult.modes')}>
    {#each rail as m, i (m.id)}
      {#if i === 1}<hr />{/if}
      {@const marked = m.id === 'asst' && qs.computers.length > 0}
      <button type="button" data-mode={m.id} aria-pressed={con.mode === m.id} aria-disabled={!m.ready} class:soon={!m.ready} class:qs-pulse={marked && con.mode !== 'asst' && unseenQS()} aria-label={marked ? `${modeLabel(m.id)}, Quick Support` : modeLabel(m.id)} onclick={() => m.ready && setMode(m.id)} onmouseenter={(ev) => showTip(m.id, ev.currentTarget)} onmouseleave={() => (tip = null)} onfocus={(ev) => showTip(m.id, ev.currentTarget)} onblur={() => (tip = null)}>
        <Icon name={m.icon} size={17} />
        {#if marked}<span class="qs-badge" aria-hidden="true">QS</span>{/if}
      </button>
    {/each}
  </nav>
  <aside class="con-side" style:width="{side.w}px">
    <div class="con-head" data-mode={con.mode}><Icon name={RAIL.find((m) => m.id === con.mode)!.icon} size={14} />{modeLabel(con.mode)}</div>
    <div class="con-search"><SearchField placeholder={t('pult.search')} bind:value={q} /></div>
    <div class="con-list">
      {#if !loaded}<p class="dim pad">{t('dash.loading')}</p>
      {:else if failed && cards.length === 0}<p class="dim pad">{t('pult.loadFailed')}</p>
      {:else if entries.length === 0 && qsOnTop.length === 0}<p class="dim pad">{con.mode === 'web' ? (web.list.length > 0 ? t('pult.emptyFiltered') : anyAdmin ? t('web.con.empty') : t('web.con.emptyOp')) : filterCount > 0 || q ? t('pult.emptyFiltered') : con.mode === 'fav' ? t('pult.favEmpty') : t('pult.empty')}</p>
      {:else}
        {#if qsOnTop.length > 0}
          <button class="con-gh qs-gh" style="--d:0" type="button" aria-expanded={!con.collapsed.qs} onclick={() => toggleGroup('qs')}><Icon name={con.collapsed.qs ? 'chevron-right' : 'chevron-down'} size={13} /><Icon name="life-buoy" size={13} /><span>Quick Support</span><em>{qsOnTop.length}</em></button>
          {#if !con.collapsed.qs}
            {#each qsOnTop as c (c.id)}
              <QSRow computer={c} mark={con.mode === 'fav'} on={con.tabs.some((x) => x.qs && x.serverId === c.id && x.id === con.active)} open={qsOpen.has(c.id)} onopen={() => openQSTab(c.id, c.name)} />
            {/each}
          {/if}
        {/if}
        {#each entries as e (e.k + e.key)}
          {#if e.k === 's'}
            {@const c = e.card}
            {@const om = openMap.get(c.id)}
            <button class="con-srv" data-mode={e.mode} data-om={om} style="--d:{e.depth}" class:mo={om !== undefined} class:off={!c.online} class:on={con.tabs.some((x) => x.id === con.active && holds(x, c.id, e.mode))} type="button" title={c.online ? t('pult.hintOpen') : t('pult.offline')} onclick={() => open(c, e.mode)} oncontextmenu={(ev) => rowMenu(c, e.mode, ev)}>
                  <span class="dot {levelOf(c)}"></span><span class="nm sn">{c.name}</span><OsIcon os={c.os} size={15} /><TagBadges tags={c.tag_items ?? []} max={3} /><span class="sp"></span>{#if con.mode === 'fav'}<span class="mk"><Icon name={tabIcon(e.mode)} size={14} /></span>{/if}
                </button>
          {:else if e.k === 'w'}
            {@const r = e.res}
            {@const wo = webOpen.has(r.id)}
            <button class="con-srv" data-mode="web" data-om={wo ? 'web' : undefined} style="--d:{e.depth}" class:mo={wo} class:off={!canOpen(r)} class:on={con.tabs.some((x) => x.mode === 'web' && x.resId === r.id && x.id === con.active)} type="button" title="{r.address} · {r.server_name}" onclick={() => openRes(r)} oncontextmenu={(ev) => webMenu(r, ev)}>
              <span class="dot {webLevel(r)}"></span><span class="ri"><Icon name={r.icon} size={14} /></span><span class="nm">{r.name}</span>{#if con.mode === 'fav'}<span class="mk"><Icon name={r.kind === 'tcp' ? 'cable' : 'globe'} size={13} /></span>{:else if r.favorite}<span class="fav"><Icon name="star" size={12} /></span>{/if}
            </button>
          {:else if e.k === 'v'}
            {#if e.state === 'ok'}
              <div class="sv-node">
                <button class="cv" type="button" aria-label={t('web.fold')} aria-expanded={!con.collapsed[e.key]} onclick={() => toggleGroup(e.key)}><Icon name={con.collapsed[e.key] ? 'chevron-right' : 'chevron-down'} size={13} /></button>
                <button class="nm" type="button" onclick={() => toggleGroup(e.key)}><Icon name="server" size={14} /><span>{e.title}</span><em>{e.count}</em></button>
              </div>
            {:else}
              <div class="sv-node bad t-{e.state === 'down' || e.state === 'pin' ? 'crit' : 'warn'}">
                <span class="cv"></span>
                <button class="nm" type="button" title={t(`srv.state.${e.state}`)}><Icon name="server" size={14} /><span>{e.title}</span><span class="stic" title={t(`srv.state.${e.state}`)}><Icon name={e.state === 'login' ? 'lock' : e.state === 'down' ? 'wifi-off' : e.state === 'wait' ? 'clock' : 'triangle-alert'} size={14} /></span></button>
                {#if e.state !== 'wait'}<button class="btn icon ghost sv-ab" type="button" title={t(e.state === 'login' ? 'srv.signin' : e.state === 'down' ? 'srv.retry' : 'srv.check')} aria-label={t(e.state === 'login' ? 'srv.signin' : e.state === 'down' ? 'srv.retry' : 'srv.check')} onclick={() => onserver?.(e.sid, e.state)}><Icon name={e.state === 'login' ? 'log-in' : e.state === 'down' ? 'refresh-cw' : 'shield-check'} size={15} /></button>{/if}
              </div>
            {/if}
          {:else}
            <button class="con-gh" style="--d:{e.depth}" type="button" aria-expanded={!con.collapsed[e.key]} onclick={() => toggleGroup(e.key)}><Icon name={con.collapsed[e.key] ? 'chevron-right' : 'chevron-down'} size={13} /><Icon name="folder" size={13} /><span>{e.name}</span><em>{e.count}</em></button>
          {/if}
        {/each}
      {/if}
    </div>
    <div class="con-foot cf">
      <div class="cf-hd">
        <button class="cf-h" type="button" aria-expanded={filtersOpen} onclick={() => (filtersOpen = !filtersOpen)}><Icon name="funnel" size={14} /><span>{t('pult.filters')}</span>{#if filterCount > 0}<span class="badge b-info">{filterCount}</span>{/if}<span class="sp"></span><Icon name={filtersOpen ? 'chevron-down' : 'chevron-up'} size={14} /></button>
        {#if filterCount > 0}<button class="btn xs ghost" type="button" aria-label={t('pult.filter.reset')} title={t('pult.filter.reset')} onclick={() => setFilter(emptyFilter())}><Icon name="rotate-ccw" size={13} /></button>{/if}
      </div>
      {#if filtersOpen}
        <div class="cf-body">
          <div>
            <div class="cf-sec">{t('pult.filter.conn')}</div>
            <button class="cf-row" class:z={facet('open') === 0} type="button" aria-pressed={flt.open} onclick={() => setFilter({ open: !flt.open })}><span class="bx"><Icon name="check" size={11} /></span><Icon name="app-window" size={14} /><span>{t('pult.filter.open')}</span><em>{facet('open')}</em></button>
          </div>
          <div>
            <div class="cf-sec">{t('pult.filter.status')}</div>
            {#each ['online', 'offline'] as v (v)}
              <button class="cf-row" class:z={facet('status', v) === 0} type="button" aria-pressed={flt.status.includes(v as FilterStatus)} onclick={() => setList('status', v as FilterStatus)}><span class="bx"><Icon name="check" size={11} /></span><span class="dot {v === 'online' ? 'ok' : 'off'}"></span><span>{t(`pult.filter.status.${v}`)}</span><em>{facet('status', v)}</em></button>
            {/each}
          </div>
          <div>
            <div class="cf-sec">{t('pult.filter.os')}</div>
            {#each osChoices as v (v)}
              <button class="cf-row" class:z={facet('os', v) === 0} type="button" aria-pressed={flt.os.includes(v)} onclick={() => setList('os', v)}><span class="bx"><Icon name="check" size={11} /></span><svg class="g" viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">{@html OS_GLYPHS[OS_GLYPH[v]]}</svg><span>{t(`pult.filter.os.${v}`)}</span><em>{facet('os', v)}</em></button>
            {/each}
          </div>
          {#if tagList.length > 0}
            <div>
              <div class="cf-sec">{t('pult.filter.tags')}
                {#if flt.tags.length > 1}<span class="seg sm" title={t('pult.filter.tagsMode')}>{#each ['any', 'all'] as m (m)}<button type="button" aria-pressed={flt.tagMode === m} onclick={() => setFilter({ tagMode: m as 'any' | 'all' })}>{t(`pult.filter.tags.${m}`)}</button>{/each}</span>{/if}
              </div>
              {#each tagList as tg (tg.id)}
                <button class="cf-row" class:z={facet('tags', tg.id) === 0} type="button" aria-pressed={flt.tags.includes(tg.id)} onclick={() => setList('tags', tg.id)}><span class="bx"><Icon name="check" size={11} /></span><span class="cf-l tc-{tagColor(tg.color)}">{letterOf(tg.name)}</span><span class="nm">{tg.name}</span><em>{facet('tags', tg.id)}</em></button>
              {/each}
            </div>
          {/if}
        </div>
      {/if}
    </div>
    <SideGrip />
  </aside>

  <section class="con-main">
    <div class="con-tabs" role="tablist" aria-label={t('pult.tabs')}>
      {#if overflow}<button class="btn xs" type="button" aria-label={t('pult.tabsLeft')} onclick={() => strip?.scrollBy({ left: -200, behavior: 'smooth' })}><Icon name="chevron-left" size={14} /></button>{/if}
      <div class="strip" bind:this={strip} onscroll={measure} use:sortable={{ axis: 'x', skip: '.ctab-x', onreorder: moveTab, canMerge: canJoin, onmerge: join }}>
        {#each con.tabs as tab (tab.id)}
          {@const where = whereOf(tab)}
          <div class="ctab" class:on={tab.id === con.active} data-tab={tab.id} data-mode={tab.mode} role="tab" tabindex="-1" aria-selected={tab.id === con.active} oncontextmenu={(ev) => tabMenu(tab, ev)}>
            <button class="ctab-b" type="button" title={where ? `${labelOf(tab)} · ${where}` : undefined} onclick={() => activate(tab.id)}>
              <span class="dot {tab.qs ? 'ok' : tab.mode === 'web' ? (resource(tab.resId ?? 0) ? webLevel(resource(tab.resId ?? 0)!) : 'off') : byId.get(tab.serverId) ? levelOf(byId.get(tab.serverId)!) : 'off'}"></span><Icon name={iconOfTab(tab)} size={13} /><span class="nm">{labelOf(tab)}</span>
            </button>
            <button class="ctab-x" type="button" aria-label={t('pult.closeTab')} title={t('pult.closeTab')} onclick={() => void askClose(tab)}><Icon name="x" size={12} /></button>
          </div>
        {/each}
      </div>
      {#if overflow}<button class="btn xs" type="button" aria-label={t('pult.tabsRight')} onclick={() => strip?.scrollBy({ left: 200, behavior: 'smooth' })}><Icon name="chevron-right" size={14} /></button>{/if}
    </div>
    <div class="con-panes">
      {#if alive.length > 0}
        <div class="con-pane" hidden={!termTab}>
          <Terminal bind:this={termRef} embedded {nativeWindows} shells={alive} shown={termTab?.shells?.map((x) => x.sid) ?? []} x={termTab?.x} y={termTab?.y} broadcast={!!termTab && !!broadcasting[termTab.id]}
            onwindow={(user, sid) => termTab && shellInWindow(termTab, sid, user)} onclosepane={(sid) => termTab && closeShell(termTab.id, sid)} onratio={(r) => termTab && setRatio(termTab.id, r)}
            onbroadcast={(on) => termTab && setBroadcast(termTab.id, on)} onswap={(a, b) => termTab && swapShells(termTab.id, a, b)} onactive={(sid) => termTab && (activeShell[termTab.id] = sid)} />
        </div>
      {/if}
      {#each panels as tab (tab.id)}
        {#if tab.mode !== 'term'}
        <div class="con-pane" hidden={tab.id !== con.active}>
          {#if visited[tab.id]}
            {#if tab.mode === 'rdp'}<DesktopPane bind:this={panes[tab.id]} serverId={tab.serverId} name={tab.name} address={byId.get(tab.serverId)?.address ?? ''} online={byId.get(tab.serverId)?.online ?? false} {nativeWindows} onwindow={() => inWindow(tab, 'rdp')} />
            {:else if tab.qs}<AssistantPane bind:this={panes[tab.id]} serverId={tab.serverId} name={tab.name} online={qs.computers.some((c) => c.id === tab.serverId)} paused={tab.id !== con.active} {nativeWindows} quickSupport onwindow={() => inWindow(tab, 'asst')} />
            {:else if tab.mode === 'asst'}<AssistantPane bind:this={panes[tab.id]} serverId={tab.serverId} name={tab.name} online={byId.get(tab.serverId)?.online ?? false} paused={tab.id !== con.active} {nativeWindows} watch={tab.watch === true} onwindow={tab.watch ? undefined : () => inWindow(tab, 'asst')} />
            {:else if tab.mode === 'web' && tab.tcp}<TcpPane resId={tab.resId ?? 0} linager={splitId(tab.serverId).server || undefined} tabId={tab.id} onclose={() => void askClose(tab)} onedit={() => (webForm = resource(tab.resId ?? 0) ?? null)} />
            {:else if tab.mode === 'web'}<WebPane bind:this={panes[tab.id]} resId={tab.resId ?? 0} linager={splitId(tab.serverId).server || undefined} tabId={tab.id} path={tab.path ?? ''} onlink={(path) => { const r = resource(tab.resId ?? 0); if (r) openWebTabAt(r.id, r.name, r.server_id, r.icon, path); }} onedit={() => (webForm = resource(tab.resId ?? 0) ?? null)} />
            {:else}<div class="empty big"><Icon name="terminal" size={28} /><h3>{modeLabel(tab.mode)}</h3><p>{t('pult.soon')}</p></div>{/if}
          {/if}
        </div>
        {/if}
      {/each}
      {#if con.tabs.length === 0}
        <div class="empty big" data-mode={con.mode}><Icon name={RAIL.find((m) => m.id === con.mode)!.icon} size={28} /><h3>{t(`pult.placeholder.${con.mode}`)}</h3><p>{t(`pult.placeholder.${con.mode}.sub`)}</p></div>
      {/if}
    </div>
  </section>
</div>
{#if tip}<div class="con-tip" role="tooltip" style="left:{tip.x}px;top:{tip.y}px">{modeLabel(tip.mode)}<em>{counts[tip.mode]}</em></div>{/if}
{#if webForm}<WebForm resource={webForm} onclose={() => (webForm = null)} onsaved={(r) => { putWeb(r); webForm = null; }} ondelete={(r) => { webForm = null; void removeRes(r); }} />{/if}
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

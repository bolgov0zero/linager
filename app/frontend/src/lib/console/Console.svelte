<script lang="ts">
  import { onMount, tick, untrack } from 'svelte';
  import SideGrip from '../SideGrip.svelte';
  import { side } from '../side-width.svelte';
  import { api, subscribeLive, type Group, type ServerCard, type WebResource } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import { errorText } from '../errors';
  import { buildTree, chainOf, type FolderNode } from '../folders';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { native } from '../native';
  import { canAssistant, canControlAssistant, canWatchAssistant, hasModule, isAdmin } from '../me.svelte';
  import { nav, openServer, route as page } from '../route.svelte';
  import SearchField from '../SearchField.svelte';
  import TagBadges from '../TagBadges.svelte';
  import AssistantPane from '../assistant/AssistantPane.svelte';
  import DesktopPane from '../desktop/DesktopPane.svelte';
  import { assistantOffered, isMacOs, isWindows, levelOf } from '../status';
  import OsIcon from '../OsIcon.svelte';
  import Terminal from '../Terminal.svelte';
  import { MAX_SHELLS, type Shell } from '../terminal-layout';
  import { activate, broadcasting, closeShell, closeTab, con, dropGoneQS, duplicateTab, favKey, holds, mergeTabs, moveTab, setBroadcast, setRatio, splitApart, swapShells, openQSTab, openTab, openWebTab, openWebTabAt, passes, setFilter, setMode, syncNames, syncWeb, toggleGroup, type ConMode, type ConTab, type RailMode, type TabMode } from './store.svelte';
  import { showToast } from '../toast';
  import { dropWeb, loadWeb, putWeb, resource, web } from '../web/store.svelte';
  import { canOpen, levelOf as webLevel, matches as webMatches } from '../web/web';
  import WebForm from '../web/WebForm.svelte';
  import WebPane from '../web/WebPane.svelte';
  import TcpPane from '../web/TcpPane.svelte';
  import { tcpLive } from '../web/tcp-live.svelte';
  import { sortable } from '../sortable';
  import { markQSSeen, qs, qsMatches, unseenQS, watchQS } from '../quicksupport/store.svelte';
  import QSRow from '../quicksupport/QSRow.svelte';

  let { nativeWindows }: { nativeWindows: boolean } = $props();

  let cards = $state<ServerCard[]>([]);
  let groups = $state<Group[]>([]);
  // the records the user marked (a server in a mode), kept on the server: every client of the user shows the same ones
  let favs = $state<Set<string>>(new Set());
  let tip = $state<{ x: number; y: number; mode: RailMode } | null>(null);
  let loaded = $state(false);
  let failed = $state(false);
  let q = $state('');
  let filtersOpen = $state(false);
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  // a session is built when its tab is first on the screen, and then kept alive (a restored tab does not connect by itself)
  let visited = $state<Record<number, boolean>>({});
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
    if (mode === 'term') return hasModule('terminal');
    if (mode === 'asst') return canAssistant() && assistantOffered(c.os, c.sample);
    return hasModule('desktop') && isWindows(c.os) && c.sample?.desktop_off !== true;
  }
  const shownCards = $derived(cards.filter((c) => passes(con.filter, isWindows(c.os), c.online, isMacOs(c.os)) && (!q.trim() || `${c.name} ${c.address}`.toLowerCase().includes(q.trim().toLowerCase()))));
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
  const webOf = (rail: RailMode): WebResource[] => (rail === 'web' ? webShown : rail === 'fav' ? webShown.filter((r) => r.favorite) : []);
  // the computers of Quick Support stand on top of the mode "Assistant" and of the favourites (all that are connected, nothing to
  // mark: a program started again is another computer); they are Windows, and connected as long as they are listed
  const qsShown = $derived(con.filter.os === 'linux' || con.filter.os === 'macos' || con.filter.status === 'offline' ? [] : qs.computers.filter((c) => qsMatches(c, q) && !(con.filter.os === 'windows' && c.os.startsWith('Android'))));
  const counts = $derived(Object.fromEntries(RAIL.map((m) => [m.id, recsOf(m.id).length + webOf(m.id).length + (m.id === 'asst' || m.id === 'fav' ? qsShown.length : 0)])) as Record<RailMode, number>);
  const qsOnTop = $derived(con.mode === 'asst' || con.mode === 'fav' ? qsShown : []);
  // the sidebar is the tree of the folders: a folder shows how many servers are under it (the subfolders included) and folds
  // as a whole; a folder with nothing to show under it is left out
  type Entry = { k: 'f'; key: string; name: string; depth: number; count: number } | { k: 'u'; key: string; name: string; depth: number; count: number } | { k: 's'; key: string; card: ServerCard; mode: ConMode; depth: number } | { k: 'w'; key: string; res: WebResource; depth: number };
  const entries = $derived.by(() => {
    const visible = recsOf(con.mode);
    const known = new Set(groups.map((g) => g.id));
    const wv = webOf(con.mode);
    const under = new Map<number, number>();
    for (const r of visible) for (const id of chainOf(groups, r.card.group_id)) under.set(id, (under.get(id) ?? 0) + 1);
    for (const r of wv) for (const id of chainOf(groups, r.group_id)) under.set(id, (under.get(id) ?? 0) + 1);
    const out: Entry[] = [];
    const walk = (nodes: FolderNode[]): void => {
      for (const n of nodes) {
        const total = under.get(n.id) ?? 0;
        if (total === 0) continue;
        const key = String(n.id);
        out.push({ k: 'f', key, name: n.name, depth: n.depth, count: total });
        if (!con.collapsed[key]) {
          walk(n.children);
          for (const r of visible) if (r.card.group_id === n.id) out.push({ k: 's', key: favKey(r.card.id, r.mode), card: r.card, mode: r.mode, depth: n.depth + 1 });
          for (const r of wv) if (r.group_id === n.id) out.push({ k: 'w', key: 'w' + r.id, res: r, depth: n.depth + 1 });
        }
      }
    };
    walk(buildTree(groups));
    const free = visible.filter((r) => r.card.group_id === null);
    const wfree = wv.filter((r) => r.group_id === null || !known.has(r.group_id));
    if (free.length + wfree.length > 0) {
      out.push({ k: 'u', key: 'none', name: t('pult.noGroup'), depth: 0, count: free.length + wfree.length });
      if (!con.collapsed.none) {
        for (const r of free) out.push({ k: 's', key: favKey(r.card.id, r.mode), card: r.card, mode: r.mode, depth: 1 });
        for (const r of wfree) out.push({ k: 'w', key: 'w' + r.id, res: r, depth: 1 });
      }
    }
    return out;
  });
  const filterCount = $derived((con.filter.os !== 'all' ? 1 : 0) + (con.filter.status !== 'all' ? 1 : 0));
  const byId = $derived(new Map(cards.map((c) => [c.id, c])));

  async function load(): Promise<void> {
    try {
      const [d, g, f] = await Promise.all([api.dashboard(), api.groups(), api.favorites()]);
      cards = d.items;
      groups = g;
      favs = new Set(f.map((x) => favKey(x.server_id, x.mode)));
      failed = false;
      syncNames(new Map(d.items.map((c) => [c.id, c.name])));
    } catch {
      failed = true;
    } finally {
      loaded = true;
    }
  }
  onMount(() => {
    void load();
    void loadWeb();
    const stopQS = watchQS();
    let timer: ReturnType<typeof setTimeout> | undefined;
    const stop = subscribeLive(() => {
      timer ??= setTimeout(() => {
        timer = undefined;
        void load();
      }, 800);
    });
    const poll = setInterval(() => {
      void load();
      void loadWeb();
    }, 60_000);
    return () => {
      stopQS();
      stop();
      clearInterval(poll);
    };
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
      await api.setFavorite(serverId, mode, on);
    } catch {
      void load();
    }
  }
  function rowMenu(c: ServerCard, mode: ConMode, ev: MouseEvent): void {
    ev.preventDefault();
    menu = { x: ev.clientX, y: ev.clientY, items: [
      { key: 'fav', label: t('pult.favorite'), icon: 'star', selected: favs.has(favKey(c.id, mode)), onselect: () => void toggleFav(c.id, mode) },
      ...(mode === 'asst' && canControlAssistant() && canWatchAssistant() ? [{ key: 'watch', label: t('dash.menu.asstWatch'), icon: 'eye', disabled: !c.online, onselect: () => openTab(c.id, c.name, 'asst', true) }] : []),
      { key: 'files', label: t('pult.files'), icon: 'folder', separated: true, disabled: !c.online, onselect: () => void native.openWindow('files', c.id, c.name, nativeWindows) },
      { key: 'mgr', label: t('term.manager'), icon: 'activity', disabled: !c.online, onselect: () => void native.openWindow('manager', c.id, c.name, nativeWindows) },
      { key: 'page', label: t('pult.page'), icon: 'arrow-up', separated: true, onselect: () => openServer(c.id) },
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
    if (tab.mode !== 'term') return tab.name;
    if ((tab.shells?.length ?? 1) > 1) return `${tab.name} +${tab.shells!.length - 1}`;
    const n = con.tabs.filter((x) => x.mode === 'term' && x.serverId === tab.serverId && (x.shells?.length ?? 1) === 1 && x.id < tab.id).length;
    return n > 0 ? `${tab.name} (${n + 1})` : tab.name;
  }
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
  let webForm = $state<WebResource | null>(null);
  const openRes = (r: WebResource): void => openWebTab(r.id, r.name, r.server_id, r.icon, r.kind === 'tcp');
  /** Closing a tunnel that has connections cuts them: it is asked first. */
  async function askClose(tab: ConTab): Promise<void> {
    const n = tab.tcp ? (tcpLive[tab.id] ?? 0) : 0;
    if (n > 0 && !(await confirmAsk({ title: t('tcp.close.title'), text: t('tcp.close.text', { n }), ok: t('tcp.close'), danger: true }))) return;
    delete tcpLive[tab.id];
    closeTab(tab.id);
  }
  /** Marks or unmarks a resource; the list changes at once and goes back if the server did not take it. */
  async function toggleWebFav(r: WebResource): Promise<void> {
    putWeb({ ...r, favorite: !r.favorite });
    try {
      await api.webFavorite(r.id, !r.favorite);
    } catch {
      void loadWeb();
    }
  }
  async function removeRes(r: WebResource): Promise<void> {
    if (!(await confirmAsk({ title: t('web.del.title', { name: r.name }), text: t('web.del.text'), ok: t('web.delete'), danger: true }))) return;
    try {
      await api.webDelete(r.id);
      dropWeb(r.id);
      showToast(t('web.deleted', { name: r.name }));
    } catch (e) {
      showToast(errorText(e));
    }
  }
  function webMenu(r: WebResource, ev: MouseEvent): void {
    ev.preventDefault();
    const items: CtxItem[] = [
      { key: 'fav', label: t('pult.favorite'), icon: 'star', selected: r.favorite, onselect: () => void toggleWebFav(r) },
      { key: 'check', label: t('web.check.one'), icon: 'refresh-cw', separated: true, disabled: !canOpen(r), onselect: () => void api.webCheckOne(r.id).then(putWeb).catch(() => undefined) },
    ];
    if (isAdmin()) {
      items.push({ key: 'edit', label: t('web.edit'), icon: 'pencil', separated: true, onselect: () => (webForm = r) });
      items.push({ key: 'del', label: t('web.delete'), icon: 'trash-2', onselect: () => void removeRes(r) });
    }
    menu = { x: ev.clientX, y: ev.clientY, items };
  }
</script>

<div class="con">
  <nav class="con-rail" aria-label={t('pult.modes')}>
    {#each RAIL as m, i (m.id)}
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
      {:else if entries.length === 0 && qsOnTop.length === 0}<p class="dim pad">{con.mode === 'web' ? (web.list.length > 0 ? t('pult.emptyFiltered') : isAdmin() ? t('web.con.empty') : t('web.con.emptyOp')) : filterCount > 0 || q ? t('pult.emptyFiltered') : con.mode === 'fav' ? t('pult.favEmpty') : t('pult.empty')}</p>
      {:else}
        {#if qsOnTop.length > 0}
          <button class="con-gh qs-gh" style="--d:0" type="button" aria-expanded={!con.collapsed.qs} onclick={() => toggleGroup('qs')}><Icon name={con.collapsed.qs ? 'chevron-right' : 'chevron-down'} size={13} /><Icon name="life-buoy" size={13} /><span>Quick Support</span><em>{qsOnTop.length}</em></button>
          {#if !con.collapsed.qs}
            {#each qsOnTop as c (c.id)}
              <QSRow computer={c} mark={con.mode === 'fav'} on={con.tabs.some((x) => x.qs && x.serverId === c.id && x.id === con.active)} onopen={() => openQSTab(c.id, c.name)} />
            {/each}
          {/if}
        {/if}
        {#each entries as e (e.k + e.key)}
          {#if e.k === 's'}
            {@const c = e.card}
            <button class="con-srv" data-mode={e.mode} style="--d:{e.depth}" class:off={!c.online} class:on={con.tabs.some((x) => x.id === con.active && holds(x, c.id, e.mode))} type="button" title={c.online ? t('pult.hintOpen') : t('pult.offline')} onclick={() => open(c, e.mode)} oncontextmenu={(ev) => rowMenu(c, e.mode, ev)}>
                  <span class="dot {levelOf(c)}"></span><span class="nm sn">{c.name}</span><OsIcon os={c.os} size={15} /><TagBadges tags={c.tag_items ?? []} max={3} /><span class="sp"></span>{#if con.mode === 'fav'}<span class="mk"><Icon name={tabIcon(e.mode)} size={14} /></span>{/if}
                </button>
          {:else if e.k === 'w'}
            {@const r = e.res}
            <button class="con-srv" data-mode="web" style="--d:{e.depth}" class:off={!canOpen(r)} class:on={con.tabs.some((x) => x.mode === 'web' && x.resId === r.id && x.id === con.active)} type="button" title="{r.address} · {r.server_name}" onclick={() => openRes(r)} oncontextmenu={(ev) => webMenu(r, ev)}>
              <span class="dot {webLevel(r)}"></span><span class="ri"><Icon name={r.icon} size={14} /></span><span class="nm">{r.name}</span>{#if con.mode === 'fav'}<span class="mk"><Icon name={r.kind === 'tcp' ? 'cable' : 'globe'} size={13} /></span>{:else if r.favorite}<span class="fav"><Icon name="star" size={12} /></span>{/if}
            </button>
          {:else}
            <button class="con-gh" style="--d:{e.depth}" type="button" aria-expanded={!con.collapsed[e.key]} onclick={() => toggleGroup(e.key)}><Icon name={con.collapsed[e.key] ? 'chevron-right' : 'chevron-down'} size={13} /><Icon name="folder" size={13} /><span>{e.name}</span><em>{e.count}</em></button>
          {/if}
        {/each}
      {/if}
    </div>
    <div class="con-foot">
      <button class="btn sm ghost" type="button" aria-expanded={filtersOpen} onclick={() => (filtersOpen = !filtersOpen)}><Icon name="sliders-horizontal" size={14} />{t('pult.filters')}{#if filterCount > 0} <span class="badge b-info">{filterCount}</span>{/if}</button>
      {#if filtersOpen}
        <div class="con-filters">
          <span class="lbl">{t('pult.filter.os')}</span>
          <div class="seg sm">{#each ['all', 'linux', 'windows', ...(cards.some((c) => isMacOs(c.os)) || con.filter.os === 'macos' ? ['macos'] : [])] as v (v)}<button type="button" aria-pressed={con.filter.os === v} onclick={() => setFilter({ os: v as 'all' | 'linux' | 'windows' | 'macos' })}>{t(`pult.filter.os.${v}`)}</button>{/each}</div>
          <span class="lbl">{t('pult.filter.status')}</span>
          <div class="seg sm">{#each ['all', 'online', 'offline'] as v (v)}<button type="button" aria-pressed={con.filter.status === v} onclick={() => setFilter({ status: v as 'all' | 'online' | 'offline' })}>{t(`pult.filter.status.${v}`)}</button>{/each}</div>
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
          <div class="ctab" class:on={tab.id === con.active} data-tab={tab.id} data-mode={tab.mode} role="tab" tabindex="-1" aria-selected={tab.id === con.active} oncontextmenu={(ev) => tabMenu(tab, ev)}>
            <button class="ctab-b" type="button" onclick={() => activate(tab.id)}>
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
          <Terminal embedded {nativeWindows} shells={alive} shown={termTab?.shells?.map((x) => x.sid) ?? []} x={termTab?.x} y={termTab?.y} broadcast={!!termTab && !!broadcasting[termTab.id]}
            onwindow={(user, sid) => termTab && shellInWindow(termTab, sid, user)} onclosepane={(sid) => termTab && closeShell(termTab.id, sid)} onratio={(r) => termTab && setRatio(termTab.id, r)}
            onbroadcast={(on) => termTab && setBroadcast(termTab.id, on)} onswap={(a, b) => termTab && swapShells(termTab.id, a, b)} onactive={(sid) => termTab && (activeShell[termTab.id] = sid)} />
        </div>
      {/if}
      {#each panels as tab (tab.id)}
        {#if tab.mode !== 'term'}
        <div class="con-pane" hidden={tab.id !== con.active}>
          {#if visited[tab.id]}
            {#if tab.mode === 'rdp'}<DesktopPane serverId={tab.serverId} name={tab.name} address={byId.get(tab.serverId)?.address ?? ''} online={byId.get(tab.serverId)?.online ?? false} {nativeWindows} onwindow={() => inWindow(tab, 'rdp')} />
            {:else if tab.qs}<AssistantPane serverId={tab.serverId} name={tab.name} online={qs.computers.some((c) => c.id === tab.serverId)} paused={tab.id !== con.active} {nativeWindows} quickSupport onwindow={() => inWindow(tab, 'asst')} />
            {:else if tab.mode === 'asst'}<AssistantPane serverId={tab.serverId} name={tab.name} online={byId.get(tab.serverId)?.online ?? false} paused={tab.id !== con.active} {nativeWindows} watch={tab.watch === true} onwindow={tab.watch ? undefined : () => inWindow(tab, 'asst')} />
            {:else if tab.mode === 'web' && tab.tcp}<TcpPane resId={tab.resId ?? 0} tabId={tab.id} onclose={() => void askClose(tab)} onedit={() => (webForm = resource(tab.resId ?? 0) ?? null)} />
            {:else if tab.mode === 'web'}<WebPane resId={tab.resId ?? 0} tabId={tab.id} path={tab.path ?? ''} onlink={(path) => { const r = resource(tab.resId ?? 0); if (r) openWebTabAt(r.id, r.name, r.server_id, r.icon, path); }} onedit={() => (webForm = resource(tab.resId ?? 0) ?? null)} />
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

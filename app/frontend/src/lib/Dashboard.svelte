<script lang="ts">
  import { onMount } from 'svelte';
  import { api, forServer, type Group, type ServerCard } from './api';
  import { visibleInterval } from './live';
  import DashFolders from './DashFolders.svelte';
  import Icon from './Icon.svelte';
  import { getServerPref, setServerPref } from './prefs';
  import { getActiveServer } from './server-ctx';
  import { prefServer as pickPrefServer } from './section-memory';
  import { t } from './i18n.svelte';
  import Mini from './Mini.svelte';
  import { native } from './native';
  import Rows from './Rows.svelte';
  import SearchField from './SearchField.svelte';
  import AddServerModal from './addserver/AddServerModal.svelte';
  import { confirmAsk } from './dialogs.svelte';
  import DeleteServerModal from './DeleteServerModal.svelte';
  import BulkDeleteModal from './BulkDeleteModal.svelte';
  import SelectionBar from './SelectionBar.svelte';
  import { pick, pickAll, picks, type Keys } from './selection';
  import MigrateModal from './migrate/MigrateModal.svelte';
  import MigrateProgress from './migrate/MigrateProgress.svelte';
  import { activeMove, cancelable, cancelMove, loadMoves, moves } from './migrate/moves.svelte';
  import { moveChip, moveCounts } from './migrate/progress';
  import FolderPickModal from './FolderPickModal.svelte';
  import { impactLines } from './folder-impact';
  import { fleet, loadServer, useFleet, type FleetCard } from './fleet.svelte';
  import { plainNum, splitId } from './fleet';
  import { foldersWith, sectionsOf, sectionsOfServers, subtreeIds } from './folders';
  import { errorText, isUnauthorized } from './errors';
  import ContextMenu, { type CtxItem } from './ContextMenu.svelte';
  import { canAssistantFor, hasModuleFor, isAdmin, isAdminOn } from './me.svelte';
  import { showToast } from './toast';
  import { openServer, setSection, trayAsk } from './route.svelte';
  import { issueText } from './settings/health-util';
  import { openTab } from './console/store.svelte';
  import { servers, type ServerState } from './servers.svelte';
  import { assistantOffered, isProblem, levelOf, rdpOffered, sparkPath, summarize, type AgentFlag } from './status';

  let { nativeWindows, host = '', onserver }: {
    nativeWindows: boolean;
    /** The address of the Linager server (without the port): the agents connect to it. */
    host?: string;
    /** The action of a server that is not signed in: sign in, retry, check its certificate. */
    onserver?: (sid: string, state: ServerState) => void;
  } = $props();

  type Layout = 'mini' | 'rows';
  const prefServer = (): string => pickPrefServer(servers.current, getActiveServer());
  const LKEY = 'linager.layout';
  const GKEY = 'linager.dashboard.group';
  const CKEY = 'linager.dashboard.closed';

  // the devices of every Linager server that is open, each with its server (fleet.svelte.ts); one server looks as it always did
  const cards = $derived(fleet.cards);
  const groups = $derived(fleet.groups);
  const loaded = $derived(fleet.loaded);
  const failed = $derived(fleet.failed);
  const many = $derived(servers.list.length > 1);
  const heads = $derived(many ? servers.list.map((s) => ({ sid: s.id, title: s.title, state: s.state })) : []);
  const showSide = $derived(groups.length > 0 || many);
  const notOk = $derived(many ? servers.list.filter((s) => s.state !== 'ok') : []);
  let addOpen = $state(false);
  let pickFolderFor = $state<FleetCard | null>(null);
  // the agents that are older than the Linager server (an administrator): a tag on the card (by the id of the lists)
  let agentFlags = $state<Record<string, AgentFlag>>({});
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  /** Agents that ask to be approved: the badge of the button. */
  let waiting = $state(0);
  let now = $state(Date.now());
  let filter = $state<'all' | 'bad' | 'off'>('all');
  // the folder that is shown is kept, so that the page comes back to it after a visit to the Console (and after a restart)
  // the choices are kept under the server the window is on, not under the one a device page has made active for a moment (it hands the
  // window back after the page is gone, and the list is built before that: it used to read the folder of that other server)
  let group = $state(getServerPref(prefServer(), GKEY) || 'all');
  function setGroup(v: string): void {
    group = v;
    setServerPref(prefServer(), GKEY, v);
  }
  let q = $state('');
  // the folders that are closed in the list (the key of a section of dash-groups)
  let closed = $state(new Set<string>(((): string[] => {
    try {
      const v: unknown = JSON.parse(getServerPref(prefServer(), CKEY) || '[]');
      return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : [];
    } catch {
      return [];
    }
  })()));
  function fold(key: string): void {
    const next = new Set(closed);
    if (!next.delete(key)) next.add(key);
    closed = next;
    setServerPref(prefServer(), CKEY, JSON.stringify([...next]));
  }
  // what is wrong with a Linager server itself (only an administrator of it is told)
  const healthOf = $derived(Object.entries(fleet.health).flatMap(([sid, h]) => (h ? [{ sid, title: servers.list.find((s) => s.id === sid)?.title ?? '', ...h }] : [])));
  const openHealth = (sid = ''): void => void native.openWindow('settings', 'server', `${t('st.settings.window')} · Linager`, nativeWindows, '', false, sid || getActiveServer());
  let layout = $state<Layout>(((): Layout => {
    try {
      const v = getServerPref(prefServer(), LKEY);
      if (v === 'mini' || v === 'rows') return v;
    } catch {
      // no storage
    }
    return 'mini'; // "cards" (the big cards, gone) too
  })());

  function setLayout(l: Layout): void {
    layout = l;
    setServerPref(prefServer(), LKEY, l);
  }

  // a choice that does not exist any more (a folder that was deleted, a server that was forgotten, a folder the person no longer sees) is not kept
  $effect(() => {
    if (!loaded || group === 'all' || group === 'none') return;
    if (group.startsWith('s:') || group.startsWith('n:')) {
      if (!servers.list.some((s) => s.id === group.slice(2))) setGroup('all');
      return;
    }
    const g = groups.find((x) => String(x.id) === group);
    if (!g || (!isAdminOn(g.sid) && !foldersWith(groups.filter((x) => x.sid === g.sid), cards.filter((c) => c.sid === g.sid)).some((x) => String(x.id) === group))) setGroup('all');
  });

  async function loadAgentFlags(): Promise<void> {
    const next: Record<string, AgentFlag> = {};
    await Promise.all(servers.list.filter((s) => s.state === 'ok' && isAdminOn(s.id)).map(async (s) => {
      try {
        const info = await forServer(s.id, api).updates();
        for (const a of info.agents) if (a.status === 'available' || a.status === 'unsupported') next[`${s.id}~${a.id}`] = a.status;
      } catch {
        // the tags are optional
      }
    }));
    agentFlags = next;
  }

  // several devices chosen at once (selection.ts): only those this person administers, for only they have actions
  let picked = $state<ReadonlySet<string>>(new Set());
  let anchor: string | null = null;
  const pickedCards = $derived(cards.filter((c) => picked.has(c.id)));
  let bulkFolder = $state<FleetCard[] | null>(null);
  let bulkDelete = $state<FleetCard[] | null>(null);
  let migrating = $state<FleetCard[] | null>(null);
  let progressOpen = $state(false);

  const clearPicked = (): void => {
    picked = new Set();
    anchor = null;
  };
  /** The devices as they stand on the page (a folded folder shows none). */
  const order = (): string[] => sections.flatMap((s) => s.cards.map((c) => c.id));

  function open(e: MouseEvent, c: ServerCard): void {
    const card = c as FleetCard;
    if (!picks(e as Keys, pickedCards.length) || !isAdminOn(card.sid)) return openServer(card.id);
    ({ picked, anchor } = pick({ picked, anchor }, order(), card.id, e));
  }

  const oneServer = (list: FleetCard[]): boolean => new Set(list.map((c) => c.sid)).size === 1;
  /** There is somewhere to go: another server of the application that this person does not merely operate. */
  const targetsFor = (list: FleetCard[]): boolean => many && oneServer(list) && servers.list.some((s) => s.id !== list[0].sid && (s.state !== 'ok' || isAdminOn(s.id)));
  const moveOfCard = (id: string) => moves.list.find((m) => m.card === id);
  const moving = (list: FleetCard[]): boolean => list.some((c) => { const m = moveOfCard(c.id); return !!m && activeMove(m); });
  const moveCount = $derived(moveCounts(moves.list));
  const barNote = $derived(!oneServer(pickedCards) && pickedCards.length > 0 ? t('sel.oneServer') : moving(pickedCards) ? t('sel.moving') : '');

  async function cancelMoves(list: FleetCard[]): Promise<void> {
    try {
      for (const c of list) {
        const m = moveOfCard(c.id);
        if (m && cancelable(m)) await cancelMove(m);
      }
    } catch (e) {
      if (!isUnauthorized(e)) showToast(errorText(e));
    }
    await loadMoves();
  }

  /** The items of the menu that act on several devices at once. */
  function manyItems(list: FleetCard[], deleteKey = 'sel.deleteN'): CtxItem[] {
    const items: CtxItem[] = [];
    if (oneServer(list) && groups.some((g) => g.sid === list[0].sid)) items.push({ key: 'folder', label: t('dash.menu.folder'), icon: 'folder-input', onselect: () => (bulkFolder = list) });
    if (list.some((c) => { const m = moveOfCard(c.id); return !!m && cancelable(m); })) items.push({ key: 'mig-cancel', label: t('mig.cancel'), icon: 'x', onselect: () => void cancelMoves(list) });
    else if (targetsFor(list)) items.push({ key: 'migrate', label: t('mig.name'), icon: 'arrow-left-right', disabled: moving(list), onselect: () => (migrating = list) });
    items.push({ key: 'del', label: t(deleteKey, { n: list.length }), icon: 'trash-2', danger: true, separated: true, onselect: () => (bulkDelete = list) });
    return items;
  }

  /** The right click on a folder: all of its devices, the ones of the folders under it too. */
  function folderMenu(e: MouseEvent, ids: string[]): void {
    e.preventDefault();
    const list = cards.filter((c) => ids.includes(c.id) && isAdminOn(c.sid));
    if (list.length === 0) return;
    menu = { x: e.clientX, y: e.clientY, items: [{ key: 'pick', label: t('sel.folderAll'), icon: 'circle-check', onselect: () => (picked = new Set([...picked, ...list.map((c) => c.id)])) }, ...manyItems(list)] };
  }
  /** The devices of a folder section and of the folders under it, of those that are listed. */
  function folderIds(key: string): string[] {
    const under = subtreeIds(groups, Number(key));
    return (shown as FleetCard[]).filter((c) => c.group_id !== null && under.has(c.group_id)).map((c) => c.id);
  }
  /** A click on the header of a folder: with Cmd, Ctrl or Shift it chooses the whole folder, else it folds it. */
  function foldOrPick(e: MouseEvent, key: string): void {
    if ((e.metaKey || e.ctrlKey || e.shiftKey) && /^\d+$/.test(key)) picked = pickAll(picked, folderIds(key).filter((id) => isAdminOn(splitId(id).server || getActiveServer())));
    else fold(key);
  }

  function onKey(e: KeyboardEvent): void {
    // a window, a menu or a field has its own use of these keys
    if (e.defaultPrevented || menu || migrating || progressOpen || bulkDelete || bulkFolder || addOpen || deleting || pickFolderFor) return;
    if ((e.target as Element | null)?.closest?.('input, textarea, select')) return;
    if (e.key === 'Escape' && pickedCards.length > 0) clearPicked();
    else if ((e.metaKey || e.ctrlKey) && e.code === 'KeyA') {
      e.preventDefault();
      picked = new Set(order().filter((id) => isAdminOn(splitId(id).server || getActiveServer())));
    }
  }

  /** Puts several devices of one server into a folder: what it changes in the access is shown once for all of them. */
  async function setCardsGroup(list: FleetCard[], value: number | null): Promise<void> {
    const sid = list[0].sid;
    const groupId = value === null ? null : plainNum(value);
    const s = forServer(sid, api);
    try {
      const lines: string[] = [];
      for (const c of list) {
        const plan = await s.serverSetGroup(c.dev, groupId, true);
        if (plan.impact.length > 0) lines.push(t('fld.impact.server', { name: c.name }), ...impactLines(plan.impact));
      }
      if (lines.length > 0 && !(await confirmAsk({ title: t('fld.impact.title'), text: lines.join('\n'), ok: t('fld.move') }))) return;
      for (const c of list) await s.serverSetGroup(c.dev, groupId);
      clearPicked();
    } catch (e) {
      if (!isUnauthorized(e)) showToast(t('dash.group.setFailed'));
    }
    await loadServer(sid);
  }

  /** The right click on a device: the sessions, the page, the folder and the deletion. */
  function showMenu(e: MouseEvent, c: ServerCard): void {
    e.preventDefault();
    const card = c as FleetCard;
    if (picked.has(card.id) && pickedCards.length > 1) {
      menu = { x: e.clientX, y: e.clientY, items: [...manyItems(pickedCards, 'sel.deleteShort'), { key: 'unpick', label: t('sel.clear'), icon: 'x', separated: true, onselect: clearPicked }] };
      return;
    }
    if (!picked.has(card.id)) clearPicked();
    const items: CtxItem[] = [];
    if (hasModuleFor(card.sid, 'terminal')) items.push({ key: 'term', label: t('dash.menu.terminal'), icon: 'terminal', disabled: !card.online, onselect: () => openIn(card, 'terminal') });
    if (hasModuleFor(card.sid, 'desktop') && rdpOffered(card)) items.push({ key: 'rdp', label: t('dash.menu.rdp'), icon: 'monitor', disabled: !card.online, onselect: () => openIn(card, 'rdp') });
    if (canAssistantFor(card.sid) && assistantOffered(card.os, card.sample)) {
      items.push({ key: 'asst', label: t('dash.menu.asst'), icon: 'life-buoy', disabled: !card.online, onselect: () => openIn(card, 'asst') });
      // whoever may both control and watch gets the second as an item of its own: the window that only shows the picture
      if (hasModuleFor(card.sid, 'assistant') && hasModuleFor(card.sid, 'assistant_view')) items.push({ key: 'asst-watch', label: t('dash.menu.asstWatch'), icon: 'eye', disabled: !card.online, onselect: () => { openTab(card.id, card.name, 'asst', true); setSection('console'); } });
    }
    items.push({ key: 'open', label: t('dash.menu.open'), icon: 'computer', separated: items.length > 0, onselect: () => openServer(card.id) });
    if (isAdminOn(card.sid) && groups.some((g) => g.sid === card.sid)) {
      items.push({ key: 'folder', label: t('dash.menu.folder'), icon: 'folder-input', separated: true, onselect: () => (pickFolderFor = card) });
    }
    if (isAdminOn(card.sid)) {
      const m = moveOfCard(card.id);
      if (m && cancelable(m)) items.push({ key: 'mig-cancel', label: t('mig.cancel'), icon: 'x', separated: true, onselect: () => void cancelMoves([card]) });
      else if (targetsFor([card])) items.push({ key: 'migrate', label: t('mig.name'), icon: 'arrow-left-right', separated: true, disabled: !!m && activeMove(m), onselect: () => (migrating = [card]) });
    }
    if (isAdminOn(card.sid)) items.push({ key: 'del', label: t('dash.deleteServer'), icon: 'trash-2', danger: true, separated: true, onselect: () => deleteCard(card) });
    menu = { x: e.clientX, y: e.clientY, items };
  }

  // the Linager servers where this person may add devices, and the one the window "Add device" is for: the server of the chosen node, else the current one
  const adminServers = $derived(servers.list.filter((s) => s.state === 'ok' && isAdminOn(s.id)));
  const addTarget = $derived.by((): string => {
    const sid = group.startsWith('s:') || group.startsWith('n:') ? group.slice(2) : /^\d+$/.test(group) ? (groups.find((g) => String(g.id) === group)?.sid ?? '') : '';
    if (addFor && adminServers.some((s) => s.id === addFor)) return addFor;
    if (sid && adminServers.some((s) => s.id === sid)) return sid;
    return adminServers.find((s) => s.id === servers.current)?.id ?? adminServers[0]?.id ?? '';
  });
  const hostOf = (sid: string): string => (servers.list.find((s) => s.id === sid)?.address ?? '').replace(/:\d+$/, '').replace(/^\[(.*)\]$/, '$1') || host;

  async function loadWaiting(): Promise<void> {
    let n = 0;
    await Promise.all(adminServers.map(async (s) => {
      try {
        n += (await forServer(s.id, api).enrollments()).length;
      } catch (e) {
        if (!isUnauthorized(e)) n += 0;
      }
    }));
    waiting = n;
  }
  /** The page of a device by its name (the new device of an install over SSH). */
  function openByName(name: string, sid: string): void {
    const c = cards.find((x) => x.sid === sid && x.name === name);
    if (c) openServer(c.id);
  }

  // the row of an agent that waits, chosen in the tray menu
  // the server a row of the tray menu was of is the one the window "Add device" is for
  let addFor = $state('');
  $effect(() => {
    if (!trayAsk.add) return;
    trayAsk.add = false;
    addFor = adminServers.some((s) => s.id === trayAsk.srv) ? trayAsk.srv : '';
    if (addTarget) addOpen = true;
  });
  $effect(() => {
    if (!trayAsk.health) return;
    trayAsk.health = false;
    if (isAdmin()) openHealth(trayAsk.srv);
  });

  onMount(() => {
    const stopFleet = useFleet();
    void loadWaiting();
    void loadAgentFlags();
    const tick = visibleInterval(() => (now = Date.now()), 30_000);
    const poll = visibleInterval(() => void loadAgentFlags(), 30_000);
    const waitTimer = visibleInterval(() => void loadWaiting(), 10_000);
    void loadMoves();
    // often while something moves, else now and then (a move started from another application)
    let idle = 0;
    const moveTimer = visibleInterval(() => {
      if (moves.list.some(activeMove) || ++idle % 5 === 0) void loadMoves();
    }, 3000);
    return () => {
      stopFleet();
      clearInterval(tick);
      clearInterval(poll);
      clearInterval(waitTimer);
      clearInterval(moveTimer);
    };
  });

  /** Puts the device into a folder (a number of the lists). A folder carries access, so the server first says whose access it would change and asks. */
  async function setCardGroup(card: FleetCard, value: string): Promise<void> {
    const groupId = value === '0' ? null : plainNum(Number(value));
    const s = forServer(card.sid, api);
    try {
      const plan = await s.serverSetGroup(card.dev, groupId, true);
      if (plan.impact.length > 0 && !(await confirmAsk({ title: t('fld.impact.title'), text: `${t('fld.impact.server', { name: card.name })}\n${impactLines(plan.impact).join('\n')}`, ok: t('fld.move') }))) return;
      await s.serverSetGroup(card.dev, groupId);
      await loadServer(card.sid);
    } catch (e) {
      if (!isUnauthorized(e)) showToast(t('dash.group.setFailed'));
    }
  }
  let deleting = $state<FleetCard | null>(null);
  const deleteCard = (card: FleetCard): void => {
    deleting = card;
  };
  function openIn(c: ServerCard, kind: 'terminal' | 'rdp' | 'asst', arg = ''): void {
    void native.openWindow(kind, c.id, c.name, nativeWindows, arg);
  }

  const totals = $derived(summarize(cards));
  const counts = $derived({ all: cards.length, bad: cards.filter(isProblem).length, off: cards.filter((c) => !c.online).length });
  const shown = $derived(
    cards.filter((c) => {
      if (filter === 'bad' && !isProblem(c)) return false;
      if (filter === 'off' && c.online) return false;
      if (group.startsWith('s:')) {
        if (c.sid !== group.slice(2)) return false;
      } else if (group.startsWith('n:')) {
        if (c.sid !== group.slice(2) || (c.group_id !== null && knownGroups.has(c.group_id))) return false;
      } else if (group === 'none' ? c.group_id !== null && knownGroups.has(c.group_id) : inGroup && !(c.group_id !== null && inGroup.has(c.group_id))) return false;
      const needle = q.trim().toLowerCase();
      return !needle || `${c.name} ${c.hostname ?? ''} ${c.address}`.toLowerCase().includes(needle);
    }),
  );
  // the filter by a folder includes everything under it
  const inGroup = $derived(group === 'all' || group === 'none' || group.startsWith('s:') || group.startsWith('n:') ? null : subtreeIds(groups, Number(group)));
  const knownGroups = $derived(new Set(groups.map((g) => g.id)));
  // while something is searched for or filtered, every folder is open: nothing that was found stays hidden
  const sections = $derived.by(() => {
    const shut = filter === 'all' && !q.trim() ? closed : new Set<string>();
    return many ? sectionsOfServers(heads.filter((h) => h.state === 'ok'), groups, shown as FleetCard[], group, shut, t('dash.group.none')) : sectionsOf(groups, shown, group, shut, t('dash.group.none'));
  });
  const cpuSpark = $derived.by(() => {
    const online = cards.filter((c) => c.online && c.spark.length > 0);
    if (online.length === 0) return null;
    const n = Math.min(...online.map((c) => c.spark.length));
    return sparkPath(Array.from({ length: n }, (_, i) => online.reduce((a, c) => a + c.spark[c.spark.length - n + i], 0) / online.length), 120, 36);
  });
  const stateIcon = (st: ServerState): string => (st === 'login' ? 'lock' : st === 'down' ? 'wifi-off' : st === 'wait' ? 'clock' : 'triangle-alert');
</script>

<svelte:window onkeydown={onKey} />

<div class="dash" class:with-side={showSide}>
{#if showSide}<DashFolders {groups} {cards} value={group} onselect={setGroup} {heads} onstate={(sid, st) => onserver?.(sid, st)} />{/if}
<div class="dash-main" class:picking={pickedCards.length > 0}>
{#if moves.list.some((m) => m.state !== 'canceled')}
  <button class="banner dash-move" type="button" onclick={() => (progressOpen = true)}>
    <Icon name="arrow-left-right" size={14} />
    <span>{t('mig.line', { done: moveCount.done, total: moveCount.total })}{#if moveCount.waiting > 0} · {t('mig.line.waiting', { n: moveCount.waiting })}{/if}{#if moveCount.failed > 0} · {t('mig.line.failed', { n: moveCount.failed })}{/if}</span>
  </button>
{/if}
{#each healthOf as h (h.sid)}
  <button class="banner dash-health" class:crit={h.level === 'crit'} type="button" onclick={() => openHealth(h.sid)}>
    <Icon name="triangle-alert" size={14} /><span>{#if many}{h.title}:{' '}{/if}{t('health.dash', { n: h.issues.length })}: {h.issues.map((i) => issueText(i, t).title).join(' · ')}</span>
  </button>
{/each}
<section class="tiles" aria-label="Summary">
  <div class="tile tone-{totals.offline > 0 ? 'crit' : 'ok'}">
    <div class="tile-h"><span>{t('dash.tile.online')}</span><Icon name="computer" size={14} /></div>
    <div class="tile-v">{totals.online}<small>/{totals.total}</small></div>
    <div class="tile-s">{t('dash.tile.offline', { n: totals.offline })}</div>
  </div>
  <div class="tile tone-{totals.critical > 0 ? 'crit' : totals.problems > 0 ? 'warn' : 'ok'}">
    <div class="tile-h"><span>{t('dash.tile.attention')}</span><Icon name="triangle-alert" size={14} /></div>
    <div class="tile-v">{totals.problems}</div>
    <div class="tile-s">{t('dash.tile.critical', { n: totals.critical })}</div>
  </div>
  <div class="tile">
    <div class="tile-h"><span>{t('dash.tile.updates')}</span><Icon name="download" size={14} /></div>
    <div class="tile-v">{totals.updates}</div>
    <div class="tile-s">{t('dash.tile.reboot', { n: totals.rebootPending })}</div>
  </div>
  <div class="tile">
    <div class="tile-h"><span>{t('dash.tile.cpu')}</span><Icon name="activity" size={14} /></div>
    <div class="tile-v">{totals.cpuAvg === null ? '—' : Math.round(totals.cpuAvg)}{#if totals.cpuAvg !== null}<small>%</small>{/if}</div>
    <div class="tile-s">{t('dash.tile.cpuSub')}</div>
    {#if cpuSpark}<svg class="spark" viewBox="0 0 120 36" preserveAspectRatio="none" aria-hidden="true"><path class="sa" d={cpuSpark.area} /><path class="sl" d={cpuSpark.line} vector-effect="non-scaling-stroke" /></svg>{/if}
  </div>
</section>

<div class="toolbar">
  <!-- the filters are drawn as the sections of the top bar: a segment, the chosen one on a light fill, the count in grey -->
  <nav class="seg nav-tabs flt-tabs" aria-label={t('dash.filter.all')}>
    {#each [['all', t('dash.filter.all')], ['bad', t('dash.filter.bad')], ['off', t('dash.filter.off')]] as [k, label] (k)}
      <button type="button" class:on={filter === k} aria-pressed={filter === k} onclick={() => (filter = k as typeof filter)}>{label}<em>{counts[k as keyof typeof counts]}</em></button>
    {/each}
  </nav>
  <span class="grow"></span>
  <SearchField id="q" placeholder={t('dash.search')} bind:value={q} />
  {#if addTarget}<button class="btn sm primary" type="button" title={t('asv.openDash')} onclick={() => (addOpen = true)}><Icon name="plus" size={14} />{t('dash.add')}{#if waiting > 0} <span class="badge b-warn">{waiting}</span>{/if}</button>{/if}
  <div class="seg">
    <button type="button" aria-pressed={layout === 'mini'} title={t('dash.layout.mini')} onclick={() => setLayout('mini')}><Icon name="layers" size={14} /></button>
    <button type="button" aria-pressed={layout === 'rows'} title={t('dash.layout.rows')} onclick={() => setLayout('rows')}><Icon name="rows-3" size={14} /></button>
  </div>
</div>

{#each notOk as s (s.id)}
  <div class="sv-line t-{s.state === 'down' || s.state === 'pin' ? 'crit' : 'warn'}"><Icon name={stateIcon(s.state)} size={14} /><b>{s.title}</b><span>{t(`srv.state.${s.state}`)}</span>{#if s.state !== 'wait'}<button class="btn flat sm" type="button" onclick={() => onserver?.(s.id, s.state)}>{t(s.state === 'login' ? 'srv.signin' : s.state === 'down' ? 'srv.retry' : 'srv.check')}</button>{/if}</div>
{/each}

{#if !loaded}
  <div class="empty"><p>{t('dash.loading')}</p></div>
{:else if failed && cards.length === 0}
  <div class="empty"><Icon name="wifi-off" size={26} /><p>{t('dash.err')}</p></div>
{:else if cards.length === 0}
  <div class="empty"><Icon name="computer" size={26} /><p>{t('dash.empty')}</p>{#if addTarget}<button class="btn primary" type="button" onclick={() => (addOpen = true)}><Icon name="plus" size={14} />{t('asv.openDash')}</button>{/if}</div>
{:else if shown.length === 0}
  <div class="empty"><Icon name="search" size={26} /><p>{t('dash.nothing')}</p></div>
{:else if layout === 'rows'}
  <div class="tbl-wrap fill dash-list"><Rows {sections} {now} agents={agentFlags} {picked} moveOf={(id) => moveChip(moveOfCard(id), t)} onmenu={showMenu} onpick={open} onopen={openIn} onfold={foldOrPick} onfoldmenu={(e, key) => /^\d+$/.test(key) && folderMenu(e, folderIds(key))} /></div>
{:else}
  <div class="dash-scroll">
    {#each sections as sec (sec.key)}
 {#if sec.server}<button class="dash-fold dash-srv" type="button" aria-expanded={!sec.server.closed} onclick={() => fold(sec.key)}><Icon name={sec.server.closed ? 'chevron-right' : 'chevron-down'} size={13} /><Icon name="server" size={14} /><span>{sec.server.title}</span><em>{sec.server.count}</em></button>{:else if sec.folder}<button class="dash-fold" style="--d:{sec.folder.depth}" type="button" aria-expanded={!sec.folder.closed} onclick={(e) => foldOrPick(e, sec.key)} oncontextmenu={(e) => /^\d+$/.test(sec.key) && folderMenu(e, folderIds(sec.key))}><Icon name={sec.folder.closed ? 'chevron-right' : 'chevron-down'} size={13} /><Icon name="folder" size={14} /><span>{sec.folder.name}</span><em>{sec.folder.count}</em></button>{/if}
      {#if sec.cards.length > 0}<div class="grid mini-grid" style="--d:{Math.max(0, sec.indent - 1)}">{#each sec.cards as c (c.id)}
        <div class="slot" class:sel={picked.has(c.id)} role="presentation" oncontextmenu={(e) => showMenu(e, c)}>{#if picked.has(c.id)}<span class="pick-mark" aria-hidden="true"><Icon name="check" size={11} /></span>{/if}<Mini card={c} agent={agentFlags[c.id] ?? null} move={moveChip(moveOfCard(c.id), t)} onpick={open} onopen={openIn} /></div>
      {/each}</div>{/if}
    {/each}
  </div>
{/if}
{#if pickedCards.length > 0}
  <SelectionBar count={pickedCards.length} note={barNote} onclear={clearPicked}
    onmigrate={targetsFor(pickedCards) && !moving(pickedCards) ? () => (migrating = pickedCards) : undefined}
    onfolder={oneServer(pickedCards) && groups.some((g) => g.sid === pickedCards[0].sid) ? () => (bulkFolder = pickedCards) : undefined}
    ondelete={() => (bulkDelete = pickedCards)} />
{/if}
</div>
</div>

{#if bulkFolder}
  {@const list = bulkFolder}
  <FolderPickModal title={t('sel.folderTitle', { n: list.length })} folders={groups.filter((g) => g.sid === list[0].sid)} current={-1} noneLabel={t('dash.group.none')} onpick={(id) => { const chosen = list; bulkFolder = null; void setCardsGroup(chosen, id); }} onclose={() => (bulkFolder = null)} />
{/if}

{#if bulkDelete}
  <BulkDeleteModal devices={bulkDelete.map((c) => ({ sid: c.sid, id: c.dev, name: c.name, online: c.online }))} onclose={() => (bulkDelete = null)} ondeleted={() => { const sids = new Set((bulkDelete ?? pickedCards).map((c) => c.sid)); clearPicked(); for (const sid of sids) void loadServer(sid); }} />
{/if}

{#if migrating}
  <MigrateModal devices={migrating} onclose={() => (migrating = null)} onstarted={() => { migrating = null; clearPicked(); void loadMoves().then(() => (progressOpen = true)); }} />
{/if}

{#if progressOpen}
  <MigrateProgress onclose={() => { progressOpen = false; void loadMoves(); }} />
{/if}

{#if pickFolderFor}
  {@const c = pickFolderFor}
  <FolderPickModal title={t('dash.menu.folderTitle', { name: c.name })} folders={groups.filter((g) => g.sid === c.sid)} current={c.group_id} noneLabel={t('dash.group.none')} onpick={(id) => { const card = c; pickFolderFor = null; void setCardGroup(card, id === null ? '0' : String(id)); }} onclose={() => (pickFolderFor = null)} />
{/if}

{#if addOpen}
  <AddServerModal host={hostOf(addTarget)} linager={addTarget} onclose={() => { addOpen = false; addFor = ''; void loadWaiting(); }} onadded={(sid) => { void loadServer(sid); void loadWaiting(); }} onopen={openByName} onauthlost={() => (addOpen = false)} />
{/if}

{#if deleting}
  <DeleteServerModal server={{ id: deleting.dev, name: deleting.name, online: deleting.online }} linager={deleting.sid} onclose={() => (deleting = null)} ondeleted={() => { const gone = deleting; deleting = null; if (gone) { fleet.cards = fleet.cards.filter((c) => c.id !== gone.id); void loadServer(gone.sid); } }} />
{/if}

{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

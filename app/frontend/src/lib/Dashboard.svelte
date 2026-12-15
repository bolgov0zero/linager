<script lang="ts">
  import { onMount } from 'svelte';
  import { api, subscribeLive, type Group, type ServerCard } from './api';
  import { applyMetrics } from './live-cards';
  import { visibleInterval } from './live';
  import DashFolders from './DashFolders.svelte';
  import Icon from './Icon.svelte';
  import { getPref, setPref } from './prefs';
  import { t } from './i18n.svelte';
  import Mini from './Mini.svelte';
  import { native } from './native';
  import Rows from './Rows.svelte';
  import SearchField from './SearchField.svelte';
  import AddServerModal from './addserver/AddServerModal.svelte';
  import { confirmAsk } from './dialogs.svelte';
  import DeleteServerModal from './DeleteServerModal.svelte';
  import FolderPickModal from './FolderPickModal.svelte';
  import { impactLines } from './folder-impact';
  import { foldersWith, sectionsOf, subtreeIds } from './folders';
  import { isUnauthorized } from './errors';
  import ContextMenu, { type CtxItem } from './ContextMenu.svelte';
  import { canAssistant, canControlAssistant, canWatchAssistant, hasModule, isAdmin } from './me.svelte';
  import { showToast } from './toast';
  import { openServer, setSection, trayAsk } from './route.svelte';
  import { issueText } from './settings/health-util';
  import type { HealthIssue } from './api';
  import { openTab } from './console/store.svelte';
  import { assistantOffered, isProblem, levelOf, rdpOffered, sparkPath, summarize, type AgentFlag } from './status';

  let { nativeWindows, host = '' }: { nativeWindows: boolean; /** The address of the Linager server (without the port): the agents connect to it. */ host?: string } = $props();

  type Layout = 'mini' | 'rows';
  const LKEY = 'linager.layout';
  const GKEY = 'linager.dashboard.group';
  const CKEY = 'linager.dashboard.closed';

  let cards = $state<ServerCard[]>([]);
  let groups = $state<Group[]>([]);
  let loaded = $state(false);
  let addOpen = $state(false);
  let pickFolderFor = $state<ServerCard | null>(null);
  // the agents that are older than the Linager server (an administrator): a tag on the card
  let agentFlags = $state<Record<string, AgentFlag>>({});
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  /** Agents that ask to be approved: the badge of the button. */
  let waiting = $state(0);
  let failed = $state(false);
  let now = $state(Date.now());
  let filter = $state<'all' | 'bad' | 'off'>('all');
  // the folder that is shown is kept, so that the page comes back to it after a visit to the Console (and after a restart)
  let group = $state(getPref(GKEY) || 'all');
  function setGroup(v: string): void {
    group = v;
    setPref(GKEY, v);
  }
  let q = $state('');
  // the folders that are closed in the list (the key of a section of dash-groups)
  let closed = $state(new Set<string>(((): string[] => {
    try {
      const v: unknown = JSON.parse(getPref(CKEY) || '[]');
      return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : [];
    } catch {
      return [];
    }
  })()));
  function fold(key: string): void {
    const next = new Set(closed);
    if (!next.delete(key)) next.add(key);
    closed = next;
    setPref(CKEY, JSON.stringify([...next]));
  }
  // what is wrong with the Linager server itself (only an administrator is told)
  let serverHealth = $state<{ level: 'warn' | 'crit'; issues: HealthIssue[] } | null>(null);
  const openHealth = (): void => void native.openWindow('settings', 'server', `${t('st.settings.window')} · Linager`, nativeWindows);
  let layout = $state<Layout>(((): Layout => {
    try {
      const v = getPref(LKEY);
      if (v === 'mini' || v === 'rows') return v;
    } catch {
      // no storage
    }
    return 'mini'; // "cards" (the big cards, gone) too
  })());

  function setLayout(l: Layout): void {
    layout = l;
    setPref(LKEY, l);
  }

  async function load(): Promise<void> {
    try {
      const [d, g] = await Promise.all([api.dashboard(), api.groups()]);
      serverHealth = d.server_health ?? null;
      cards = d.items;
      groups = g;
      if (group !== 'all' && group !== 'none' && !g.some((x) => String(x.id) === group)) setGroup('all'); // the folder was deleted
      // a folder the sidebar does not show any more (nothing of theirs is left in it) is not kept chosen
      if (!isAdmin() && group !== 'all' && group !== 'none' && !foldersWith(g, d.items).some((x) => String(x.id) === group)) setGroup('all');
      failed = false;
    } catch {
      failed = true;
    } finally {
      loaded = true;
    }
  }

  async function loadAgentFlags(): Promise<void> {
    if (!isAdmin()) return;
    try {
      const info = await api.updates();
      const next: Record<string, AgentFlag> = {};
      for (const a of info.agents) if (a.status === 'available' || a.status === 'unsupported') next[a.id] = a.status;
      agentFlags = next;
    } catch {
      // the tags are optional: keep what was there
    }
  }

  /** The right click on a server: the sessions, the page, the folder and the deletion. */
  function showMenu(e: MouseEvent, card: ServerCard): void {
    e.preventDefault();
    const items: CtxItem[] = [];
    if (hasModule('terminal')) items.push({ key: 'term', label: t('dash.menu.terminal'), icon: 'terminal', disabled: !card.online, onselect: () => openIn(card, 'terminal') });
    if (hasModule('desktop') && rdpOffered(card)) items.push({ key: 'rdp', label: t('dash.menu.rdp'), icon: 'monitor', disabled: !card.online, onselect: () => openIn(card, 'rdp') });
    if (canAssistant() && assistantOffered(card.os, card.sample)) {
      items.push({ key: 'asst', label: t('dash.menu.asst'), icon: 'life-buoy', disabled: !card.online, onselect: () => openIn(card, 'asst') });
      // whoever may both control and watch gets the second as an item of its own: the window that only shows the picture
      if (canControlAssistant() && canWatchAssistant()) items.push({ key: 'asst-watch', label: t('dash.menu.asstWatch'), icon: 'eye', disabled: !card.online, onselect: () => { openTab(card.id, card.name, 'asst', true); setSection('console'); } });
    }
    items.push({ key: 'open', label: t('dash.menu.open'), icon: 'computer', separated: items.length > 0, onselect: () => openServer(card.id) });
    if (isAdmin() && groups.length > 0) {
      items.push({ key: 'folder', label: t('dash.menu.folder'), icon: 'folder-input', separated: true, onselect: () => (pickFolderFor = card) });
    }
    if (isAdmin()) items.push({ key: 'del', label: t('dash.deleteServer'), icon: 'trash-2', danger: true, separated: true, onselect: () => deleteCard(card) });
    menu = { x: e.clientX, y: e.clientY, items };
  }

  async function loadWaiting(): Promise<void> {
    try {
      waiting = (await api.enrollments()).length;
    } catch (e) {
      if (!isUnauthorized(e)) waiting = 0;
    }
  }
  /** The page of a server by its name (the new server of an install over SSH). */
  function openByName(name: string): void {
    const c = cards.find((x) => x.name === name);
    if (c) openServer(c.id);
  }

  // the row of an agent that waits, chosen in the tray menu
  $effect(() => {
    if (!trayAsk.add) return;
    trayAsk.add = false;
    if (isAdmin()) addOpen = true;
  });
  $effect(() => {
    if (!trayAsk.health) return;
    trayAsk.health = false;
    if (isAdmin()) openHealth();
  });

  onMount(() => {
    void load();
    if (isAdmin()) void loadWaiting();
    void loadAgentFlags();
    let timer: ReturnType<typeof setTimeout> | undefined;
    // the live stream says that something changed: the list is read again (at most once a second). A measurement of a server is
    // put into its card by itself: reading the whole list for every measurement of every server was most of the traffic.
    const stop = subscribeLive((data) => {
      if (data?.sample !== undefined && applyMetrics(cards, data)) return;
      timer ??= setTimeout(() => {
        timer = undefined;
        void load();
      }, 1000);
    }, ['metrics', 'status', 'dashboard', 'reconnect']);
    const tick = visibleInterval(() => (now = Date.now()), 30_000);
    const poll = visibleInterval(() => {
      void load();
      void loadAgentFlags();
    }, 30_000);
    const waitTimer = visibleInterval(() => isAdmin() && void loadWaiting(), 10_000);
    return () => {
      stop();
      clearInterval(tick);
      clearInterval(poll);
      clearInterval(waitTimer);
    };
  });

  /** Puts the server into a folder. A folder carries access, so the server first says whose access it would change and asks. */
  async function setCardGroup(card: ServerCard, value: string): Promise<void> {
    const groupId = value === '0' ? null : Number(value);
    try {
      const plan = await api.serverSetGroup(card.id, groupId, true);
      if (plan.impact.length > 0 && !(await confirmAsk({ title: t('fld.impact.title'), text: `${t('fld.impact.server', { name: card.name })}\n${impactLines(plan.impact).join('\n')}`, ok: t('fld.move') }))) return;
      await api.serverSetGroup(card.id, groupId);
      cards = cards.map((c) => (c.id === card.id ? { ...c, group_id: groupId } : c));
    } catch (e) {
      if (!isUnauthorized(e)) showToast(t('dash.group.setFailed'));
    }
  }
  let deleting = $state<ServerCard | null>(null);
  const deleteCard = (card: ServerCard): void => {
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
      if (group === 'none' ? c.group_id !== null && knownGroups.has(c.group_id) : inGroup && !(c.group_id !== null && inGroup.has(c.group_id))) return false;
      const needle = q.trim().toLowerCase();
      return !needle || `${c.name} ${c.hostname ?? ''} ${c.address}`.toLowerCase().includes(needle);
    }),
  );
  // the filter by a folder includes everything under it
  const inGroup = $derived(group === 'all' || group === 'none' ? null : subtreeIds(groups, Number(group)));
  const knownGroups = $derived(new Set(groups.map((g) => g.id)));
  // while something is searched for or filtered, every folder is open: nothing that was found stays hidden
  const sections = $derived(sectionsOf(groups, shown, group, filter === 'all' && !q.trim() ? closed : new Set<string>(), t('dash.group.none')));
  const cpuSpark = $derived.by(() => {
    const online = cards.filter((c) => c.online && c.spark.length > 0);
    if (online.length === 0) return null;
    const n = Math.min(...online.map((c) => c.spark.length));
    return sparkPath(Array.from({ length: n }, (_, i) => online.reduce((a, c) => a + c.spark[c.spark.length - n + i], 0) / online.length), 120, 36);
  });
</script>

<div class="dash" class:with-side={groups.length > 0}>
{#if groups.length > 0}<DashFolders {groups} {cards} value={group} onselect={setGroup} />{/if}
<div class="dash-main">
{#if serverHealth}
  <button class="banner dash-health" class:crit={serverHealth.level === 'crit'} type="button" onclick={openHealth}>
    <Icon name="triangle-alert" size={14} /><span>{t('health.dash', { n: serverHealth.issues.length })}: {serverHealth.issues.map((i) => issueText(i, t).title).join(' · ')}</span>
  </button>
{/if}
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
  {#if isAdmin()}<button class="btn sm primary" type="button" title={t('asv.openDash')} onclick={() => (addOpen = true)}><Icon name="plus" size={14} />{t('dash.add')}{#if waiting > 0} <span class="badge b-warn">{waiting}</span>{/if}</button>{/if}
  <div class="seg">
    <button type="button" aria-pressed={layout === 'mini'} title={t('dash.layout.mini')} onclick={() => setLayout('mini')}><Icon name="layers" size={14} /></button>
    <button type="button" aria-pressed={layout === 'rows'} title={t('dash.layout.rows')} onclick={() => setLayout('rows')}><Icon name="rows-3" size={14} /></button>
  </div>
</div>

{#if !loaded}
  <div class="empty"><p>{t('dash.loading')}</p></div>
{:else if failed && cards.length === 0}
  <div class="empty"><Icon name="wifi-off" size={26} /><p>{t('dash.err')}</p></div>
{:else if cards.length === 0}
  <div class="empty"><Icon name="computer" size={26} /><p>{t('dash.empty')}</p>{#if isAdmin()}<button class="btn primary" type="button" onclick={() => (addOpen = true)}><Icon name="plus" size={14} />{t('asv.openDash')}</button>{/if}</div>
{:else if shown.length === 0}
  <div class="empty"><Icon name="search" size={26} /><p>{t('dash.nothing')}</p></div>
{:else if layout === 'rows'}
  <div class="tbl-wrap fill dash-list"><Rows {sections} {now} agents={agentFlags} onmenu={showMenu} onopen={openIn} onfold={fold} /></div>
{:else}
  <div class="dash-scroll">
    {#each sections as sec (sec.key)}
      {#if sec.folder}<button class="dash-fold" style="--d:{sec.folder.depth}" type="button" aria-expanded={!sec.folder.closed} onclick={() => fold(sec.key)}><Icon name={sec.folder.closed ? 'chevron-right' : 'chevron-down'} size={13} /><Icon name="folder" size={14} /><span>{sec.folder.name}</span><em>{sec.folder.count}</em></button>{/if}
      {#if sec.cards.length > 0}<div class="grid mini-grid" style="--d:{Math.max(0, sec.indent - 1)}">{#each sec.cards as c (c.id)}
        <div class="slot" role="presentation" oncontextmenu={(e) => showMenu(e, c)}><Mini card={c} agent={agentFlags[c.id] ?? null} onopen={openIn} /></div>
      {/each}</div>{/if}
    {/each}
  </div>
{/if}
</div>
</div>

{#if pickFolderFor}
  {@const c = pickFolderFor}
  <FolderPickModal title={t('dash.menu.folderTitle', { name: c.name })} folders={groups} current={c.group_id} noneLabel={t('dash.group.none')} onpick={(id) => { pickFolderFor = null; void setCardGroup(c, id === null ? '0' : String(id)); }} onclose={() => (pickFolderFor = null)} />
{/if}

{#if addOpen}
  <AddServerModal {host} onclose={() => { addOpen = false; void loadWaiting(); }} onadded={() => { void load(); void loadWaiting(); }} onopen={openByName} onauthlost={() => (addOpen = false)} />
{/if}

{#if deleting}
  <DeleteServerModal server={deleting} onclose={() => (deleting = null)} ondeleted={() => { const gone = deleting; deleting = null; if (gone) cards = cards.filter((c) => c.id !== gone.id); void load(); }} />
{/if}

{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

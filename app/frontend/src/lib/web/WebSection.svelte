<script lang="ts">
  import { visibleInterval } from '../live';
  import { onMount } from 'svelte';
  import SideGrip from '../SideGrip.svelte';
  import { side } from '../side-width.svelte';
  import { api, forServer, type ResourceKind, type UserRow } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import { errorText } from '../errors';
  import { cardId, mapNum } from '../fleet';
  import { fleet, listedServers, useFleet } from '../fleet.svelte';
  import { buildTree, flatten, subtreeIds, type FolderNode } from '../folders';
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { isAdmin, isAdminOn } from '../me.svelte';
  import SearchField from '../SearchField.svelte';
  import { servers as known, type ServerState } from '../servers.svelte';
  import { showToast } from '../toast';
  import { checkWeb, dropWeb, loadWeb, putWeb, web, type WebRes } from './store.svelte';
  import { levelOf, matches, stateText } from './web';
  import WebForm from './WebForm.svelte';

  // The section "Web": on the left the servers whose intermediary is on, in their folders; on the right the web resources. With several
  // Linager servers open each one is the top of its own tree. An administrator adds, changes and removes the resources of the servers
  // where they are one; an operator sees the ones it was given and opens them.
  let { onopen, onserver }: {
    onopen: (r: WebRes) => void;
    /** The action of a server that is not signed in: sign in, retry, check its certificate. */
    onserver?: (sid: string, state: ServerState) => void;
  } = $props();

  type Sel = { t: 'all' } | { t: 'folder'; id: number } | { t: 'server'; id: string } | { t: 'linager'; sid: string };
  type Srv = { id: string; name: string; group_id: number | null; online: boolean; sid: string };
  let sel = $state<Sel>({ t: 'all' });
  let q = $state('');
  let kind = $state<'all' | ResourceKind>('all');
  const mixed = $derived(web.list.some((r) => r.kind === 'tcp') && web.list.some((r) => r.kind !== 'tcp'));
  const groups = $derived(fleet.groups);
  const many = $derived(known.list.length > 1);
  let servers = $state<Srv[]>([]);
  let users = $state<Record<string, UserRow[]>>({});
  let collapsed = $state<Record<string, boolean>>({});
  let form = $state<{ r: WebRes | null } | null>(null);
  let checking = $state(false);
  const admin = $derived(known.list.some((s) => s.state === 'ok' && isAdminOn(s.id)));

  /** What is read for the sidebar of one server: the devices with the intermediary on (administrators) and the names of the operators. */
  async function loadSide(): Promise<void> {
    const next: Srv[] = [];
    const names: Record<string, UserRow[]> = {};
    await Promise.all(listedServers().map(async (sid) => {
      if (!isAdminOn(sid)) return;
      try {
        const a = forServer(sid, api);
        names[sid] = (await a.users()).users;
        for (const s of (await a.serversAll()).filter((x) => x.proxy_enabled)) next.push({ id: cardId(sid, s.id), name: s.name, group_id: s.group_id === null ? null : mapNum(sid, s.group_id), online: s.online, sid });
      } catch {
        // the lists of the sidebar are an addition: the resources themselves are loaded
      }
    }));
    servers = next;
    users = names;
  }

  onMount(() => {
    const stopFleet = useFleet(); // the folders of every server
    void loadWeb();
    void loadSide();
    const poll = visibleInterval(() => void loadWeb(), 30_000);
    return () => {
      stopFleet();
      clearInterval(poll);
    };
  });
  // a server came or went: its resources are read again
  $effect(() => {
    void listedServers().join();
    void loadWeb();
    void loadSide();
  });

  /** The devices of the sidebar: the ones with the intermediary on (administrators), and every device a resource goes through. */
  const srvs = $derived.by((): Srv[] => {
    const m = new Map(servers.map((s) => [s.id, s]));
    for (const r of web.list) if (!m.has(r.server_id)) m.set(r.server_id, { id: r.server_id, name: r.server_name, group_id: r.group_id, online: r.online, sid: r.sid });
    return [...m.values()].sort((a, b) => a.name.localeCompare(b.name));
  });
  const folderIds = $derived(sel.t === 'folder' ? subtreeIds(groups, sel.id) : null);
  const inGroup = (id: number | null): boolean => (sel.t === 'folder' ? id !== null && !!folderIds?.has(id) : false);
  const shown = $derived(web.list.filter((r) => (sel.t === 'all' || (sel.t === 'linager' ? r.sid === sel.sid : sel.t === 'server' ? r.server_id === sel.id : inGroup(r.group_id))) && matches(r, q) && (!mixed || kind === 'all' || (r.kind === 'tcp') === (kind === 'tcp'))));
  const countOf = (pred: (r: WebRes) => boolean): number => web.list.filter(pred).length;

  type Row = { k: 'f'; node: FolderNode; n: number } | { k: 's'; s: Srv; depth: number };
  /** The folders and devices of one Linager server (`sid` undefined: of the only one). */
  function rowsOf(sid: string | undefined, base: number): Row[] {
    const out: Row[] = [];
    const gs = groups.filter((g) => !sid || g.sid === sid);
    const ss = srvs.filter((s) => !sid || s.sid === sid);
    const known = new Set(gs.map((g) => g.id));
    const walk = (nodes: FolderNode[]): void => {
      for (const n of nodes) {
        const ids = subtreeIds(gs, n.id);
        const inside = ss.filter((s) => s.group_id !== null && ids.has(s.group_id));
        if (inside.length === 0) continue;
        out.push({ k: 'f', node: { ...n, depth: n.depth + base }, n: countOf((r) => r.group_id !== null && ids.has(r.group_id)) });
        if (!collapsed['f' + n.id]) {
          for (const s of ss) if (s.group_id === n.id) out.push({ k: 's', s, depth: n.depth + base + 1 });
          walk(n.children);
        }
      }
    };
    walk(buildTree(gs));
    for (const s of ss) if (s.group_id === null || !known.has(s.group_id)) out.push({ k: 's', s, depth: base });
    return out;
  }
  const title = $derived(sel.t === 'all' ? t('web.all') : sel.t === 'linager' ? (known.list.find((s) => sel.t === 'linager' && s.id === sel.sid)?.title ?? '') : sel.t === 'server' ? (srvs.find((s) => sel.t === 'server' && s.id === sel.id)?.name ?? '') : sel.t === 'folder' ? (flatten(groups).find((n) => sel.t === 'folder' && n.id === sel.id)?.path ?? '') : '');
  const opName = (r: WebRes, id: number): string => users[r.sid]?.find((u) => u.id === id)?.login ?? '?';
  const folderOf = (id: number | null): string => (id === null ? '' : (groups.find((g) => g.id === id)?.name ?? ''));
  /** The Linager server where a resource is made: the one of the chosen node, else the current one if the person administers it. */
  const addSid = $derived.by((): string => {
    const c = sel;
    const sid = c.t === 'linager' ? c.sid : c.t === 'server' ? (srvs.find((s) => s.id === c.id)?.sid ?? '') : c.t === 'folder' ? (groups.find((g) => g.id === c.id)?.sid ?? '') : '';
    const ok = known.list.filter((s) => s.state === 'ok' && isAdminOn(s.id));
    return ok.find((s) => s.id === sid)?.id ?? ok.find((s) => s.id === known.current)?.id ?? ok[0]?.id ?? '';
  });
  const stateIcon = (st: ServerState): string => (st === 'login' ? 'lock' : st === 'down' ? 'wifi-off' : st === 'wait' ? 'clock' : 'triangle-alert');
  const nodeCount = (sid: string): number => countOf((r) => r.sid === sid);

  async function check(): Promise<void> {
    checking = true;
    try {
      await checkWeb();
      showToast(t('web.checked'));
    } catch (e) {
      showToast(errorText(e));
    } finally {
      checking = false;
    }
  }
  function saved(r: WebRes): void {
    putWeb(r);
    form = null;
    showToast(t('web.saved', { name: r.name }));
  }
  async function remove(r: WebRes): Promise<void> {
    if (!(await confirmAsk({ title: t('web.del.title', { name: r.name }), text: t('web.del.text'), ok: t('web.delete'), danger: true }))) return;
    try {
      await forServer(r.sid, api).webDelete(r.rid);
      dropWeb(r.id);
      form = null;
      showToast(t('web.deleted', { name: r.name }));
    } catch (e) {
      showToast(errorText(e));
    }
  }
</script>

<div class="web">
  <aside class="con-side" style:width="{side.w}px">
    <div class="con-head"><Icon name="computer" size={14} />{t('web.servers')}</div>
    <div class="con-list">
      <button class="con-srv" class:on={sel.t === 'all'} type="button" onclick={() => (sel = { t: 'all' })}><Icon name="waypoints" size={14} /><span class="nm">{t('web.all')}</span><em>{web.list.length}</em></button>
      {#snippet tree(sid: string | undefined, base: number)}
        {#each rowsOf(sid, base) as e (e.k === 'f' ? 'f' + e.node.id : 's' + e.s.id)}
          {#if e.k === 'f'}
            <div class="con-fo" class:on={sel.t === 'folder' && sel.id === e.node.id} style="--d:{e.node.depth}">
              <button class="cv" type="button" aria-label={t('web.fold')} onclick={() => (collapsed['f' + e.node.id] = !collapsed['f' + e.node.id])}><Icon name={collapsed['f' + e.node.id] ? 'chevron-right' : 'chevron-down'} size={13} /></button>
              <button class="nm" type="button" onclick={() => (sel = { t: 'folder', id: e.node.id })}><span>{e.node.name}</span><em>{e.n}</em></button>
            </div>
          {:else}
            <button class="con-srv" class:on={sel.t === 'server' && sel.id === e.s.id} class:off={!e.s.online} style="--d:{e.depth}" type="button" onclick={() => (sel = { t: 'server', id: e.s.id })}><span class="dot" class:off={!e.s.online}></span><span class="nm">{e.s.name}</span><em>{countOf((r) => r.server_id === e.s.id)}</em></button>
          {/if}
        {/each}
      {/snippet}
      {#if many}
        {#each known.list as h (h.id)}
          <div class="sv-blk">
            {#if h.state === 'ok'}
              <div class="sv-node" class:on={sel.t === 'linager' && sel.sid === h.id}>
                <button class="cv" type="button" aria-label={t('web.fold')} aria-expanded={!collapsed['s' + h.id]} onclick={() => (collapsed['s' + h.id] = !collapsed['s' + h.id])}><Icon name={collapsed['s' + h.id] ? 'chevron-right' : 'chevron-down'} size={13} /></button>
                <button class="nm" type="button" onclick={() => (sel = { t: 'linager', sid: h.id })}><Icon name="server" size={14} /><span>{h.title}</span><em>{nodeCount(h.id)}</em></button>
              </div>
              {#if !collapsed['s' + h.id]}{@render tree(h.id, 1)}{/if}
            {:else}
              <div class="sv-node bad t-{h.state === 'down' || h.state === 'pin' ? 'crit' : 'warn'}">
                <span class="cv"></span>
                <button class="nm" type="button" title={t(`srv.state.${h.state}`)}><Icon name="server" size={14} /><span>{h.title}</span><span class="stic" title={t(`srv.state.${h.state}`)}><Icon name={stateIcon(h.state)} size={14} /></span></button>
                {#if h.state !== 'wait'}<button class="btn icon ghost sv-ab" type="button" title={t(h.state === 'login' ? 'srv.signin' : h.state === 'down' ? 'srv.retry' : 'srv.check')} aria-label={t(h.state === 'login' ? 'srv.signin' : h.state === 'down' ? 'srv.retry' : 'srv.check')} onclick={() => onserver?.(h.id, h.state)}><Icon name={h.state === 'login' ? 'log-in' : h.state === 'down' ? 'refresh-cw' : 'shield-check'} size={15} /></button>{/if}
              </div>
            {/if}
          </div>
        {/each}
      {:else}
        {@render tree(undefined, 0)}
      {/if}
    </div>
    <div class="con-foot note">{admin ? t('web.foot.admin') : t('web.foot.op')}</div>
    <SideGrip />
  </aside>
  <section class="web-main">
    <div class="web-head">
      <h3>{title}<em>{shown.length}</em></h3>
      <button class="btn sm icon" type="button" disabled={checking || web.list.length === 0} title={t('web.check.title')} aria-label={t('web.check.title')} onclick={() => void check()}><Icon name="refresh-cw" size={14} /></button>
      {#if mixed}
        <span class="seg sm" role="group" aria-label={t('web.col.kind')}>
          <button type="button" aria-pressed={kind === 'all'} onclick={() => (kind = 'all')}>{t('web.kind.all')}</button>
          <button type="button" aria-pressed={kind === 'web'} onclick={() => (kind = 'web')}>{t('web.kind.web')}</button>
          <button type="button" aria-pressed={kind === 'tcp'} onclick={() => (kind = 'tcp')}>TCP</button>
        </span>
      {/if}
      <span class="grow"></span>
      <div class="web-find"><SearchField placeholder={t('web.search')} bind:value={q} /></div>
      {#if addSid}<button class="btn sm primary" type="button" title={t('web.add.title')} onclick={() => (form = { r: null })}><Icon name="plus" size={14} />{t('web.add')}</button>{/if}
      <div class="sub"><Icon name="info" size={13} />{admin ? t('web.sub.admin') : t('web.sub.op')}</div>
    </div>
    <div class="web-body">
      {#if !web.loaded}<p class="dim pad">{t('dash.loading')}</p>
      {:else if web.failed && web.list.length === 0}<p class="dim pad">{t('web.loadFailed')}</p>
      {:else if web.list.length === 0}
        <div class="empty big"><Icon name={admin ? 'waypoints' : 'lock'} size={32} /><h3>{admin ? t('web.empty.title') : t('web.empty.opTitle')}</h3><p>{admin ? t('web.empty.text') : t('web.empty.opText')}</p>{#if admin}<button class="btn primary" type="button" onclick={() => (form = { r: null })}><Icon name="plus" size={14} />{t('web.empty.add')}</button>{/if}</div>
      {:else if shown.length === 0}
        <div class="empty big"><Icon name="search" size={28} /><h3>{t('web.none.title')}</h3><p>{q ? t('web.none.search') : t('web.none.server')}</p>{#if addSid && !q}<button class="btn primary" type="button" onclick={() => (form = { r: null })}><Icon name="plus" size={14} />{t('web.empty.add')}</button>{/if}</div>
      {:else}
        <div class="tbl-wrap"><table class="tbl web-tbl"><thead><tr><th>{t('web.col.resource')}</th><th>{t('web.col.kind')}</th><th>{t('web.col.server')}</th><th>{t('web.col.state')}</th>{#if admin}<th>{t('web.col.access')}</th>{/if}<th></th></tr></thead>
          <tbody>
            {#each shown as r (r.id)}
              {@const st = stateText(r)}
              <tr class="wr" onclick={() => onopen(r)}>
                <td><div class="rc"><span class="rtile"><Icon name={r.icon} size={16} /></span><span class="rn"><b>{r.name}</b><span class="ad">{r.address}</span></span></div></td>
                <td><span class="badge {r.kind === 'tcp' ? 'b-info' : 'b-mute'}">{r.kind === 'tcp' ? 'TCP' : t('web.kind.web')}</span></td>
                <td><span class="sb" title={t('web.route.via', { server: r.server_name })}><span class="dot" class:off={!r.online}></span>{r.server_name}{#if folderOf(r.group_id)}<span class="sb-fp">{folderOf(r.group_id)}</span>{/if}</span></td>
                <td><div class="av" title={r.kind === 'tcp' ? r.address : `GET ${r.address}`}><span class="dot {levelOf(r)}"></span><span><b>{st.name}</b><small>{st.sub}</small></span></div></td>
                {#if admin}<td>{#if r.access.length === 0}<span class="web-acc none" title={t('web.access.none')}>{t('web.access.admins')}</span>{:else}<span class="web-acc" title={r.access.map((x) => opName(r, x)).join(', ')}>{r.access.slice(0, 2).map((x) => opName(r, x)).join(', ')}{#if r.access.length > 2}<em>+{r.access.length - 2}</em>{/if}</span>{/if}</td>{/if}
                <td class="ac"><div class="acw"><button class="btn sm icon" type="button" title={t('web.open')} aria-label={t('web.open')} onclick={(ev) => { ev.stopPropagation(); onopen(r); }}><Icon name={r.kind === 'tcp' ? 'plug' : 'waypoints'} size={14} /></button>
                  {#if isAdminOn(r.sid)}<span class="ra"><button class="btn xs" type="button" title={t('web.edit')} aria-label={t('web.edit')} onclick={(ev) => { ev.stopPropagation(); form = { r }; }}><Icon name="pencil" size={14} /></button><button class="btn xs dng" type="button" title={t('web.delete')} aria-label={t('web.delete')} onclick={(ev) => { ev.stopPropagation(); void remove(r); }}><Icon name="trash-2" size={14} /></button></span>{/if}</div></td>
              </tr>
            {/each}
          </tbody></table></div>
        <p class="web-note"><Icon name="info" size={13} /><span>{t('web.note')}</span></p>
      {/if}
    </div>
  </section>
</div>
{#if form}<WebForm resource={form.r} linager={form.r?.sid ?? addSid} onclose={() => (form = null)} onsaved={saved} ondelete={(r) => void remove(r)} />{/if}

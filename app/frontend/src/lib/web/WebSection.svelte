<script lang="ts">
  import { visibleInterval } from '../live';
  import { onMount } from 'svelte';
  import SideGrip from '../SideGrip.svelte';
  import { side } from '../side-width.svelte';
  import { api, type Group, type ResourceKind, type UserRow, type WebResource } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import { errorText } from '../errors';
  import { buildTree, flatten, subtreeIds, type FolderNode } from '../folders';
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { isAdmin } from '../me.svelte';
  import SearchField from '../SearchField.svelte';
  import { showToast } from '../toast';
  import { checkWeb, dropWeb, loadWeb, putWeb, web } from './store.svelte';
  import { levelOf, matches, stateText } from './web';
  import WebForm from './WebForm.svelte';

  // The section "Web": on the left the servers whose intermediary is on, in their folders; on the right the web resources.
  // An administrator adds, changes and removes them; an operator sees the ones it was given and opens them.
  let { onopen }: { onopen: (r: WebResource) => void } = $props();

  type Sel = { t: 'all' } | { t: 'folder'; id: number } | { t: 'server'; id: string };
  type Srv = { id: string; name: string; group_id: number | null; online: boolean };
  let sel = $state<Sel>({ t: 'all' });
  let q = $state('');
  let kind = $state<'all' | ResourceKind>('all');
  const mixed = $derived(web.list.some((r) => r.kind === 'tcp') && web.list.some((r) => r.kind !== 'tcp'));
  let groups = $state<Group[]>([]);
  let servers = $state<Srv[]>([]);
  let users = $state<UserRow[]>([]);
  let collapsed = $state<Record<string, boolean>>({});
  let form = $state<{ r: WebResource | null } | null>(null);
  let checking = $state(false);
  const admin = isAdmin();

  onMount(() => {
    void loadWeb();
    void (async () => {
      try {
        groups = await api.groups();
        if (admin) {
          users = (await api.users()).users;
          servers = (await api.serversAll()).filter((s) => s.proxy_enabled);
        }
      } catch {
        // the lists of the sidebar are an addition: the resources themselves are loaded
      }
    })();
    const poll = visibleInterval(() => void loadWeb(), 30_000);
    return () => clearInterval(poll);
  });

  /** The servers of the sidebar: the ones with the intermediary on (administrators), and every server a resource goes through. */
  const srvs = $derived.by((): Srv[] => {
    const m = new Map(servers.map((s) => [s.id, s]));
    for (const r of web.list) if (!m.has(r.server_id)) m.set(r.server_id, { id: r.server_id, name: r.server_name, group_id: r.group_id, online: r.online });
    return [...m.values()].sort((a, b) => a.name.localeCompare(b.name));
  });
  const folderIds = $derived(sel.t === 'folder' ? subtreeIds(groups, sel.id) : null);
  const inGroup = (id: number | null): boolean => (sel.t === 'folder' ? id !== null && !!folderIds?.has(id) : false);
  const shown = $derived(web.list.filter((r) => (sel.t === 'all' || (sel.t === 'server' ? r.server_id === sel.id : inGroup(r.group_id))) && matches(r, q) && (!mixed || kind === 'all' || (r.kind === 'tcp') === (kind === 'tcp'))));
  const countOf = (pred: (r: WebResource) => boolean): number => web.list.filter(pred).length;

  type Row = { k: 'f'; node: FolderNode; n: number } | { k: 's'; s: Srv; depth: number };
  const rows = $derived.by((): Row[] => {
    const out: Row[] = [];
    const known = new Set(groups.map((g) => g.id));
    const walk = (nodes: FolderNode[]): void => {
      for (const n of nodes) {
        const ids = subtreeIds(groups, n.id);
        const inside = srvs.filter((s) => s.group_id !== null && ids.has(s.group_id));
        if (inside.length === 0) continue;
        out.push({ k: 'f', node: n, n: countOf((r) => r.group_id !== null && ids.has(r.group_id)) });
        if (!collapsed['f' + n.id]) {
          for (const s of srvs) if (s.group_id === n.id) out.push({ k: 's', s, depth: n.depth + 1 });
          walk(n.children);
        }
      }
    };
    walk(buildTree(groups));
    for (const s of srvs) if (s.group_id === null || !known.has(s.group_id)) out.push({ k: 's', s, depth: 0 });
    return out;
  });
  const title = $derived(sel.t === 'all' ? t('web.all') : sel.t === 'server' ? (srvs.find((s) => sel.t === 'server' && s.id === sel.id)?.name ?? '') : sel.t === 'folder' ? (flatten(groups).find((n) => sel.t === 'folder' && n.id === sel.id)?.path ?? '') : '');
  const opName = (id: number): string => users.find((u) => u.id === id)?.login ?? '?';
  const folderOf = (id: number | null): string => (id === null ? '' : (groups.find((g) => g.id === id)?.name ?? ''));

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
  function saved(r: WebResource): void {
    putWeb(r);
    form = null;
    showToast(t('web.saved', { name: r.name }));
  }
  async function remove(r: WebResource): Promise<void> {
    if (!(await confirmAsk({ title: t('web.del.title', { name: r.name }), text: t('web.del.text'), ok: t('web.delete'), danger: true }))) return;
    try {
      await api.webDelete(r.id);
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
      {#each rows as e (e.k === 'f' ? 'f' + e.node.id : 's' + e.s.id)}
        {#if e.k === 'f'}
          <div class="con-fo" class:on={sel.t === 'folder' && sel.id === e.node.id} style="--d:{e.node.depth}">
            <button class="cv" type="button" aria-label={t('web.fold')} onclick={() => (collapsed['f' + e.node.id] = !collapsed['f' + e.node.id])}><Icon name={collapsed['f' + e.node.id] ? 'chevron-right' : 'chevron-down'} size={13} /></button>
            <button class="nm" type="button" onclick={() => (sel = { t: 'folder', id: e.node.id })}><span>{e.node.name}</span><em>{e.n}</em></button>
          </div>
        {:else}
          <button class="con-srv" class:on={sel.t === 'server' && sel.id === e.s.id} class:off={!e.s.online} style="--d:{e.depth}" type="button" onclick={() => (sel = { t: 'server', id: e.s.id })}><span class="dot" class:off={!e.s.online}></span><span class="nm">{e.s.name}</span><em>{countOf((r) => r.server_id === e.s.id)}</em></button>
        {/if}
      {/each}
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
      {#if admin}<button class="btn sm primary" type="button" title={t('web.add.title')} onclick={() => (form = { r: null })}><Icon name="plus" size={14} />{t('web.add')}</button>{/if}
      <div class="sub"><Icon name="info" size={13} />{admin ? t('web.sub.admin') : t('web.sub.op')}</div>
    </div>
    <div class="web-body">
      {#if !web.loaded}<p class="dim pad">{t('dash.loading')}</p>
      {:else if web.failed && web.list.length === 0}<p class="dim pad">{t('web.loadFailed')}</p>
      {:else if web.list.length === 0}
        <div class="empty big"><Icon name={admin ? 'waypoints' : 'lock'} size={32} /><h3>{admin ? t('web.empty.title') : t('web.empty.opTitle')}</h3><p>{admin ? t('web.empty.text') : t('web.empty.opText')}</p>{#if admin}<button class="btn primary" type="button" onclick={() => (form = { r: null })}><Icon name="plus" size={14} />{t('web.empty.add')}</button>{/if}</div>
      {:else if shown.length === 0}
        <div class="empty big"><Icon name="search" size={28} /><h3>{t('web.none.title')}</h3><p>{q ? t('web.none.search') : t('web.none.server')}</p>{#if admin && !q}<button class="btn primary" type="button" onclick={() => (form = { r: null })}><Icon name="plus" size={14} />{t('web.empty.add')}</button>{/if}</div>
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
                {#if admin}<td>{#if r.access.length === 0}<span class="web-acc none" title={t('web.access.none')}>{t('web.access.admins')}</span>{:else}<span class="web-acc" title={r.access.map(opName).join(', ')}>{r.access.slice(0, 2).map(opName).join(', ')}{#if r.access.length > 2}<em>+{r.access.length - 2}</em>{/if}</span>{/if}</td>{/if}
                <td class="ac"><div class="acw"><button class="btn sm icon" type="button" title={t('web.open')} aria-label={t('web.open')} onclick={(ev) => { ev.stopPropagation(); onopen(r); }}><Icon name={r.kind === 'tcp' ? 'plug' : 'waypoints'} size={14} /></button>
                  {#if admin}<span class="ra"><button class="btn xs" type="button" title={t('web.edit')} aria-label={t('web.edit')} onclick={(ev) => { ev.stopPropagation(); form = { r }; }}><Icon name="pencil" size={14} /></button><button class="btn xs dng" type="button" title={t('web.delete')} aria-label={t('web.delete')} onclick={(ev) => { ev.stopPropagation(); void remove(r); }}><Icon name="trash-2" size={14} /></button></span>{/if}</div></td>
              </tr>
            {/each}
          </tbody></table></div>
        <p class="web-note"><Icon name="info" size={13} /><span>{t('web.note')}</span></p>
      {/if}
    </div>
  </section>
</div>
{#if form}<WebForm resource={form.r} onclose={() => (form = null)} onsaved={saved} ondelete={(r) => void remove(r)} />{/if}

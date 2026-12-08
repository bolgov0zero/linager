<script lang="ts">
  import { onMount } from 'svelte';
  import { virtApi, type ServerDetail, type VirtList, type VirtMachine, type VirtNode } from '../api';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { confirmAsk } from '../dialogs.svelte';
  import { errorText, unavailable } from '../docker-util';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import SearchField from '../SearchField.svelte';
  import { fmtBytes, fmtUptime, meter } from '../status';
  import VirtModal from './VirtModal.svelte';
  import { ACTION_ICON, actionsFor, isBusy, isDanger, matches, memPct, needsAsk, stateKey, stateTone, type VirtAction } from './virt-util';

  let { s }: { s: ServerDetail } = $props();

  let list = $state<VirtList | null>(null);
  let loadState = $state<'loading' | 'ready' | 'offline' | 'disabled' | 'error'>('loading');
  let loadError = $state('');
  let kind = $state<'all' | 'vm' | 'lxc'>('all');
  let query = $state('');
  let open = $state<{ id: string; tab: 'info' | 'snaps' } | null>(null);
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  let note = $state<{ text: string; bad: boolean } | null>(null);
  let noteTimer: ReturnType<typeof setTimeout> | undefined;
  let updated = $state('');
  let sending = $state<string | null>(null);
  let seq = 0;
  // the failures of tasks that have been told already
  const told = new Set<string>();

  const sid = $derived(s.id);
  const locked = $derived(!s.online || loadState === 'offline' || loadState === 'disabled');
  const hv = $derived(list?.platform === 'hyperv');
  const real = $derived((list?.machines ?? []).filter((m) => m.state !== 'template'));
  const found = $derived(list ? list.machines.filter((m) => matches(m, list!.platform, kind, query)) : []);
  const opened = $derived(list?.machines.find((m) => m.id === open?.id) ?? null);
  const working = $derived((list?.machines ?? []).filter(isBusy));
  const units = $derived({ d: t('unit.d'), h: t('unit.h'), min: t('unit.min') });
  const every = $derived(hv ? 10_000 : 5000);

  function say(text: string, bad = false): void {
    note = { text, bad };
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => (note = null), bad ? 8000 : 4000);
  }

  let loading = false;
  async function refresh(): Promise<void> {
    const my = ++seq;
    loading = true;
    try {
      const data = await virtApi.list(sid);
      if (my !== seq) return;
      if (data.available === false) return void (loadState = 'disabled');
      list = data;
      loadState = 'ready';
      loadError = '';
      updated = new Date().toLocaleTimeString();
      for (const m of data.machines) {
        const key = `${m.id}:${m.task?.since}`;
        if (m.task?.error && !told.has(key)) {
          told.add(key);
          say(`${m.name}: ${m.task.error}`, true);
        }
      }
    } catch (e) {
      if (my !== seq) return;
      const gone = unavailable(e);
      if (gone) return void (loadState = gone);
      loadState = 'error';
      loadError = errorText(e, t);
    } finally {
      if (my === seq) loading = false;
    }
  }
  onMount(() => {
    void refresh();
    // the data comes while the tab is open; while something is being done it comes more often
    let waited = 0;
    const timer = setInterval(() => {
      waited += 1500;
      if (!loading && waited >= (working.length ? 1500 : every)) {
        waited = 0;
        void refresh();
      }
    }, 1500);
    return () => clearInterval(timer);
  });

  async function act(m: VirtMachine, action: VirtAction, force = false): Promise<void> {
    menu = null;
    if (locked || sending || (isBusy(m) && !force)) return;
    if (needsAsk(action)) {
      const text = t(`virt.ask.${action}.${m.kind}`);
      if (!(await confirmAsk({ title: t(`virt.ask.${action}.title`, { name: m.name }), text, ok: t(`virt.act.${action}`), danger: isDanger(action) }))) return;
    }
    sending = m.id;
    try {
      const res = await virtApi.action(sid, m, action, { force });
      say(res.task ? `${m.name}: ${t(`virt.busy.${action}`)}` : `${t(`virt.act.${action}`)}: ${m.name}`);
    } catch (e) {
      say(`${m.name}: ${errorText(e, t)}`, true);
    } finally {
      sending = null;
      await refresh();
    }
  }

  const off = (m: VirtMachine): boolean => locked || isBusy(m) || sending === m.id;

  function items(m: VirtMachine): CtxItem[] {
    const acts = list ? actionsFor(list.platform, m.state, m.kind) : [];
    const calm = acts.filter((a) => !isDanger(a));
    const danger = acts.filter((a) => isDanger(a));
    const row = (a: VirtAction, separated: boolean): CtxItem => ({ key: a, label: t(`virt.act.${a}`), icon: ACTION_ICON[a], danger: isDanger(a), separated, disabled: off(m), onselect: () => void act(m, a) });
    return [
      ...calm.map((a) => row(a, false)),
      ...danger.map((a, i) => row(a, i === 0 && calm.length > 0)),
      ...(m.state === 'template' ? [] : [{ key: 'snaps', label: t(hv ? 'virt.point.many' : 'virt.snap.many'), icon: 'camera', separated: acts.length > 0, onselect: () => (open = { id: m.id, tab: 'snaps' as const }) }]),
      { key: 'info', label: t('virt.properties'), icon: 'info', onselect: () => (open = { id: m.id, tab: 'info' }) },
      { key: 'copy', label: t('virt.copyName'), icon: 'copy', onselect: () => void navigator.clipboard.writeText(m.name).then(() => say(t('virt.copied', { text: m.name }))) },
    ];
  }
  function openMenu(m: VirtMachine, ev: MouseEvent): void {
    ev.preventDefault();
    ev.stopPropagation();
    menu = { x: ev.clientX, y: ev.clientY, items: items(m) };
  }
  /** The everyday actions of the state stand in the row; all of them are in the menu. */
  const quick = (m: VirtMachine): VirtAction[] => {
    const acts = list ? actionsFor(list.platform, m.state, m.kind) : [];
    return (['start', 'resume', 'reboot', 'shutdown'] as const).filter((a) => acts.includes(a));
  };
  const nodeItems = (n: VirtNode): VirtMachine[] => found.filter((m) => m.node === n.name);
  const running = (n: VirtNode): number => real.filter((m) => m.node === n.name && m.state === 'running').length;
  const total = (n: VirtNode): number => real.filter((m) => m.node === n.name).length;
  const nodeMem = (n: VirtNode): number => (n.max_mem ? Math.round((n.mem / n.max_mem) * 100) : 0);
</script>

{#snippet bar(pct: number, text: string)}
  <span class="vm-meter"><span class="bar lv-{meter(pct)}"><i style="width:{pct}%"></i></span><b>{text}</b></span>
{/snippet}

{#if !list}
  {#if loadState === 'error'}<div class="err">{t('virt.loadFailed')}: {loadError} <button class="btn sm" type="button" onclick={() => void refresh()}>{t('docker.retry')}</button></div>
  {:else if loadState === 'offline'}<p class="dim">{t('virt.offline')}</p>
  {:else if loadState === 'disabled'}<p class="dim">{t('virt.disabled')}</p>
  {:else}<p class="dim">{t('dash.loading')}</p>{/if}
{:else}
  <div class="sp-fill vm-fill">
    <div class="sp-tools">
      {#if !hv}
        <div class="seg sm">
          {#each ['all', 'vm', 'lxc'] as const as k (k)}
            <button type="button" aria-pressed={kind === k} onclick={() => (kind = k)}>{t(`virt.filter.${k}`)} {k === 'all' ? real.length : real.filter((m) => m.kind === k).length}</button>
          {/each}
        </div>
      {/if}
      <SearchField id="vm-search" placeholder={t(hv ? 'virt.search.name' : 'virt.search')} bind:value={query} />
      <span class="dim">{t('virt.running', { n: real.filter((m) => m.state === 'running').length, total: real.length })}</span>
      <span class="grow"></span>
      <span class="dim">{[hv ? 'Hyper-V' : `Proxmox VE ${list.version}`, list.cluster ? t('virt.cluster', { name: list.cluster }) : '', t('health.updated', { time: updated })].filter(Boolean).join(' · ')}</span>
    </div>
    {#if locked}<div class="banner">{t('virt.offline')}</div>{:else if loadState === 'error'}<div class="banner">{t('virt.refreshFailed')}: {loadError}</div>{/if}
    {#if note && !opened}<div class="fm-note" class:bad={note.bad}><span>{note.text}</span></div>{/if}
    {#each working as m (m.id)}
      <div class="vm-task">
        <span class="spin"><i></i><i></i></span><span><b>{m.name}</b>: {t(`virt.busy.${m.task?.action}`)}</span><span class="grow"></span>
        {#if m.task?.action === 'shutdown'}<button class="btn sm danger" type="button" disabled={locked} onclick={() => void act(m, 'stop', true)}><Icon name="square" size={14} />{t('virt.forceStop')}</button>{/if}
      </div>
    {/each}
    {#if found.length === 0}<p class="dim">{t(list.machines.length ? 'virt.nothingFound' : 'virt.none')}</p>{/if}

    {#each list.nodes as n (n.name)}
      {#if !n.online}
        <section class="proj vm-node down">
          <div class="proj-h"><h4>{n.name}</h4><span class="state"><span class="dot crit"></span><span class="dim">{t('virt.node.offline')}</span></span></div>
          <div class="vm-empty">{t('virt.node.offlineText')}</div>
        </section>
      {:else if nodeItems(n).length}
        <section class="proj vm-node" style="min-height:{48 + Math.min(nodeItems(n).length, 3) * 50}px" aria-label={n.name}>
          <div class="proj-h">
            <h4>{n.name}</h4>
            <span class="state"><span class="dot"></span><span class="dim">{t('virt.node.online', { n: running(n), total: total(n) })}</span></span>
            <span class="grow"></span>
            <span class="vm-load"><span>CPU</span>{@render bar(n.cpu, `${Math.round(n.cpu)}%`)}<span>{t('health.memory')}</span>{@render bar(nodeMem(n), `${fmtBytes(n.mem)} / ${fmtBytes(n.max_mem)}`)}</span>
          </div>
          <div class="vm-scroll" onscroll={() => (menu = null)}>
            <table class="tbl rows tall">
              <colgroup>{#if hv}<col style="width:280px" /><col />{:else}<col />{/if}<col style="width:150px" /><col style="width:130px" /><col style="width:196px" /><col style="width:90px" /><col style="width:112px" /></colgroup>
              <tbody>
                {#each nodeItems(n) as m (m.id)}
                  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
                  <tr data-row tabindex="0" class:dimrow={m.state === 'template'} class:vm-busy={isBusy(m)} onclick={() => (open = { id: m.id, tab: 'info' })} oncontextmenu={(e) => openMenu(m, e)} onkeydown={(e) => e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), (open = { id: m.id, tab: 'info' }))}>
                    <td title={m.name}><span class="two-l"><span class="vm-name"><b class="mono">{m.name}</b><span class="badge mini vm-kind" class:lxc={m.kind === 'lxc'}>{t(`virt.kind.${m.kind}`)}</span></span>{#if !hv}<small class="mono">{m.id}</small>{/if}</span></td>
                    {#if hv}<td class="dim">{m.generation ? t('virt.generationN', { n: m.generation }) : '—'}</td>{/if}
                    <td>{#if isBusy(m)}<span class="state"><span class="spin"><i></i><i></i></span>{t(`virt.busy.${m.task?.action}`)}</span>{:else}<span class="state"><span class="dot {stateTone(m.state)}"></span>{t(stateKey(m))}</span>{/if}</td>
                    <td title={t('health.cpu')}>{#if m.state === 'running'}{@render bar(m.cpu, `${Math.round(m.cpu)}%`)}{:else}<span class="dim">—</span>{/if}</td>
                    <td title={t('health.memory')}>{#if m.state === 'running' || m.state === 'paused'}{@render bar(memPct(m), `${fmtBytes(m.mem)} / ${fmtBytes(m.max_mem)}`)}{:else}<span class="dim mono">{fmtBytes(m.max_mem)}</span>{/if}</td>
                    <td class="dim" title={t('virt.uptime')}>{m.uptime ? fmtUptime(m.uptime, units) : '—'}</td>
                    <td class="end">
                      {#if m.state !== 'template'}
                        <span class="hov">
                          {#each quick(m) as a (a)}<button class="btn icon sm" type="button" title={t(`virt.act.${a}`)} aria-label={t(`virt.act.${a}`)} disabled={off(m)} onclick={(e) => { e.stopPropagation(); void act(m, a); }}><Icon name={ACTION_ICON[a]} size={14} /></button>{/each}
                          <button class="btn icon sm" type="button" title={t('virt.more')} aria-label={t('virt.more')} onclick={(e) => openMenu(m, e)}><Icon name="ellipsis" size={14} /></button>
                        </span>
                      {/if}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        </section>
      {/if}
    {/each}
  </div>
{/if}

{#if list && opened && open}
  {#key opened.id}
    <VirtModal serverId={sid} {list} machine={opened} tab={open.tab} {locked} {note} onaction={(m, a, force) => void act(m, a, force)} onchanged={(text, bad) => { say(text, bad); void refresh(); }} onclose={() => { open = null; note = null; }} />
  {/key}
{/if}
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

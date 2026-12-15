<script lang="ts">
  import { visibleInterval } from '../live';
  import { onMount } from 'svelte';
  import { serverApi, type ProcessInfo, type ServerDetail } from '../api';
  import CopyButton from '../CopyButton.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { hasModule } from '../me.svelte';
  import Modal from '../Modal.svelte';
  import CustomSelect from '../CustomSelect.svelte';
  import { into } from '../into';
  import SearchField from '../SearchField.svelte';
  import { fmtBytes, isWindows } from '../status';
  import { showToast } from '../toast';
  import { groupProcesses, type ProcessGroup, type ProcessSort } from './processes-view';

  let { s, bar = null, status = null }: { s: ServerDetail; /** The bar of the manager window: the tools of the tab are drawn there, and the count into its status line. */ bar?: HTMLElement | null; status?: HTMLElement | null } = $props();

  // The processes are grouped by program, and the sums of a program need all of them: the agent gives up to this many.
  const ALL = 2000;
  let list = $state<ProcessInfo[]>([]);
  let total = $state(0);
  let loaded = $state(false);
  let sort = $state<ProcessSort>('cpu');
  let victim = $state<ProcessInfo | null>(null);
  let force = $state(false);
  let killing = $state(false);
  const win = $derived(isWindows(s.os));
  const canKill = $derived(s.quick_support === true || hasModule('processes'));
  let q = $state('');
  let error = $state('');

  let busy = false;
  async function load(): Promise<void> {
    if (busy) return; // a slow server: the next turn asks again
    busy = true;
    try {
      const r = await serverApi.processes(s.id, 'cpu', ALL);
      list = r.processes;
      total = r.total;
      error = '';
    } catch {
      error = t('sp.err.load');
    } finally {
      busy = false;
      loaded = true;
    }
  }
  onMount(() => {
    void load();
    const i = visibleInterval(() => void load(), 3000);
    return () => clearInterval(i);
  });

  const found = $derived(q.trim() ? list.filter((p) => `${p.cmd} ${p.user} ${p.pid}`.toLowerCase().includes(q.trim().toLowerCase())) : list);
  const groups = $derived(groupProcesses(found, win, sort));
  let open = $state<Record<string, boolean>>({});
  const isOpen = (g: ProcessGroup): boolean => g.procs.length > 1 && (open[g.key] ?? !!q.trim());

  /** The process of the open dialog, as it was last seen: it stays on the screen if the process ends meanwhile. */
  let shown = $state<{ name: string; p: ProcessInfo } | null>(null);
  const current = $derived(shown ? (list.find((p) => p.pid === shown!.p.pid) ?? shown.p) : null);
  const gone = $derived(!!shown && !list.some((p) => p.pid === shown!.p.pid));
  function pickRow(g: ProcessGroup): void {
    if (g.procs.length > 1) open[g.key] = !isOpen(g);
    else shown = { name: g.name, p: g.procs[0]! };
  }
  const keys = (run: () => void) => (e: KeyboardEvent): void => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      run();
    }
  };

  function ask(p: ProcessInfo): void {
    shown = null;
    force = false;
    victim = p;
  }
  async function kill(): Promise<void> {
    const p = victim;
    if (!p || killing) return;
    killing = true;
    try {
      await serverApi.killProcess(s.id, p.pid, force ? 'KILL' : 'TERM');
      showToast(t('proc.sent', { pid: p.pid }));
      victim = null;
      await load();
    } catch {
      showToast(t('proc.killFailed', { pid: p.pid }));
      victim = null;
    } finally {
      killing = false;
    }
  }
  // the agent of Linager keeps the link with the server: stopping it cuts the server off
  const isAgent = (p: ProcessInfo): boolean => /linager/i.test(p.cmd.split(/\s/)[0] ?? '');
</script>

{#snippet load_(value: number)}
  <span class="load"><span class="bar lv-{value > 80 ? 'crit' : value > 50 ? 'warn' : 'ok'}"><i style="width:{Math.min(100, value)}%"></i></span><b>{value.toFixed(1)}%</b></span>
{/snippet}

<div class="sp-fill processes">
<div class="sp-tools" use:into={bar}>
  <SearchField placeholder={t('proc.search')} bind:value={q} />
  <div class="seg sm">{#each ['cpu', 'mem', 'name'] as const as k (k)}<button type="button" aria-pressed={sort === k} onclick={() => (sort = k)}>{t(`proc.sort.${k}`)}</button>{/each}</div>
  {#if bar}<span class="mb-alt"><CustomSelect small value={sort} options={(['cpu', 'mem', 'name'] as const).map((k) => ({ v: k, t: t(`proc.sort.${k}`) }))} onchange={(v) => (sort = v as typeof sort)} /></span>
  {:else}<span class="grow"></span><span class="dim">{t('sp.proc.total', { n: total })} · {t(total > ALL ? 'proc.first' : 'proc.every', { n: ALL })}</span>{/if}
</div>
{#if bar}<span class="dim" use:into={status}>{t('sp.proc.total', { n: total })} · {t(total > ALL ? 'proc.first' : 'proc.every', { n: ALL })}</span>{/if}
{#if error}<div class="err">{error}</div>{/if}
{#if !loaded}<p class="dim">{t('dash.loading')}</p>{:else}
<div class="panel flush fill"><table class="tbl rows">
  <thead><tr><th>{t('proc.col.program')}</th><th class="col-user" style="width:150px">{t('sp.proc.user')}</th><th class="r" style="width:128px">CPU</th><th class="r" style="width:128px">{t('sp.sys.mem')}</th></tr></thead>
  <tbody>
    {#each groups as g (g.key)}
      {@const many = g.procs.length > 1}
      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
      <tr data-row tabindex="0" aria-expanded={many ? isOpen(g) : undefined} onclick={() => pickRow(g)} onkeydown={keys(() => pickRow(g))}>
        <td title={many ? g.name : g.procs[0]?.cmd}><span class="proc-name">{#if many}<Icon name={isOpen(g) ? 'chevron-down' : 'chevron-right'} size={12} />{:else}<span class="gap"></span>{/if}<b>{g.name}</b>{#if many}<span class="tag-s">{g.procs.length}</span>{/if}</span></td>
        <td class="col-user dim">{g.user || t('proc.manyUsers')}</td>
        <td>{@render load_(g.cpu)}</td>
        <td title={fmtBytes(g.rss)}>{@render load_(g.mem)}</td>
      </tr>
      {#if isOpen(g)}
        {#each g.procs as p (p.pid)}
          <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
          <tr data-row class="sub-row" tabindex="0" onclick={() => (shown = { name: g.name, p })} onkeydown={keys(() => (shown = { name: g.name, p }))}>
            <td class="mono dim" title={p.cmd}>PID {p.pid}</td>
            <td class="col-user dim">{p.user}</td>
            <td>{@render load_(p.cpu)}</td>
            <td title={fmtBytes(p.rss)}>{@render load_(p.mem_pct)}</td>
          </tr>
        {/each}
      {/if}
    {:else}
      <tr><td colspan="4" class="dim">{t('dash.nothing')}</td></tr>
    {/each}
  </tbody>
</table></div>
{/if}
</div>

{#if shown && current}
  {@const p = current}
  <Modal title={shown.name} onclose={() => (shown = null)}>
    {#if gone}<p class="warnbox warn">{t('proc.gone')}</p>{/if}
    <div class="d-sec">
      <div class="d-line"><h5>{t('sp.proc.cmd')}</h5><CopyButton text={p.cmd} /></div>
      <div class="d-code">{p.cmd}</div>
    </div>
    <dl class="d-kv">
      <dt>PID</dt><dd class="mono">{p.pid}</dd>
      <dt>{t('sp.proc.user')}</dt><dd>{p.user || '—'}</dd>
      <dt>CPU</dt><dd>{p.cpu.toFixed(1)}%</dd>
      <dt>{t('sp.sys.mem')}</dt><dd>{p.mem_pct.toFixed(1)}% · {fmtBytes(p.rss)}</dd>
    </dl>
    {#snippet foot()}
      <span class="spacer"></span>
      {#if canKill}<button class="btn danger" type="button" disabled={gone} onclick={() => ask(p)}><Icon name="x" size={14} />{t('sp.proc.kill')}</button>
      {:else}<button class="btn" type="button" onclick={() => (shown = null)}>{t('common.close')}</button>{/if}
    {/snippet}
  </Modal>
{/if}

{#if victim}
  <Modal title={t('sp.proc.kill')} onclose={() => (victim = null)}>
    <div class="mdl-stack">
      <p>{win ? t(force ? 'disp.killText' : 'disp.termText', { name: victim.cmd.slice(0, 60), pid: victim.pid }) : t('proc.killText', { cmd: victim.cmd.slice(0, 60), pid: victim.pid })}</p>
      {#if isAgent(victim)}<p class="warnbox warn">{t('disp.agentNote')}</p>{/if}
      <label class="ck"><input type="checkbox" bind:checked={force} />{win ? t('disp.kill') : t('proc.force')}</label>
      {#if force && !win}<p class="dim">{t('proc.forceHint')}</p>{/if}
    </div>
    {#snippet foot()}
      <span class="spacer"></span>
      <button class="btn" type="button" disabled={killing} onclick={() => (victim = null)}>{t('common.cancel')}</button>
      <button class="btn danger" type="button" disabled={killing} onclick={() => void kill()}>{force ? t('proc.confirmKill') : t('proc.confirm')}</button>
    {/snippet}
  </Modal>
{/if}

<script lang="ts">
  import { onMount } from 'svelte';
  import { ApiError, serverApi, type ServerDetail, type ServiceAction, type ServiceInfo, type ServiceUnit } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import Icon from '../Icon.svelte';
  import Modal from '../Modal.svelte';
  import CustomSelect from '../CustomSelect.svelte';
  import { into } from '../into';
  import SearchField from '../SearchField.svelte';
  import { t } from '../i18n.svelte';
  import { hasModule } from '../me.svelte';
  import { fmtBytes, isWindows } from '../status';
  import Switch from '../Switch.svelte';
  import { showToast } from '../toast';
  import { autostartKey, SERVICE_GROUPS, serviceGroup, type ServiceGroup } from './services-view';

  let { s, bar = null, status = null }: { s: ServerDetail; /** The bar of the manager window: the tools of the tab are drawn there, and the count into its status line. */ bar?: HTMLElement | null; status?: HTMLElement | null } = $props();

  let list = $state<ServiceUnit[]>([]);
  let loaded = $state(false);
  let error = $state('');
  let q = $state('');
  let filter = $state<'all' | ServiceGroup>('all');
  let ignored = $state<string[]>([]);
  let busy = $state('');
  // an operator who was given the module can use the unit buttons; ignoring a unit changes the status of the server
  const canAct = $derived(!s.quick_support && hasModule('services')); // Quick Support runs with the rights of the person: services are only looked at
  const win = $derived(isWindows(s.os));

  async function load(): Promise<void> {
    try {
      list = (await serverApi.services(s.id)).services;
      void serverApi.servicesIgnored(s.id).then((r) => (ignored = r.ignored)).catch(() => undefined);
      error = '';
    } catch {
      error = t('sp.err.load');
    } finally {
      loaded = true;
    }
  }
  onMount(() => void load());

  const found = $derived(list.filter((u) => !q.trim() || `${u.name} ${u.description}`.toLowerCase().includes(q.trim().toLowerCase())));
  const groups = $derived(SERVICE_GROUPS.filter((g) => filter === 'all' || filter === g).map((g) => ({ key: g, units: found.filter((u) => serviceGroup(u.active) === g) })).filter((g) => g.units.length > 0));
  const shownCount = $derived(groups.reduce((n, g) => n + g.units.length, 0));
  const failedCount = $derived(list.filter((u) => u.active === 'failed').length);
  /** The stopped units are folded until they are asked for: by a click, by their filter or by a search. */
  let toggled = $state<Partial<Record<ServiceGroup, boolean>>>({});
  const isOpen = (g: ServiceGroup): boolean => filter === g || !!q.trim() || (toggled[g] ?? g !== 'stopped');

  const dotTone = (u: ServiceUnit): string => (u.active === 'failed' ? 'crit' : serviceGroup(u.active) === 'running' ? (u.active === 'active' ? '' : 'warn') : 'off');
  const stateText = (u: ServiceUnit): string => (u.active === 'failed' ? t('svc.state.failed') : u.active === 'active' ? t('svc.state.running') : u.active === 'inactive' ? t('svc.state.stopped') : u.active);
  const autostart = (u: ServiceUnit): string => (autostartKey(u.enabled) ? t(autostartKey(u.enabled)) : u.enabled);
  const canSwitch = (u: ServiceUnit): boolean => u.enabled === 'enabled' || u.enabled === 'disabled';

  // ---- the dialog of one unit ----
  let openName = $state('');
  const opened = $derived(list.find((u) => u.name === openName) ?? null);
  let info = $state<ServiceInfo | null>(null);
  async function loadInfo(name: string): Promise<void> {
    // an older agent has no such command: the dialog then goes without these lines
    const got = await serverApi.serviceInfo(s.id, name).catch(() => null);
    if (openName === name) info = got;
  }
  function open(u: ServiceUnit): void {
    openName = u.name;
    info = null;
    void loadInfo(u.name);
  }

  async function setIgnored(u: ServiceUnit, ignore: boolean): Promise<void> {
    try {
      await serverApi.serviceIgnore(s.id, u.name, ignore);
      ignored = ignore ? [...ignored, u.name] : ignored.filter((x) => x !== u.name);
      showToast(t(ignore ? 'svc.ignoredDone' : 'svc.unignoredDone', { unit: u.name }));
    } catch {
      showToast(t('sp.err.action'));
    }
  }

  async function act(u: ServiceUnit, a: ServiceAction): Promise<void> {
    if (busy) return;
    const danger = a === 'stop' || a === 'restart' || a === 'disable';
    if (danger && !(await confirmAsk({ title: t(`sp.svc.${a}`), text: t('sp.svc.confirm', { name: u.name, server: s.name }), ok: t(`sp.svc.${a}`), danger: a !== 'restart' }))) return;
    busy = u.name;
    try {
      try {
        await serverApi.serviceAction(s.id, u.name, a, danger);
      } catch (e) {
        // the server says this unit is a dangerous one (ssh, the network, the agent): ask once more, then repeat
        if (e instanceof ApiError && e.status === 409 && e.code === 'dangerous') {
          if (!(await confirmAsk({ title: t('sp.svc.dangerous'), text: t('sp.svc.dangerous.text', { name: u.name }), ok: t(`sp.svc.${a}`), danger: true }))) return;
          await serverApi.serviceAction(s.id, u.name, a, true);
        } else throw e;
      }
      await load();
      if (openName === u.name) await loadInfo(u.name);
    } catch {
      showToast(t('sp.err.action'));
    } finally {
      busy = '';
    }
  }
</script>

<div class="sp-fill services">
<div class="sp-tools" use:into={bar}>
  <SearchField placeholder={t('svc.search')} bind:value={q} />
  <div class="seg sm">
    {#each ['all', 'running', 'stopped', 'failed'] as const as f (f)}<button type="button" aria-pressed={filter === f} onclick={() => (filter = f)}>{t(`svc.filter.${f}`)}{f === 'failed' && failedCount ? ` ${failedCount}` : ''}</button>{/each}
  </div>
  {#if bar}<span class="mb-alt"><CustomSelect small value={filter} options={(['all', 'running', 'stopped', 'failed'] as const).map((f) => ({ v: f, t: t(`svc.filter.${f}`) }))} onchange={(v) => (filter = v as typeof filter)} /></span>
  {:else}<span class="grow"></span><span class="dim">{t('svc.count', { n: shownCount })}</span>{/if}
  <button class="btn flat sm icon" type="button" title={t('sp.refresh')} aria-label={t('sp.refresh')} onclick={load}><Icon name="refresh-cw" size={14} /></button>
</div>
{#if bar}<span class="dim" use:into={status}>{t('svc.count', { n: shownCount })}</span>{/if}
{#if error}<div class="err">{error}</div>{/if}
{#if !loaded}<p class="dim">{t('dash.loading')}</p>{:else}
  <div class="panel flush fill"><table class="tbl rows">
    <thead><tr><th style="width:32%">{t('sp.svc.name')}</th><th class="col-desc">{t('sp.svc.desc')}</th><th style="width:112px">{t('sp.svc.state')}</th><th style="width:104px">{t('sp.svc.autostart')}</th><th style="width:{canAct ? 80 : 12}px"></th></tr></thead>
    <tbody>
      {#each groups as g (g.key)}
        <tr class="grp-row"><td colspan="5"><button type="button" aria-expanded={isOpen(g.key)} onclick={() => (toggled[g.key] = !isOpen(g.key))}><Icon name={isOpen(g.key) ? 'chevron-down' : 'chevron-right'} size={12} />{t(`svc.group.${g.key}`)} · {g.units.length}</button></td></tr>
        {#if isOpen(g.key)}
          {#each g.units as u (u.name)}
            <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
            <tr data-row tabindex="0" onclick={() => open(u)} onkeydown={(e) => e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), open(u))}>
              <td title={u.name}><span class="state"><span class="dot {dotTone(u)}"></span><span class="mono">{u.name}</span></span>{#if ignored.includes(u.name)}<span class="badge b-mute mini" title={t('svc.ignoreHint')}>{t('svc.badge.ignored')}</span>{/if}</td>
              <td class="col-desc dim" title={u.description}>{u.description}</td>
              <td class:crit-t={u.active === 'failed'} class:dim={g.key === 'stopped'}>{stateText(u)}</td>
              <td class="dim">{autostart(u)}</td>
              <td class="end">
                {#if canAct}<span class="hov">
                  {#if u.active === 'active'}
                    <button class="btn flat icon sm warn" type="button" title={t('sp.svc.restart')} aria-label={t('sp.svc.restart')} disabled={!!busy} onclick={(e) => { e.stopPropagation(); void act(u, 'restart'); }}><Icon name="rotate-ccw" size={14} /></button>
                    <button class="btn flat icon sm danger" type="button" title={t('sp.svc.stop')} aria-label={t('sp.svc.stop')} disabled={!!busy} onclick={(e) => { e.stopPropagation(); void act(u, 'stop'); }}><Icon name="square" size={14} /></button>
                  {:else}
                    <button class="btn flat icon sm" type="button" title={t('sp.svc.start')} aria-label={t('sp.svc.start')} disabled={!!busy} onclick={(e) => { e.stopPropagation(); void act(u, 'start'); }}><Icon name="play" size={14} /></button>
                  {/if}
                </span>{/if}
              </td>
            </tr>
          {/each}
        {/if}
      {:else}
        <tr><td colspan="5" class="dim">{t('dash.nothing')}</td></tr>
      {/each}
    </tbody>
  </table></div>
{/if}
</div>

{#if opened}
  {@const u = opened}
  <Modal title={u.name} onclose={() => (openName = '')}>
    <dl class="d-kv">
      <dt>{t('sp.svc.state')}</dt><dd><span class="state"><span class="dot {dotTone(u)}"></span>{stateText(u)}</span> <span class="mono dim">{u.active} · {u.sub}</span></dd>
      <dt>{t('sp.svc.desc')}</dt><dd>{u.description || '—'}</dd>
      <dt>{t('sp.svc.name')}</dt><dd class="mono">{u.name}</dd>
    </dl>
    <div class="d-line">
      <span class="two-l"><span>{t('svc.atBoot')}</span><small>{u.enabled === 'static' ? t(win ? 'svc.atBoot.manual' : 'svc.atBoot.static') : autostart(u)}</small></span>
      {#if canAct && canSwitch(u)}<Switch checked={u.enabled === 'enabled'} label={t('svc.atBoot')} disabled={!!busy} onflip={() => void act(u, u.enabled === 'enabled' ? 'disable' : 'enable')} />
      {:else}<span class="badge b-mute">{autostart(u) || '—'}</span>{/if}
    </div>
    {#if canAct}
      <div class="d-line">
        <span class="two-l"><span>{t('svc.skip')}</span><small>{t('svc.ignoreHint')}</small></span>
        <Switch checked={ignored.includes(u.name)} label={t('svc.skip')} onflip={() => void setIgnored(u, !ignored.includes(u.name))} />
      </div>
    {/if}
    {#if info && info.pid > 0}
      <dl class="d-kv">
        <dt>PID</dt><dd class="mono">{info.pid}</dd>
        {#if info.since > 0}<dt>{t('svc.since')}</dt><dd>{new Date(info.since * 1000).toLocaleString()}</dd>{/if}
        {#if info.memory > 0}<dt>{t('sp.sys.mem')}</dt><dd>{fmtBytes(info.memory)}{#if info.shared} <span class="dim">· {t('svc.shared')}</span>{/if}</dd>{/if}
      </dl>
    {/if}
    {#snippet foot()}
      {#if !canAct}<span class="spacer"></span><button class="btn" type="button" onclick={() => (openName = '')}>{t('common.close')}</button>
      {:else if u.active === 'active'}
        <button class="btn warn" type="button" disabled={!!busy} onclick={() => void act(u, 'restart')}><Icon name="rotate-ccw" size={14} />{t('sp.svc.restart')}</button>
        <button class="btn danger" type="button" disabled={!!busy} onclick={() => void act(u, 'stop')}><Icon name="square" size={14} />{t('sp.svc.stop')}</button>
      {:else}
        <button class="btn primary" type="button" disabled={!!busy} onclick={() => void act(u, 'start')}><Icon name="play" size={14} />{t('sp.svc.start')}</button>
      {/if}
    {/snippet}
  </Modal>
{/if}

<script lang="ts">
  import { visibleInterval } from '../live';
  import { untrack } from 'svelte';
  import { virtApi, type VirtInfo, type VirtList, type VirtMachine, type VirtSnapshot } from '../api';
  import { confirmAsk, dialog } from '../dialogs.svelte';
  import { errorText } from '../docker-util';
  import Icon from '../Icon.svelte';
  import { i18n, t } from '../i18n.svelte';
  import { fmtBytes, fmtUptime, meter } from '../status';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { ACTION_ICON, actionsFor, canKeepMemory, isBusy, isDanger, isOpenAction, memPct, nameError, share, stateKey, stateTone, type VirtAction } from './virt-util';

  let { serverId, list, machine, tab: startTab = 'info', locked, note, onaction, onchanged, onclose }: {
    serverId: string;
    list: VirtList;
    machine: VirtMachine;
    tab?: 'info' | 'snaps';
    /** The server is away: nothing can be done. */
    locked: boolean;
    note: { text: string; bad: boolean } | null;
    onaction: (m: VirtMachine, a: VirtAction, force?: boolean) => void;
    /** A snapshot was made, removed or rolled back: tell it and read the list again. */
    onchanged: (text: string, bad?: boolean) => void;
    onclose: () => void;
  } = $props();

  let tab = $state<'info' | 'snaps'>(untrack(() => startTab));
  let info = $state<VirtInfo | null>(null);
  let failure = $state('');
  let working = $state(false);
  let form = $state<{ name: string; desc: string; mem: boolean; error: string } | null>(null);
  let roll = $state<{ id: string; first: boolean; start: boolean } | null>(null);

  const units = $derived({ d: t('unit.d'), h: t('unit.h'), min: t('unit.min') });
  const hv = $derived(list.platform === 'hyperv');
  const w = $derived(hv ? 'virt.point' : 'virt.snap');
  const busy = $derived(isBusy(machine));
  // the list does not always know of a pause: the details of the machine do
  const status = $derived(!busy && info && info.state !== 'template' && machine.state !== 'template' ? info.state : machine.state);
  const off = $derived(locked || busy || working);
  const template = $derived(machine.state === 'template');
  const snapshots = $derived(info?.snapshots ?? []);
  const acts = $derived(actionsFor(list.platform, status, machine.kind));
  const live = $derived(status === 'running');
  const held = $derived(status === 'running' || status === 'paused');
  const node = $derived(list.nodes.find((n) => n.name === machine.node));
  const given = $derived(share(machine.mem, node?.max_mem ?? 0));
  const disk = $derived(info?.disk || machine.disk);
  // the everyday actions stand in the row, the rest is under "More"
  const rare = $derived(acts.filter((a) => !isOpenAction(a)));
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  function openMenu(ev: MouseEvent): void {
    ev.stopPropagation();
    const r = (ev.currentTarget as HTMLElement).getBoundingClientRect();
    menu = {
      x: r.left, y: r.bottom + 4,
      items: rare.map((a, i) => ({ key: a, label: t(`virt.act.${a}`), icon: ACTION_ICON[a], danger: isDanger(a), separated: isDanger(a) && i > 0 && !isDanger(rare[i - 1]!), disabled: off, onselect: () => onaction(machine, a) })),
    };
  }

  let seq = 0;
  async function load(): Promise<void> {
    const my = ++seq;
    try {
      const next = await virtApi.info(serverId, machine);
      if (my !== seq) return;
      info = next;
      failure = '';
      if (roll && !next.snapshots.some((s) => s.id === roll?.id)) roll = null; // removed meanwhile
    } catch (e) {
      if (my === seq) failure = errorText(e, t);
    }
  }
  // read again when the machine opens, when its state changes and when a task of it ends, and now and then
  $effect(() => {
    void [machine.id, machine.state, busy];
    void untrack(load);
  });
  $effect(() => {
    const timer = visibleInterval(() => void load(), 15_000);
    return () => clearInterval(timer);
  });

  const when = (sec: number): string => (sec ? new Date(sec * 1000).toLocaleString(i18n.locale, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' }) : '');
  const nameOf = (id: string): string => snapshots.find((s) => s.id === id)?.name ?? '';

  function startRoll(s: VirtSnapshot): void {
    form = null;
    roll = { id: s.id, first: false, start: status === 'running' };
  }
  async function run(what: () => Promise<unknown>, done: string): Promise<void> {
    working = true;
    try {
      await what();
      form = null;
      roll = null;
      onchanged(done);
      await load();
    } catch (e) {
      onchanged(errorText(e, t), true);
    } finally {
      working = false;
    }
  }
  function create(): void {
    if (!form) return;
    const key = nameError(list.platform, snapshots, form.name);
    if (key) return void (form.error = t(key));
    const body = { name: form.name, description: hv ? '' : form.desc.trim(), memory: form.mem };
    void run(() => virtApi.createSnapshot(serverId, machine, body), t('virt.snap.done.create', { name: body.name }));
  }
  function rollback(s: VirtSnapshot): void {
    if (!roll) return;
    const body = { first: roll.first, start: !s.memory && roll.start };
    void run(() => virtApi.rollback(serverId, machine, s.id, body), t('virt.snap.done.rollback', { name: s.name }));
  }
  async function remove(s: VirtSnapshot): Promise<void> {
    if (!(await confirmAsk({ title: t(`${w}.delete.title`, { name: s.name }), text: t(`${w}.delete.text`), ok: t('virt.delete'), danger: true }))) return;
    await run(() => virtApi.deleteSnapshot(serverId, machine, s.id), t('virt.snap.done.delete', { name: s.name }));
  }
  async function copy(text: string): Promise<void> {
    try {
      await navigator.clipboard.writeText(text);
      onchanged(t('virt.copied', { text }));
    } catch {
      // no clipboard
    }
  }

  function escape(e: KeyboardEvent): void {
    if (e.key !== 'Escape' || e.defaultPrevented || dialog.open) return;
    e.preventDefault();
    if (menu) return void (menu = null);
    if (form) form = null;
    else if (roll) roll = null;
    else onclose();
  }
</script>

<svelte:window onkeydown={escape} />

{#snippet branch(parent: string)}
  {@const kids = snapshots.filter((s) => (s.parent ?? '') === parent)}
  {@const here = parent !== '' && info?.current === parent}
  {#if kids.length || here}
    <ul>
      {#each kids as s (s.id)}
        <li>
          <div class="vmt-n" class:rolling={roll?.id === s.id}>
            <div class="vmt-row">
              <Icon name="camera" size={15} />
              <span class="two-l">
                <b><span class="mono">{s.name}</span>{#if s.type}<span class="badge mini b-mute">{t(`virt.point.type.${s.type}`)}</span>{:else if s.memory}<span class="badge mini b-info">{t('virt.snap.withMemory')}</span>{/if}</b>
                <small>{[when(s.time), s.description].filter(Boolean).join(' · ')}</small>
              </span>
              {#if roll?.id !== s.id}
                <button class="btn flat sm icon" type="button" title={t('virt.rollback')} aria-label={t('virt.rollback')} disabled={off} onclick={() => startRoll(s)}><Icon name="corner-down-left" size={14} /></button>
                <button class="btn flat icon sm danger" type="button" title={t('virt.delete')} aria-label={t('virt.delete')} disabled={off} onclick={() => void remove(s)}><Icon name="trash-2" size={14} /></button>
              {/if}
            </div>
            {#if roll?.id === s.id}
              <div class="vmt-form">
                <p>{t(s.memory ? 'virt.rollback.textMemory' : 'virt.rollback.text', { when: when(s.time) })}</p>
                <label class="ck"><input type="checkbox" bind:checked={roll.first} />{t(`${w}.rollback.first`)}</label>
                {#if !s.memory}<label class="ck"><input type="checkbox" bind:checked={roll.start} />{t('virt.rollback.start')}</label>{/if}
                <div class="vm-btns">
                  <button class="btn sm" type="button" onclick={() => (roll = null)}>{t('common.cancel')}</button>
                  <button class="btn sm danger" type="button" disabled={off} onclick={() => rollback(s)}>{t('virt.rollback')}</button>
                </div>
              </div>
            {/if}
          </div>
          {@render branch(s.id)}
        </li>
      {/each}
      {#if here}
        <li><div class="vmt-n now"><div class="vmt-row"><Icon name="monitor" size={15} /><span class="two-l"><b>{t('virt.now')}</b><small>{t('virt.now.after', { name: nameOf(parent) })}</small></span></div></div></li>
      {/if}
    </ul>
  {/if}
{/snippet}

<div class="dlg-scrim" role="presentation">
  <div class="dlg mdl vmw" role="dialog" aria-modal="true" aria-label={machine.name}>
    <div class="vmw-h">
      <span class="vmw-ico" class:lxc={machine.kind === 'lxc'}><Icon name={machine.kind === 'lxc' ? 'box' : 'monitor'} size={20} /><u class="dot {stateTone(status)}"></u></span>
      <div class="vmw-t">
        <div>
          <h3>{machine.name}</h3>
          <span class="badge mini vm-kind" class:lxc={machine.kind === 'lxc'}>{t(`virt.kind.${machine.kind}`)}</span>
        </div>
        <small>{[t(stateKey({ state: status, kind: machine.kind })) + (machine.uptime ? ` ${fmtUptime(machine.uptime, units)}` : ''), hv ? '' : machine.id, machine.node].filter(Boolean).join(' · ')}</small>
      </div>
      <button class="btn xs" type="button" aria-label={t('common.close')} onclick={onclose}><Icon name="x" size={14} /></button>
    </div>
    {#if busy}
      <div class="vmw-acts">
        <span class="vm-doing"><span class="spin"><i></i><i></i></span>{t(`virt.busy.${machine.task?.action}`)}</span>
        <span class="grow"></span>
        {#if machine.task?.action === 'shutdown'}<button class="btn sm danger" type="button" disabled={locked} onclick={() => onaction(machine, 'stop', true)}><Icon name="square" size={14} />{t('virt.forceStop')}</button>{/if}
      </div>
    {:else if acts.length}
      <div class="vmw-acts">
        {#each acts.filter(isOpenAction) as a (a)}<button class="btn sm" class:primary={a === 'start' || a === 'resume'} type="button" disabled={off} onclick={() => onaction(machine, a)}><Icon name={ACTION_ICON[a]} size={14} />{t(`virt.act.${a}`)}</button>{/each}
        <span class="grow"></span>
        {#if rare.length}<button class="btn flat sm icon" type="button" aria-haspopup="menu" title={t('virt.more')} aria-label={t('virt.more')} disabled={off} onclick={openMenu}><Icon name="ellipsis" size={14} /></button>{/if}
      </div>
    {/if}
    <div class="vmw-tabs">
      <div class="upd-tabs">
        <button type="button" class:on={tab === 'info'} aria-current={tab === 'info'} onclick={() => (tab = 'info')}>{t('virt.tab.info')}</button>
        {#if !template}<button type="button" class:on={tab === 'snaps'} aria-current={tab === 'snaps'} onclick={() => (tab = 'snaps')}>{t(`${w}.many`)}{#if info?.can_snapshot} <em>{snapshots.length}</em>{/if}</button>{/if}
      </div>
    </div>
    <div class="vmw-pane">
      {#if note}<div class="fm-note" class:bad={note.bad}><span>{note.text}</span></div>{/if}
      {#if failure}<div class="err">{failure} <button class="btn sm" type="button" onclick={() => void load()}>{t('docker.retry')}</button></div>{/if}
      {#if tab === 'info' || template}
        <div class="vmw-stats">
          <div class="vm-tile">
            <small>{t('health.cpu')}</small>
            <b>{live ? `${Math.round(machine.cpu)}%` : '—'}</b>
            <span class="bar lv-{meter(machine.cpu)}"><i style="width:{live ? machine.cpu : 0}%"></i></span>
            <small>{t('virt.cores', { n: machine.cores })}</small>
          </div>
          <div class="vm-tile">
            <small>{t('health.memory')}</small>
            {#if hv}
              <b>{fmtBytes(held ? machine.mem : machine.max_mem)}</b>
              <span class="bar vm-given"><i style="width:{held ? given : 0}%"></i></span>
              <small>{held ? t('virt.mem.assigned', { pct: given }) : t('virt.mem.atStart')}</small>
            {:else}
              <b>{held ? fmtBytes(machine.mem) : '—'}</b>
              <span class="bar lv-{meter(memPct(machine))}"><i style="width:{held ? memPct(machine) : 0}%"></i></span>
              <small>{t('virt.ofSize', { size: fmtBytes(machine.max_mem) })}</small>
            {/if}
          </div>
          <div class="vm-tile">
            <small>{t('virt.disks')}</small>
            <b>{disk ? fmtBytes(disk) : '—'}</b>
            <span class="bar"></span>
            <small>{info?.storage || (hv ? 'VHDX' : '')}</small>
          </div>
        </div>
        <dl class="vmw-dl">
          {#if info?.networks.length}<dt>{t('virt.network')}</dt><dd class="mono">{info.networks.join(' · ')}</dd>{/if}
          <dt>{t('virt.address')}</dt>
          <dd>
            {#if info?.addresses.length}
              <span class="vmw-addrs">
                {#each info.addresses as a (a)}
                  <span class="vmw-addr"><span class="mono">{a}</span><button class="btn xs" type="button" title={t('virt.copyAddress')} aria-label={t('virt.copyAddress')} onclick={() => void copy(a)}><Icon name="copy" size={13} /></button></span>
                {/each}
              </span>
            {:else}<span class="dim">{t(live ? 'virt.noAddress' : 'virt.address.off')}</span>{/if}
          </dd>
          {#if info?.system || (info?.guest_agent === 'none' && live && !hv)}<dt>{t('virt.system')}</dt><dd>{info.system || '—'}{#if info.guest_agent === 'none' && live && !hv}<span class="dim"> · {t('virt.noAgent')}</span>{/if}</dd>{/if}
          <dt>{t('virt.autostart')}</dt><dd>{info ? t(info.autostart ? 'virt.on' : 'virt.off') : '—'}</dd>
          {#if hv && info?.generation}<dt>{t('virt.generation')}</dt><dd>{info.generation}</dd>{/if}
        </dl>
        {#if info?.description || info?.tags.length}
          <div class="vmw-card">
            <h5>{t('virt.description')}</h5>
            {#if info.description}<div class="vmw-text">{info.description}</div>{/if}
            {#if info.tags.length}<div class="vm-tags">{#each info.tags as tg (tg)}<span class="badge b-mute">{tg}</span>{/each}</div>{/if}
          </div>
        {/if}
      {:else}
        <div class="vmw-sh">
          <span class="dim">{t(`${w}.note`)}</span><span class="grow"></span>
          {#if !form}<button class="btn sm primary" type="button" disabled={off || !info?.can_snapshot} onclick={() => { roll = null; form = { name: '', desc: '', mem: false, error: '' }; }}><Icon name="plus" size={14} />{t(`${w}.add`)}</button>{/if}
        </div>
        {#if form}
          <form class="vmw-card" onsubmit={(e) => { e.preventDefault(); create(); }}>
            <h5>{t(`${w}.new`)}</h5>
            <div class="vm-fields" class:one={hv}>
              <!-- svelte-ignore a11y_autofocus -->
              <label class="fl"><span>{t('virt.snap.name')}</span><span class="field"><input class="mono" spellcheck="false" autocomplete="off" autofocus bind:value={form.name} oninput={() => form && (form.error = '')} /></span></label>
              {#if !hv}<label class="fl"><span>{t('virt.description')}</span><span class="field"><input maxlength="500" placeholder={t('virt.snap.optional')} bind:value={form.desc} /></span></label>{/if}
            </div>
            {#if form.error}<div class="err" role="alert">{form.error}</div>{/if}
            {#if canKeepMemory(list.platform, machine.kind, status)}<label class="ck"><input type="checkbox" bind:checked={form.mem} />{t('virt.snap.keepMemory')}</label>{/if}
            <div class="vm-btns">
              <button class="btn sm" type="button" onclick={() => (form = null)}>{t('common.cancel')}</button>
              <button class="btn sm primary" type="submit" disabled={off}>{t(`${w}.add`)}</button>
            </div>
          </form>
        {/if}
        {#if !info}{#if !failure}<p class="dim">{t('dash.loading')}</p>{/if}
        {:else if !info.can_snapshot}<p class="dim">{t('virt.snap.unsupported')}</p>
        {:else if !snapshots.length}<p class="dim">{t(`${w}.none`)}</p>
        {:else}<div class="vmt">{@render branch('')}</div>{/if}
      {/if}
    </div>
  </div>
  {#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}
</div>

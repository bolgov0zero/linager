<script lang="ts">
  import { untrack } from 'svelte';
  import { virtApi, type VirtInfo, type VirtList, type VirtMachine, type VirtSnapshot } from '../api';
  import { confirmAsk, dialog } from '../dialogs.svelte';
  import { errorText } from '../docker-util';
  import Icon from '../Icon.svelte';
  import { i18n, t } from '../i18n.svelte';
  import { fmtBytes, fmtUptime, meter } from '../status';
  import { ACTION_ICON, actionsFor, canKeepMemory, isBusy, isDanger, memPct, nameError, stateKey, stateTone, type VirtAction } from './virt-util';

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
    const timer = setInterval(() => void load(), 15_000);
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
    if (form) form = null;
    else if (roll) roll = null;
    else onclose();
  }
</script>

<svelte:window onkeydown={escape} />

{#snippet ring(pct: number)}
  <svg class="vm-ring lv-{meter(pct)}" viewBox="0 0 52 52" aria-hidden="true">
    <circle class="tr" cx="26" cy="26" r="22" />
    {#if pct > 0}<circle class="fl" cx="26" cy="26" r="22" stroke-dasharray="{(138.2 * pct) / 100} 138.2" transform="rotate(-90 26 26)" />{/if}
    <text x="26" y="30" text-anchor="middle">{pct > 0 ? `${Math.round(pct)}%` : '—'}</text>
  </svg>
{/snippet}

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
                <button class="btn sm" type="button" disabled={off} onclick={() => startRoll(s)}><Icon name="corner-down-left" size={14} />{t('virt.rollback')}</button>
                <button class="btn icon sm danger" type="button" title={t('virt.delete')} aria-label={t('virt.delete')} disabled={off} onclick={() => void remove(s)}><Icon name="trash-2" size={14} /></button>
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
      <span class="vmw-ico" class:lxc={machine.kind === 'lxc'}><Icon name={machine.kind === 'lxc' ? 'box' : 'monitor'} size={20} /></span>
      <div class="vmw-t">
        <div>
          <h3>{machine.name}</h3>
          <span class="badge mini vm-kind" class:lxc={machine.kind === 'lxc'}>{t(`virt.kind.${machine.kind}`)}</span>
          {#if busy}<span class="badge b-info">{t(`virt.busy.${machine.task?.action}`)}</span>
          {:else}<span class="badge {stateTone(status) === '' ? 'b-ok' : stateTone(status) === 'warn' ? 'b-warn' : 'b-mute'}">{t(stateKey({ state: status, kind: machine.kind }))}</span>{/if}
        </div>
        <small>{[hv ? '' : machine.id, machine.node, info?.addresses[0]].filter(Boolean).join(' · ')}</small>
      </div>
      <button class="btn xs" type="button" aria-label={t('common.close')} onclick={onclose}><Icon name="x" size={14} /></button>
    </div>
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
          <div class="vmw-stat">{@render ring(live ? machine.cpu : 0)}<span class="two-l"><small>{t('health.cpu')}</small><b>{live ? `${Math.round(machine.cpu)}%` : '—'}</b><em>{t('virt.cores', { n: machine.cores })}</em></span></div>
          <div class="vmw-stat">{@render ring(live || status === 'paused' ? memPct(machine) : 0)}<span class="two-l"><small>{t('health.memory')}</small><b>{live || status === 'paused' ? fmtBytes(machine.mem) : '—'}</b><em>{t('virt.ofSize', { size: fmtBytes(machine.max_mem) })}</em></span></div>
          <div class="vmw-stat"><span class="vm-disk"><Icon name="hard-drive" size={18} /></span><span class="two-l"><small>{t('virt.disks')}</small><b>{info?.disk || machine.disk ? fmtBytes(info?.disk || machine.disk) : '—'}</b><em>{info?.storage || (hv ? 'VHDX' : '')}</em></span></div>
        </div>
        <div class="vmw-card">
          <h5>{t('virt.params')}</h5>
          <div class="vmw-facts">
            <div><small>{t(hv ? 'virt.host' : 'virt.node')}</small><span>{machine.node}</span></div>
            {#if hv}<div><small>{t('virt.generation')}</small><span>{info?.generation || '—'}</span></div>
            {:else}<div><small>{t('virt.number')}</small><span class="mono">{machine.id}</span></div>{/if}
            <div><small>{t('virt.uptime')}</small><span>{machine.uptime ? fmtUptime(machine.uptime, units) : '—'}</span></div>
            <div><small>{t('virt.system')}</small><span>{info?.system || '—'}{#if info?.guest_agent === 'none' && live && !hv} <span class="dim">· {t('virt.noAgent')}</span>{/if}</span></div>
            <div><small>{t('virt.autostart')}</small><span>{info ? t(info.autostart ? 'virt.on' : 'virt.off') : '—'}</span></div>
            <div><small>{t('virt.type')}</small><span>{t(machine.kind === 'lxc' ? 'virt.type.lxc' : hv ? 'virt.type.hv' : 'virt.type.qemu')}</span></div>
          </div>
        </div>
        <div class="vmw-card">
          <h5>{t('virt.network')}</h5>
          {#if info?.addresses.length}
            {#each info.addresses as a (a)}
              <div class="vmw-addr"><Icon name="network" size={14} /><span class="mono">{a}</span><button class="btn xs" type="button" title={t('virt.copyAddress')} aria-label={t('virt.copyAddress')} onclick={() => void copy(a)}><Icon name="copy" size={13} /></button></div>
            {/each}
          {:else}<div class="vmw-addr dim"><Icon name="network" size={14} />{t('virt.noAddress')}</div>{/if}
          {#if info?.networks.length}<div class="dim mono" style="font-size:11.5px">{info.networks.join(' · ')}</div>{/if}
        </div>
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
    {#if busy}
      <div class="mdl-f"><div class="d-foot-btns">
        <span class="vm-doing"><span class="spin"><i></i><i></i></span>{t(`virt.busy.${machine.task?.action}`)}</span>
        <span class="grow"></span>
        {#if machine.task?.action === 'shutdown'}<button class="btn sm danger" type="button" disabled={locked} onclick={() => onaction(machine, 'stop', true)}><Icon name="square" size={14} />{t('virt.forceStop')}</button>{/if}
      </div></div>
    {:else if acts.length}
      <div class="mdl-f"><div class="d-foot-btns">
        {#each acts.filter((a) => !isDanger(a)) as a (a)}<button class="btn sm" type="button" disabled={off} onclick={() => onaction(machine, a)}><Icon name={ACTION_ICON[a]} size={14} />{t(`virt.act.${a}`)}</button>{/each}
        <span class="grow"></span>
        {#each acts.filter((a) => isDanger(a)) as a (a)}<button class="btn sm danger" type="button" disabled={off} onclick={() => onaction(machine, a)}><Icon name={ACTION_ICON[a]} size={14} />{t(`virt.act.${a}`)}</button>{/each}
      </div></div>
    {/if}
  </div>
</div>

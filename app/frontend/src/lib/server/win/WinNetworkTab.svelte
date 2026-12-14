<script lang="ts">
  import { visibleInterval } from '../../live';
  import { onMount } from 'svelte';
  import { ApiError, winCall, type ServerDetail, type WinAdapter, type WinNetApply, type WinNetState } from '../../api';
  import CustomSelect from '../../CustomSelect.svelte';
  import { confirmAsk } from '../../dialogs.svelte';
  import { errorText } from '../../errors';
  import Icon from '../../Icon.svelte';
  import { t } from '../../i18n.svelte';
  import Modal from '../../Modal.svelte';
  import { firstAddress, hasGateway, mainAdapter, type NetFact, type NetRow } from '../net-view';
  import NetView from '../NetView.svelte';

  let { s }: { s: ServerDetail } = $props();
  const sid = $derived(s.id);

  let data = $state<WinNetState | null>(null);
  let error = $state('');
  let busy = $state(false);
  let editing = $state<WinAdapter | null>(null);
  /** The adapter of the dialog of details. */
  let openIndex = $state<number | null>(null);
  let pending = $state<{ id: string; deadline: number } | null>(null);
  let left = $state(0);
  let note = $state<{ text: string; bad: boolean } | null>(null);
  let noteTimer: ReturnType<typeof setTimeout> | undefined;
  let fMode = $state<'dhcp' | 'static'>('dhcp');
  let fIp = $state('');
  let fPrefix = $state(24);
  let fGw = $state('');
  let fDns = $state('');
  const modeOptions = $derived([{ v: 'dhcp', t: t('wn.dhcp') }, { v: 'static', t: t('wn.static') }]);

  function say(text: string, bad = false): void {
    note = { text, bad };
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => (note = null), bad ? 8000 : 4000);
  }
  async function load(): Promise<void> {
    try {
      data = await winCall<WinNetState>(sid, 'network', 'state');
      error = '';
      if (data.pending) pending = data.pending;
    } catch (e) {
      error = errorText(e);
    }
  }
  onMount(() => void load());

  // the countdown of a change that waits for its confirmation
  $effect(() => {
    if (!pending) return;
    const tick = (): void => {
      left = Math.max(0, pending ? pending.deadline - Math.floor(Date.now() / 1000) : 0);
      if (left === 0) {
        pending = null;
        say(t('wn.reverted'));
        void load();
      }
    };
    tick();
    const i = visibleInterval(tick, 1000);
    return () => clearInterval(i);
  });

  function edit(a: WinAdapter): void {
    openIndex = null;
    editing = a;
    fMode = a.dhcp ? 'dhcp' : 'static';
    const [ip, pl] = (a.ipv4[0] ?? '').split('/');
    fIp = ip ?? '';
    fPrefix = Number(pl) || 24;
    fGw = a.gateway === '0.0.0.0' ? '' : a.gateway;
    fDns = a.dns.join(', ');
  }
  const speed = (a: WinAdapter): string => (a.speed_mbps ? t('net.speed', { v: a.speed_mbps }) : '—');
  const mode = (a: WinAdapter): string => (a.dhcp ? t('wn.dhcp') : t('wn.static'));
  const row = (a: WinAdapter): NetRow => ({ key: String(a.index), name: a.name, desc: a.description || (a.virtual ? t('wn.virtual') : t('wn.physical')), up: a.up, address: firstAddress(a.ipv4), mode: mode(a), last: speed(a) });
  const main = $derived(mainAdapter(data?.adapters ?? []));
  const facts = $derived.by((): NetFact[] => {
    if (!main) return [];
    return [
      { icon: 'route', label: t('wn.gateway'), lines: [hasGateway(main.gateway) ? main.gateway : '—'], sub: mode(main) },
      { icon: 'globe', label: 'DNS', lines: main.dns.length ? main.dns : ['—'] },
      { icon: 'plug', label: t('wn.mac'), lines: [main.mac || '—'], sub: `MTU ${main.mtu}` },
      { icon: 'activity', label: t('wn.speed'), lines: [speed(main)], sub: main.virtual ? t('wn.virtual') : t('wn.physical') },
    ];
  });
  const shown = $derived(data?.adapters.find((a) => a.index === openIndex) ?? null);

  async function apply(): Promise<void> {
    if (!editing) return;
    const req: WinNetApply = { index: editing.index, mode: fMode, ...(fMode === 'static' ? { ip: fIp.trim(), prefix: fPrefix, gateway: fGw.trim() } : {}), dns: fDns.split(/[,\s]+/).filter(Boolean) };
    if (!(await confirmAsk({ title: t('win.confirm'), text: t('wn.confirmApply'), ok: t('wn.apply'), danger: true }))) return;
    busy = true;
    try {
      const r = await winCall<{ id: string; deadline: number }>(sid, 'network', 'apply', { ...req }, true);
      pending = { id: r.id, deadline: r.deadline };
      editing = null;
    } catch (e) {
      // the answer may never arrive if the change cut the connection: the agent undoes it by itself
      if (e instanceof ApiError && e.status !== 0 && e.status < 500) say(errorText(e), true);
      else say(t('wn.lost'), true);
    } finally {
      busy = false;
    }
  }
  async function settle(action: 'confirm' | 'rollback'): Promise<void> {
    const p = pending;
    if (!p) return;
    try {
      await winCall(sid, 'network', action, { id: p.id });
      pending = null;
      say(t(action === 'confirm' ? 'wn.kept' : 'wn.reverted'));
      await load();
    } catch (e) {
      say(errorText(e), true);
    }
  }
</script>

{#if error && !data}<div class="err">{error}</div>{:else if !data}<p class="dim">{t('win.loading')}</p>{:else}
  <div class="net-page">
    {#if note}<div class="fm-note" class:bad={note.bad}><span>{note.text}</span></div>{/if}
    {#if pending}
      <section class="pending"><div class="count"><b>{left}</b><span>{t('net.pending.seconds')}</span></div>
        <div class="pend-body"><h4>{t('wn.pending', { n: left })}</h4>
          <div class="row"><button class="btn primary" type="button" onclick={() => settle('confirm')}>{t('wn.keep')}</button><button class="btn danger" type="button" onclick={() => settle('rollback')}>{t('wn.revert')}</button></div></div></section>
    {/if}
    <NetView main={main ? row(main) : null} {facts} rows={data.adapters.filter((a) => a.index !== main?.index).map(row)} lastLabel={t('wn.speed')}
      onopen={(key) => (openIndex = Number(key))} onedit={main ? () => main && edit(main) : undefined} editDisabled={busy || !!pending || !s.online} onrefresh={() => void load()} />
  </div>
{/if}

{#if shown}
  {@const a = shown}
  <Modal title={a.name} onclose={() => (openIndex = null)}>
    <div class="chips-s"><span class="state"><span class="dot" class:off={!a.up}></span>{a.up ? t('net.up') : t('net.down')}</span><span class="badge b-mute">{a.virtual ? t('wn.virtual') : t('wn.physical')}</span></div>
    <dl class="d-kv">
      <dt>{t('wn.desc')}</dt><dd>{a.description}</dd>
      <dt>{t('wn.mode')}</dt><dd>{mode(a)}</dd>
      <dt>IPv4</dt><dd class="mono">{a.ipv4.join(', ') || '—'}</dd>
      <dt>{t('wn.gateway')}</dt><dd class="mono">{hasGateway(a.gateway) ? a.gateway : '—'}</dd>
      <dt>DNS</dt><dd class="mono">{a.dns.join(', ') || '—'}</dd>
      <dt>{t('wn.mac')}</dt><dd class="mono">{a.mac || '—'}</dd>
      <dt>MTU</dt><dd>{a.mtu}</dd>
      <dt>{t('wn.speed')}</dt><dd>{speed(a)}</dd>
    </dl>
    {#snippet foot()}<span class="spacer"></span><button class="btn primary" type="button" disabled={busy || !!pending || !s.online} onclick={() => edit(a)}><Icon name="pencil" size={14} />{t('wn.edit')}</button>{/snippet}
  </Modal>
{/if}

{#if editing}
  <Modal title="{t('wn.edit')} · {editing.name}" onclose={() => (editing = null)}>
    <p class="warnbox warn">{t('wn.warnCarrier')}</p>
    <div class="fl"><span>{t('wn.mode')}</span><CustomSelect value={fMode} options={modeOptions} onchange={(v) => (fMode = v as 'dhcp' | 'static')} /></div>
    {#if fMode === 'static'}
      <div class="two"><label class="fl"><span>{t('wn.ip')}</span><span class="field"><input class="mono" bind:value={fIp} placeholder="192.168.1.20" spellcheck="false" /></span></label>
        <label class="fl"><span>{t('wn.prefix')}</span><span class="field"><input type="number" min="1" max="30" bind:value={fPrefix} /></span></label></div>
      <label class="fl"><span>{t('wn.gateway')}</span><span class="field"><input class="mono" bind:value={fGw} placeholder="192.168.1.1" spellcheck="false" /></span></label>
    {/if}
    <label class="fl"><span>{t('wn.dns')}</span><span class="field"><input class="mono" bind:value={fDns} placeholder="1.1.1.1, 8.8.8.8" spellcheck="false" /></span></label>
    {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (editing = null)}>{t('win.cancel')}</button><button class="btn primary" type="button" disabled={busy} onclick={apply}>{t('wn.apply')}</button>{/snippet}
  </Modal>
{/if}

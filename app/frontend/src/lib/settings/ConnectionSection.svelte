<script lang="ts">
  import SetHead from './SetHead.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetBar from './SetBar.svelte';
  import Stepper from './Stepper.svelte';
  import { onMount } from 'svelte';
  import { api, ApiError, type ConnectionLimits, type ConnectionState, type ServerIdentity } from '../api';
  import CopyButton from '../CopyButton.svelte';
  import { isUnauthorized } from '../errors';
  import { t } from '../i18n.svelte';
  import { showToast } from '../toast';

  let { onauthlost }: { onauthlost: () => void } = $props();

  let st = $state<ConnectionState | null>(null);
  let agentPort = $state('');
  let appPort = $state('');
  let loaded = $state(false);
  let busy = $state(false);
  let error = $state('');
  let confirming = $state(false);
  let confirmClose = $state(false);

  const agentNum = $derived(Number.parseInt(agentPort, 10));
  const appNum = $derived(Number.parseInt(appPort, 10));
  const validPort = (n: number, zeroOk: boolean): boolean => (zeroOk && n === 0) || (Number.isInteger(n) && n >= 1 && n <= 65535);
  const valid = $derived(validPort(agentNum, false) && validPort(appNum, false) && /^\d*$/.test(agentPort.trim()) && /^\d*$/.test(appPort.trim()));
  const agentChanged = $derived(!!st && agentNum !== st.agent_port);
  const appChanged = $derived(!!st && appNum !== st.app_port);
  const dirty = $derived(agentChanged || appChanged);
  const blocked = $derived(!!st && (st.blockers.length > 0 || st.move !== null));

  function fail(e: unknown): void {
    if (isUnauthorized(e)) return onauthlost();
    const code = e instanceof ApiError ? e.code : undefined;
    const key = code ? `st.conn.err.${code}` : '';
    error = key && t(key) !== key ? t(key) : t('st.conn.err.failed');
  }
  function fill(s: ConnectionState): void {
    st = s;
    agentPort = String(s.agent_port);
    appPort = String(s.app_port);
  }
  async function load(initial: boolean): Promise<void> {
    try {
      const s = await api.connection();
      if (initial || !dirty) fill(s);
      else st = s; // keep what is being typed; the progress and the blockers still refresh
    } catch (e) {
      fail(e);
    } finally {
      loaded = true;
    }
  }
  async function apply(): Promise<void> {
    if (!st || !valid || !dirty || busy) return;
    if (!confirming) {
      confirming = true;
      return;
    }
    busy = true;
    error = '';
    try {
      fill(await api.connectionSave(agentNum, appNum));
      showToast(t('st.conn.saved'));
    } catch (e) {
      fail(e);
      await load(true); // a refused change may have left something different from what was typed
    } finally {
      busy = false;
      confirming = false;
    }
  }
  async function closeOld(): Promise<void> {
    if (busy) return;
    if (!confirmClose) {
      confirmClose = true;
      return;
    }
    busy = true;
    error = '';
    try {
      fill(await api.connectionCloseOld());
      showToast(t('st.conn.move.closed'));
    } catch (e) {
      fail(e);
    } finally {
      busy = false;
      confirmClose = false;
    }
  }
  // ---- the limits of connections: one set of numbers for the whole system ----
  type Kind = 'terminal' | 'desktop' | 'assistant';
  const KINDS: Kind[] = ['terminal', 'desktop', 'assistant'];
  let limits = $state<ConnectionLimits | null>(null);
  let limitsError = $state('');
  let limitsBusy = $state(false);
  async function loadLimits(): Promise<void> {
    try {
      limits = await api.connectionLimits();
      limitsError = '';
    } catch (e) {
      if (isUnauthorized(e)) return onauthlost();
      limitsError = e instanceof ApiError && e.code ? e.code : t('common.genericError');
    }
  }
  async function setLimit(kind: Kind, n: number): Promise<void> {
    if (!limits || limitsBusy || limits[kind] === n) return;
    limitsBusy = true;
    try {
      const { terminal, desktop, assistant } = limits;
      limits = await api.setConnectionLimits({ terminal, desktop, assistant, [kind]: n });
      showToast(t('st.conn.lim.saved', { name: t(`st.conn.lim.${kind}`), n }));
    } catch (e) {
      if (isUnauthorized(e)) return onauthlost();
      showToast(e instanceof ApiError && e.code ? e.code : t('common.genericError'));
    } finally {
      limitsBusy = false;
    }
  }
  // ---- the name of the server: what the clients show for it in their lists ----
  let ident = $state<ServerIdentity | null>(null);
  let nameDraft = $state('');
  let nameBusy = $state(false);
  let nameError = $state('');
  const nameChanged = $derived(!!ident && nameDraft.trim().replace(/\s+/g, ' ') !== ident.name);
  async function loadName(): Promise<void> {
    try {
      ident = await api.serverIdentity();
      nameDraft = ident.name;
    } catch (e) {
      if (isUnauthorized(e)) return onauthlost();
      nameError = t('common.genericError');
    }
  }
  async function saveName(): Promise<void> {
    if (!ident || nameBusy || !nameChanged) return;
    nameBusy = true;
    nameError = '';
    try {
      ident = await api.setServerName(nameDraft);
      nameDraft = ident.name;
      showToast(t('st.conn.name.saved'));
    } catch (e) {
      if (isUnauthorized(e)) return onauthlost();
      nameError = e instanceof ApiError && e.status === 422 ? t('st.conn.name.err') : t('common.genericError');
    } finally {
      nameBusy = false;
    }
  }
  onMount(() => {
    void loadName();
    void load(true);
    void loadLimits();
    // while agents move, the progress is refreshed
    const timer = setInterval(() => {
      if (st?.move) void load(false);
    }, 3000);
    return () => clearInterval(timer);
  });
</script>

<div class="set-sec">
  <SetHead title={t('st.settings.section.connection')} lead={t('st.settings.lead.connection')} />

  <SetGroup title={t('st.conn.name.title')}>
    <label class="cfg-row">
      <span class="cfg-name"><b>{t('st.conn.name')}</b><small>{t('st.conn.name.hint')}</small></span>
      <span class="field"><input aria-label={t('st.conn.name')} maxlength={ident?.max ?? 40} placeholder={t('st.conn.name.ph')} disabled={!ident || nameBusy} bind:value={nameDraft} oninput={() => (nameError = '')} onkeydown={(e) => { if (e.key === 'Enter') void saveName(); }} /></span>
    </label>
    {#if nameError}<div class="cfg-foot"><div class="err" role="alert">{nameError}</div></div>{/if}
    {#if nameChanged}
      <div class="cfg-foot" style="justify-content:flex-end">
        <button class="btn" type="button" disabled={nameBusy} onclick={() => { nameDraft = ident?.name ?? ''; nameError = ''; }}>{t('common.cancel')}</button>
        <button class="btn primary" type="button" disabled={nameBusy} onclick={() => void saveName()}>{t('common.save')}</button>
      </div>
    {/if}
  </SetGroup>

  {#if !loaded}
    <p class="dim">{t('dash.loading')}</p>
  {:else if st}
    <SetGroup title={t('st.conn.ports')}>
      <label class="cfg-row">
        <span class="cfg-name"><b>{t('st.conn.agent')}</b><small>{t('st.conn.agent.hint')}</small></span>
        <span class="field port"><input inputmode="numeric" maxlength="5" aria-label={t('st.conn.agent')} disabled={blocked || busy} bind:value={agentPort} oninput={() => (confirming = false)} /></span>
      </label>
      {#if st.blockers.length > 0}
        <div class="warnbox warn" role="status">
          <p>{t('st.conn.blockers', { min: st.min_agent })}</p>
          <ul class="plain">{#each st.blockers as a (a.id)}<li><b>{a.name}</b> <span class="dim">{t('st.conn.version', { v: a.version || '?' })}</span></li>{/each}</ul>
        </div>
      {/if}
      <label class="cfg-row">
        <span class="cfg-name"><b>{t('st.conn.app')} <span class="badge {st.app_up ? 'b-ok' : 'b-mute'}">{st.app_up ? t('st.conn.app.up') : t('st.conn.app.down')}</span></b><small>{t('st.conn.app.hint')}</small></span>
        <span class="field port"><input inputmode="numeric" maxlength="5" aria-label={t('st.conn.app')} disabled={busy} bind:value={appPort} oninput={() => (confirming = false)} /></span>
      </label>
      {#if error}<div class="err" role="alert">{error}</div>{/if}
      {#if confirming}
        <p class="warnbox warn" role="status">
          {#if agentChanged}{t('st.conn.confirm.agent', { from: st.agent_port, to: agentNum })}{/if}
          {#if appChanged}{t('st.conn.confirm.app', { from: st.app_port || '—', to: appNum || '—' })}{/if}
        </p>
      {/if}
    </SetGroup>

    {#if st.move}
      <SetGroup title={t('st.conn.move.title')} bare>
      <section class="panel mdl-stack">
        <p>{t('st.conn.move.progress', { from: st.move.from, to: st.move.to, moved: st.move.moved, total: st.move.total })}</p>
        <span class="bar lv-ok"><i style="width:{Math.min(100, (st.move.moved / (st.move.total || 1)) * 100)}%"></i></span>
        {#if st.move.pending.length > 0}
          <p class="dim">{t('st.conn.move.pending')}</p>
          <ul class="plain">
            {#each st.move.pending as a (a.id)}
              <li><b>{a.name}</b> <span class="dim">{t('st.conn.version', { v: a.version || '?' })}</span> <span class="dim">{#if !a.supported}{t('st.conn.move.old')}{:else if !a.online}{t('st.conn.move.offline')}{:else}{t('st.conn.move.waiting')}{/if}</span></li>
            {/each}
          </ul>
        {/if}
        <p class="dim">{t('st.conn.move.links')}</p>
        {#if confirmClose}<p class="warnbox warn" role="status">{t('st.conn.move.close.confirm', { from: st.move.from })}</p>{/if}
        <div class="row">
          <button class="btn" class:danger={confirmClose} type="button" disabled={busy} onclick={() => void closeOld()}>{confirmClose ? t('st.conn.confirm') : t('st.conn.move.close')}</button>
          {#if confirmClose}<button class="btn" type="button" onclick={() => (confirmClose = false)}>{t('common.cancel')}</button>{/if}
        </div>
      </section>
      </SetGroup>
    {/if}
  {/if}

  <SetGroup title={t('st.conn.lim.title')}>
    {#if limitsError}<div class="err" role="alert">{limitsError}</div>
    {:else if !limits}<p class="dim">{t('dash.loading')}</p>
    {:else}
      {#each KINDS as kind (kind)}
        <div class="cfg-row">
          <span class="cfg-name"><b>{t(`st.conn.lim.${kind}`)}</b><small>{t(`st.conn.lim.${kind}.note`)}</small></span>
          <Stepper value={limits[kind]} min={1} max={limits.max} label={t(`st.conn.lim.${kind}`)} disabled={limitsBusy} onchange={(n) => void setLimit(kind, n)} />
        </div>
      {/each}
      <div class="cfg-foot"><small>{t('st.conn.lim.foot')}</small></div>
    {/if}
  </SetGroup>

  {#if loaded && st}
    <SetGroup title={t('st.conn.fp')}>
      <div class="cfg-fp"><code class="mono">{st.fingerprint}</code><CopyButton text={st.fingerprint} /></div>
      <div class="cfg-foot"><small>{t('st.conn.fp.hint')}</small></div>
    </SetGroup>
  {/if}

  {#if st && dirty}
    <SetBar>
      {#if agentChanged}{t('st.conn.bar.agent')} <b>{st.agent_port}</b> → <b>{agentNum}</b>{/if}{#if agentChanged && appChanged}<br />{/if}{#if appChanged}{t('st.conn.bar.app')} <b>{st.app_port || '—'}</b> → <b>{appNum || '—'}</b>{/if}
      <small>{t('st.conn.firewall')}</small>
      {#snippet actions()}
        <button class="btn" type="button" disabled={busy} onclick={() => { if (st) fill(st); confirming = false; error = ''; }}>{t('common.cancel')}</button>
        <button class="btn primary" type="button" disabled={busy || !valid} onclick={() => void apply()}>{confirming ? t('st.conn.confirm') : t('st.conn.apply')}</button>
      {/snippet}
    </SetBar>
  {/if}
</div>

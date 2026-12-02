<script lang="ts">
  import { onMount } from 'svelte';
  import { api, ApiError, type AvailableServer, type ConnectInfo, type Enrollment } from '../api';
  import { isUnauthorized } from '../errors';
  import { t } from '../i18n.svelte';
  import { showToast } from '../toast';
  import Icon from '../Icon.svelte';
  import Hint from './Hint.svelte';
  import KeyBoxes from './KeyBoxes.svelte';
  import OsMark from './OsMark.svelte';

  let { active, host, count = $bindable(0), onadded, onauthlost }: {
    /** The tab is on screen; the list of the connected servers is only refreshed then. */
    active: boolean;
    /** The address of the Linager server the application is connected to (without the port). */
    host: string;
    /** How many requests wait (the badge of the tab). */
    count?: number;
    /** A server was approved or put on the dashboard. */
    onadded: () => void;
    onauthlost: () => void;
  } = $props();

  const POLL_MS = 5000;
  const KEY_LENGTH = 9; // XXXX-XXXX

  let items = $state<Enrollment[]>([]);
  let available = $state<AvailableServer[]>([]);
  let connect = $state<ConnectInfo | null>(null);
  let loaded = $state(false);
  let keys = $state<Record<string, string>>({});
  let errors = $state<Record<string, string>>({});
  let busy = $state<Record<string, boolean>>({});

  /** The request on the right: the one picked, else the first. */
  let picked = $state('');
  const current = $derived(items.find((i) => i.id === picked) ?? items[0]);
  const typed = (item: Enrollment): boolean => !item.needs_key || (keys[item.id] ?? '').length === KEY_LENGTH;

  // The agent port is not the application port, so the address is the one the application connected to; the other
  // names the agent-port certificate was issued for are listed as alternatives.
  const connectTarget = $derived(connect ? `${host}:${connect.port}` : '');
  const otherHosts = $derived((connect?.hosts ?? []).filter((h) => h.toLowerCase() !== host.toLowerCase() && h !== 'localhost' && h !== '127.0.0.1' && h !== '::1'));

  /** Uppercase, strip anything but A-Z/0-9, keep 8 chars and insert the dash after 4. */
  function formatKey(raw: string): string {
    const clean = raw.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 8);
    return clean.length > 4 ? `${clean.slice(0, 4)}-${clean.slice(4)}` : clean;
  }
  function onKeyInput(id: string, event: Event): void {
    const input = event.currentTarget as HTMLInputElement;
    const formatted = formatKey(input.value);
    input.value = formatted;
    keys[id] = formatted;
    errors[id] = '';
  }

  async function loadEnrollments(): Promise<void> {
    try {
      items = await api.enrollments();
      count = items.length;
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
    } finally {
      loaded = true;
    }
  }
  async function loadAvailable(): Promise<void> {
    try {
      available = await api.availableServers();
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
    }
  }
  const refresh = (): Promise<unknown> => Promise.all([loadEnrollments(), active ? loadAvailable() : Promise.resolve()]);
  async function loadConnect(): Promise<void> {
    try {
      connect = await api.connectInfo();
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
    }
  }
  async function copy(text: string): Promise<void> {
    try {
      await navigator.clipboard.writeText(text);
      showToast(t('st.common.copied'));
    } catch {
      showToast(t('st.common.copyFailed'));
    }
  }

  async function approve(item: Enrollment): Promise<void> {
    const key = item.needs_key ? (keys[item.id] ?? '') : '';
    if ((item.needs_key && key.length !== KEY_LENGTH) || busy[item.id]) return;
    busy[item.id] = true;
    errors[item.id] = '';
    try {
      await api.approveEnrollment(item.id, key);
      showToast(t('asv.confirm.approved', { name: item.hostname }));
      onadded();
      await Promise.all([loadEnrollments(), loadAvailable()]);
    } catch (e) {
      if (isUnauthorized(e)) return onauthlost();
      if (e instanceof ApiError && e.status === 422) errors[item.id] = t('asv.confirm.invalidKey');
      else if (e instanceof ApiError && e.status === 410) {
        showToast(t('asv.confirm.tooMany'));
        await loadEnrollments();
      } else errors[item.id] = t('common.genericError');
    } finally {
      busy[item.id] = false;
    }
  }
  async function reject(item: Enrollment): Promise<void> {
    if (busy[item.id]) return;
    busy[item.id] = true;
    errors[item.id] = '';
    try {
      await api.rejectEnrollment(item.id);
      showToast(t('asv.confirm.rejected'));
      await loadEnrollments();
    } catch (e) {
      if (isUnauthorized(e)) return onauthlost();
      errors[item.id] = t('common.genericError');
    } finally {
      busy[item.id] = false;
    }
  }
  async function add(server: AvailableServer): Promise<void> {
    if (busy[server.id]) return;
    busy[server.id] = true;
    try {
      await api.dashboardAdd(server.id);
      showToast(t('asv.avail.added', { name: server.name }));
      onadded();
      await loadAvailable();
    } catch (e) {
      if (isUnauthorized(e)) return onauthlost();
      if (e instanceof ApiError && e.status === 409) await loadAvailable();
      else showToast(t('common.genericError'));
    } finally {
      busy[server.id] = false;
    }
  }

  // Coming back to the tab shows fresh data at once.
  $effect(() => {
    if (active) void loadAvailable();
  });
  onMount(() => {
    void loadEnrollments();
    void loadConnect();
    const timer = setInterval(() => void refresh(), POLL_MS);
    return () => clearInterval(timer);
  });
</script>

<section class="asv-col">
  <div class="asv-block">
    <div class="asv-head"><span class="asv-lbl">{t('asv.confirm.pending')}</span></div>
    {#if !loaded}<p class="dim">{t('dash.loading')}</p>
    {:else if items.length === 0}<p class="dim">{t('asv.confirm.none')}</p>
    {:else}
      <div class="asv-list">
        {#each items as item (item.id)}
          <button type="button" class="asv-item" aria-current={current?.id === item.id} onclick={() => (picked = item.id)}>
            <OsMark os={item.os} />
            <span class="asv-txt"><b>{item.hostname}</b><small>{item.remote_addr}</small></span>
            <span class="badge {item.needs_key ? 'b-warn' : 'b-info'}">{t(item.needs_key ? 'asv.confirm.needsKey' : 'asv.confirm.badgeLink')}</span>
          </button>
        {/each}
      </div>
    {/if}
  </div>

  {#if available.length > 0}
    <div class="asv-block">
      <div class="asv-head"><span class="asv-lbl">{t('asv.avail.title')}</span></div>
      <div class="asv-group">
        {#each available as server (server.id)}
          <div>
            <OsMark os={server.os} />
            <span class="asv-txt"><b>{server.name}</b><small>{server.address} · {server.os}</small></span>
            <button class="btn sm" type="button" disabled={busy[server.id]} onclick={() => void add(server)}><Icon name="plus" size={13} />{t('asv.avail.add')}</button>
          </div>
        {/each}
      </div>
    </div>
  {/if}

  {#if connect}
    <div class="asv-block asv-foot">
      <div class="asv-head"><span class="asv-lbl">{t('asv.connect.title')}</span><Hint text={t('asv.connect.hint')} up /></div>
      <div class="asv-group">
        <div>
          <span class="asv-txt"><small>{t('asv.connect.addrPort')}{otherHosts.length > 0 ? ` · ${t('asv.connect.also', { list: otherHosts.join(', ') })}` : ''}</small><b class="mono">{connectTarget}</b></span>
          <button class="btn sm icon" type="button" title={t('asv.connect.copy')} aria-label={t('asv.connect.copy')} onclick={() => void copy(connectTarget)}><Icon name="copy" size={14} /></button>
        </div>
        <div>
          <span class="asv-txt"><small>{t('asv.connect.fingerprint')}</small><b class="mono">{connect.fingerprint}</b></span>
          <button class="btn sm icon" type="button" title={t('asv.connect.copyFp')} aria-label={t('asv.connect.copyFp')} onclick={() => void copy(connect!.fingerprint)}><Icon name="copy" size={14} /></button>
        </div>
      </div>
    </div>
  {/if}
</section>

<section class="asv-col right">
  {#if current}
    {@const item = current}
    <div class="asv-title">
      <OsMark os={item.os} />
      <b>{item.hostname}</b>
      <span class="badge {item.needs_key ? 'b-warn' : 'b-info'}">{item.needs_key ? t('asv.confirm.needsKey') : t('asv.confirm.byLink', { via: item.via ?? '' })}</span>
    </div>
    <div class="asv-card">
      <dl class="asv-dl">
        <dt>{t('asv.confirm.system')}</dt><dd>{item.os}{item.agent_version ? ` · ${t('asv.confirm.agent', { version: item.agent_version })}` : ''}</dd>
        <dt>{t('asv.confirm.address')}</dt><dd class="mono">{item.address}</dd>
        <dt>{t('asv.confirm.from')}</dt><dd class="mono">{item.remote_addr}</dd>
        <dt>{t('asv.confirm.fingerprint')}</dt><dd class="mono">{item.key_fingerprint}</dd>
      </dl>
    </div>
    {#if item.needs_key}
      <div class="asv-card asv-codes">
        <span class="asv-lbl">{t('asv.confirm.code')}</span>
        <span class="asv-code">{item.verify_code}</span>
        <span class="asv-lbl">{t('asv.confirm.keyLabel')}</span>
        {#key item.id}
          <KeyBoxes value={keys[item.id] ?? ''} label={t('asv.confirm.keyLabel')} oninput={(e) => onKeyInput(item.id, e)} onenter={() => void approve(item)} />
        {/key}
      </div>
    {:else}
      <div class="asv-note ok"><Icon name="shield-check" size={16} /><span>{t('asv.confirm.viaInfo')}</span></div>
    {/if}
    {#if errors[item.id]}<div class="err" role="alert">{errors[item.id]}</div>{/if}
    <div class="asv-foot asv-act">
      <button class="btn danger" type="button" disabled={busy[item.id]} onclick={() => void reject(item)}>{t('asv.confirm.reject')}</button>
      <button class="btn primary" type="button" disabled={busy[item.id] || !typed(item)} onclick={() => void approve(item)}><Icon name="check" size={14} />{t('asv.confirm.approve')}</button>
    </div>
  {:else}
    <div class="asv-head"><span class="asv-lbl">{t('asv.confirm.request')}</span></div>
    {#if loaded}<div class="asv-empty"><Icon name="circle-check" size={30} /><b>{t('asv.confirm.allDone')}</b><span>{t('asv.confirm.allDoneHint')}</span></div>{/if}
  {/if}
</section>

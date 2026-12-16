<script lang="ts">
  import SetHead from './SetHead.svelte';
  import { onMount } from 'svelte';
  import { api, ApiError } from '../api';
  import CopyButton from '../CopyButton.svelte';
  import { confirmAsk } from '../dialogs.svelte';
  import { isUnauthorized } from '../errors';
  import { i18n, t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { showToast } from '../toast';
  import { behind, hasNewCA, moved, needsAttention, notReady, type CertAgent, type CertClient, type CertState } from './certificates-util';

  // The certificates of the server and of the agents. Two branches: what the agents and the applications trust (the server
  // certificate; a new one carries the signature of the one before it, so nobody is paired again) and what the server
  // trusts (the CA that signs the certificates of the agents).
  let { onauthlost }: { onauthlost: () => void } = $props();

  let st = $state<CertState | null>(null);
  let tab = $state<'server' | 'agents'>('server');
  let only = $state(false);
  let busy = $state(false);
  let error = $state('');
  let asking = $state(false);

  const late = $derived(st ? behind(st) : { agents: [], clients: [] });
  const unready = $derived(st ? notReady(st) : { agents: [], clients: [] });
  const moving = $derived(late.agents.length + late.clients.length > 0);
  const waiting = $derived(unready.agents.length + unready.clients.length > 0);
  const attention = $derived(st ? st.agents.filter((a) => needsAttention(st!, a)) : []);
  const rows = $derived(st ? (only ? attention : st.agents) : []);
  const oldCA = $derived(st && st.ca.previous ? st.agents.filter((a) => !hasNewCA(st!, a)) : []);

  const day = (v: string | null): string => (v ? new Date(v).toLocaleDateString(i18n.locale, { day: 'numeric', month: 'long', year: 'numeric' }) : '—');
  const short = (v: string | null): string => (v ? new Date(v).toLocaleDateString(i18n.locale) : '—');
  const years = (v: string): number => Math.max(0, Math.floor((new Date(v).getTime() - Date.now()) / (365.25 * 86_400_000)));
  const clientName = (c: CertClient): string => [c.name || c.platform, c.login].filter(Boolean).join(', ');

  function fail(e: unknown): void {
    if (isUnauthorized(e)) return onauthlost();
    error = e instanceof ApiError && e.code === 'previous_ca' ? t('st.cert.err.previousCa') : t('st.cert.err.failed');
  }
  async function load(): Promise<void> {
    try {
      st = await api.certificates();
      error = '';
    } catch (e) {
      // the connections are closed for a moment after a new server certificate: the next look tells
      if (!st) fail(e);
      else if (isUnauthorized(e)) onauthlost();
    }
  }
  onMount(() => {
    void load();
    const timer = setInterval(() => void load(), 5000);
    return () => clearInterval(timer);
  });

  async function act(what: () => Promise<CertState | { sent: number }>, done: string): Promise<void> {
    if (busy) return;
    busy = true;
    error = '';
    try {
      const r = await what();
      if ('server' in r) st = r;
      showToast(done);
    } catch (e) {
      fail(e);
    } finally {
      busy = false;
    }
    void load();
  }
  function replaceServer(): void {
    asking = false;
    void act(() => api.certificateReplaceServer(), t('st.cert.server.done'));
  }
  async function replaceCA(): Promise<void> {
    if (!(await confirmAsk({ title: t('st.cert.ca.ask.title'), text: t('st.cert.ca.ask.text'), ok: t('st.cert.issue') }))) return;
    await act(() => api.certificateReplaceCA(), t('st.cert.ca.done'));
  }
  async function dropCA(): Promise<void> {
    const names = oldCA.map((a) => a.name).join(', ');
    const text = oldCA.length ? t('st.cert.ca.drop.lost', { names }) : t('st.cert.ca.drop.text');
    if (!(await confirmAsk({ title: t('st.cert.ca.drop.title'), text, ok: t('st.cert.ca.drop'), danger: true }))) return;
    await act(() => api.certificateDropCA(), t('st.cert.ca.dropped'));
  }
  const reissue = (a?: CertAgent): Promise<void> => act(() => api.certificateReissue(a?.id), t('st.cert.agents.sent'));
</script>

{#snippet bar(label: string, done: number, all: number)}
  <div class="crt-prog"><span>{label}</span><span class="bar lv-ok"><i style="width:{all ? (done / all) * 100 : 100}%"></i></span><b>{t('st.cert.of', { n: done, total: all })}</b></div>
{/snippet}

{#snippet line(online: boolean, name: string, text: string)}
  <div class="crt-late"><span class="dot {online ? 'warn' : 'off'}"></span><b>{name}</b><span>{text}</span></div>
{/snippet}

<div class="set-sec wide crt">
  <SetHead title={t('st.settings.section.certificates')} lead={t('st.settings.lead.certificates')} />
  <div class="upd-tabs" role="tablist" aria-label={t('st.settings.section.certificates')}>
    <button type="button" role="tab" aria-selected={tab === 'server'} class:on={tab === 'server'} onclick={() => (tab = 'server')}>{t('st.cert.tab.server')}</button>
    <button type="button" role="tab" aria-selected={tab === 'agents'} class:on={tab === 'agents'} onclick={() => (tab = 'agents')}>{t('st.cert.tab.agents')}</button>
  </div>
  {#if error}<div class="err" role="alert">{error}</div>{/if}
  {#if !st}
    {#if !error}<p class="dim">{t('dash.loading')}</p>{/if}
  {:else if tab === 'server'}
    <div class="crt-branch">
      <h4>{t('st.cert.server.branch')}</h4>
      <div class="panel blk">
        <div class="crt-ph">
          <Icon name="lock" size={16} /><b>{t('st.cert.server.title', { n: st.server.generation })}</b><span class="badge b-ok">{t('st.cert.active')}</span><span class="grow"></span>
          <button class="btn sm primary" type="button" disabled={busy} onclick={() => (asking = true)}><Icon name="refresh-cw" size={13} />{t('st.cert.issueNew')}</button>
        </div>
        <div class="crt-facts">
          <div><small>{t('st.cert.issued')}</small><b>{day(st.server.issued)}</b></div>
          <div><small>{t('st.cert.until')}</small><b>{day(st.server.not_after)}</b></div>
          <div><small>{t('st.cert.left')}</small><b>{t('st.cert.years', { n: years(st.server.not_after) })}</b></div>
        </div>
        <div class="crt-fp"><span>{t('st.cert.fp.main')}</span><code>{st.server.fingerprint}</code><CopyButton text={st.server.fingerprint} /></div>
        <div class="crt-fp"><span>{t('st.cert.fp.alt')}</span><code>{st.server.fingerprint_alt}</code><CopyButton text={st.server.fingerprint_alt} /></div>
        <p class="crt-hint">{t('st.cert.server.how')}</p>
      </div>

      {#if moving}
        <div class="panel blk">
          <div class="crt-ph"><Icon name="check" size={16} /><b>{t('st.cert.move.title', { n: st.server.generation })}</b></div>
          {@render bar(t('st.cert.agents'), st.agents.filter((a) => moved(st!, a)).length, st.agents.length)}
          {@render bar(t('st.cert.clients'), st.clients.filter((c) => moved(st!, c)).length, st.clients.length)}
          {#each late.agents as a (a.id)}
            {@render line(a.online, a.name, a.ready ? t('st.cert.move.agent') : t('st.cert.move.old', { version: a.version }))}
          {/each}
          {#each late.clients as c (c.id)}
            {@render line(false, clientName(c), c.ready ? t('st.cert.move.client') : t('st.cert.move.old', { version: c.version }))}
          {/each}
          <p class="crt-hint">{t('st.cert.move.note')}</p>
        </div>
      {:else if waiting}
        <div class="panel blk">
          <div class="crt-ph"><Icon name="shield-check" size={16} /><b>{t('st.cert.ready.title')}</b></div>
          {@render bar(t('st.cert.agents'), st.agents.length - unready.agents.length, st.agents.length)}
          {@render bar(t('st.cert.clients'), st.clients.length - unready.clients.length, st.clients.length)}
          {#each unready.agents as a (a.id)}
            {@render line(a.online, a.name, t('st.cert.ready.agent', { version: a.version || '—', min: st.min_version }))}
          {/each}
          {#each unready.clients as c (c.id)}
            {@render line(false, clientName(c), t('st.cert.ready.client', { version: c.version || '—', min: st.min_version }))}
          {/each}
          <p class="crt-hint">{t('st.cert.ready.note')}</p>
        </div>
      {/if}
    </div>

    <div class="crt-branch">
      <h4>{t('st.cert.ca.branch')}</h4>
      <p class="crt-hint">{t('st.cert.ca.separate')}</p>
      <div class="panel blk">
        <div class="crt-ph">
          <Icon name="server" size={16} /><b>{t('st.cert.ca.title', { n: st.ca.generation })}</b><span class="badge b-ok">{t('st.cert.active')}</span><span class="grow"></span>
          <button class="btn sm" type="button" disabled={busy || st.ca.previous} title={st.ca.previous ? t('st.cert.err.previousCa') : ''} onclick={() => void replaceCA()}><Icon name="refresh-cw" size={13} />{t('st.cert.ca.issue')}</button>
        </div>
        <div class="crt-facts">
          <div><small>{t('st.cert.issued')}</small><b>{day(st.ca.issued)}</b></div>
          <div><small>{t('st.cert.until')}</small><b>{day(st.ca.not_after)}</b></div>
          <div><small>{t('st.cert.ca.agents')}</small><b>{st.agents.length}</b></div>
        </div>
        {#if st.ca.previous}
          {@render bar(t('st.cert.agents'), st.agents.length - oldCA.length, st.agents.length)}
          {#each oldCA as a (a.id)}
            {@render line(a.online, a.name, t('st.cert.ca.waits'))}
          {/each}
          <button class="btn sm" type="button" disabled={busy} onclick={() => void dropCA()}>{t('st.cert.ca.drop')}</button>
        {/if}
      </div>
    </div>
  {:else}
    <div class="crt-head">
      <div class="chips">
        <button class="chip" type="button" aria-pressed={!only} onclick={() => (only = false)}>{t('st.cert.filter.all')}<em>{st.agents.length}</em></button>
        <button class="chip" type="button" aria-pressed={only} onclick={() => (only = true)}>{t('st.cert.filter.attention')}<em>{attention.length}</em></button>
      </div>
      <span class="grow"></span>
      <button class="btn sm" type="button" disabled={busy || !st.agents.some((a) => a.online)} onclick={() => void reissue()}><Icon name="refresh-cw" size={13} />{t('st.cert.agents.reissueAll')}</button>
    </div>
    <div class="tbl-wrap">
      <table class="tbl">
        <thead><tr><th>{t('st.cert.col.device')}</th><th>{t('st.cert.col.agent')}</th><th>{t('st.cert.col.until')}</th><th>{t('st.cert.col.server')}</th><th></th></tr></thead>
        <tbody>
          {#each rows as a (a.id)}
            <tr>
              <td><span class="dot {a.online ? '' : 'off'}"></span><b>{a.name}</b><div class="crt-sub">{a.os}</div></td>
              <td class="mono">{a.version || '—'}</td>
              <td>{short(a.not_after)}{#if a.ca}<div class="crt-sub">{t('st.cert.col.ca', { n: a.ca })}</div>{/if}</td>
              <td>
                {#if !a.ready}<span class="badge b-warn">{t('st.cert.update')}</span>
                {:else if moved(st, a)}<span class="badge b-ok">№{st.server.generation}</span>
                {:else}<span class="badge b-warn">№{a.server_generation || 1}</span>{/if}
              </td>
              <td class="r"><button class="btn flat sm icon" type="button" disabled={busy || !a.online} onclick={() => void reissue(a)} title={a.online ? t('st.cert.agents.reissue') : t('st.cert.offline')} aria-label={a.online ? t('st.cert.agents.reissue') : t('st.cert.offline')}><Icon name="rotate-ccw" size={14} /></button></td>
            </tr>
          {:else}
            <tr><td colspan="5" class="dim">{t(st.agents.length ? 'st.cert.agents.fine' : 'st.cert.agents.none')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
    <p class="crt-hint">{t('st.cert.agents.note')}</p>
  {/if}
</div>

{#if asking && st}
  <div class="dlg-scrim" role="presentation">
    <div class="dlg crt-dlg" role="dialog" aria-modal="true" aria-label={t('st.cert.server.ask.title')}>
      <h3>{t('st.cert.server.ask.title')}</h3>
      <p>{t('st.cert.server.ask.text')}</p>
      {#if waiting}
        <div class="crt-warn"><Icon name="triangle-alert" size={15} /><span>{t('st.cert.server.ask.lost', { names: [...unready.agents.map((a) => a.name), ...unready.clients.map(clientName)].join(', ') })}</span></div>
      {/if}
      <ul>
        <li>{t('st.cert.server.ask.noBack')}</li>
        <li>{t('st.cert.server.ask.commands')}</li>
        <li>{t('st.cert.server.ask.backup')}</li>
      </ul>
      <div class="row end">
        <button class="btn" type="button" onclick={() => (asking = false)}>{t('common.cancel')}</button>
        <button class="btn primary" type="button" disabled={busy} onclick={replaceServer}>{t('st.cert.issue')}</button>
      </div>
    </div>
  </div>
{/if}

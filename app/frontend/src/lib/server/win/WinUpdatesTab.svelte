<script lang="ts">
  import { onDestroy } from 'svelte';
  import { openStream, winCall, type ServerDetail, type WinUpdate } from '../../api';
  import { confirmAsk } from '../../dialogs.svelte';
  import { errorText } from '../../errors';
  import Icon from '../../Icon.svelte';
  import { t } from '../../i18n.svelte';
  import { endWin, feedWin, newWinRun, type WinState } from './win-updates';

  // The same page as the packages of Linux (UpdatesTab.svelte). The list is searched for on the computer, on request.
  let { s }: { s: ServerDetail } = $props();
  const sid = $derived(s.id);

  let list = $state<WinUpdate[] | null>(null);
  let checkedAt = $state<Date | null>(null);
  let rebootPending = $state(false);
  let searching = $state(false);
  let error = $state('');
  let sel = $state<Record<string, boolean>>({});
  let filter = $state<'all' | 'security'>('all');
  let installing = $state(false);
  let run = $state(newWinRun());
  let runErr = $state('');
  let socket: WebSocket | null = null;

  async function check(): Promise<void> {
    searching = true;
    error = '';
    try {
      const r = await winCall<{ updates: WinUpdate[]; reboot_pending: boolean }>(sid, 'winupdate', 'list');
      // the first list selects everything; a refresh keeps the choice
      sel = Object.fromEntries(r.updates.map((u) => [u.id, sel[u.id] ?? true]));
      list = r.updates;
      rebootPending = r.reboot_pending;
      checkedAt = new Date();
    } catch (e) {
      error = errorText(e);
    } finally {
      searching = false;
    }
  }

  /** The button "Check": the marks of the last installation go away. */
  function recheck(): void {
    run = newWinRun();
    runErr = '';
    void check();
  }

  const shown = $derived((list ?? []).filter((u) => filter === 'all' || u.security));
  const chosen = $derived((list ?? []).filter((u) => sel[u.id]).map((u) => u.id));
  const allOn = $derived(shown.length > 0 && shown.every((u) => sel[u.id]));
  const busy = $derived(searching || installing);
  const has = $derived({ security: shown.some((u) => u.security), reboot: shown.some((u) => u.need_reboot), state: shown.some((u) => run.states[u.title]) });
  function toggleAll(): void {
    const on = !allOn;
    for (const u of shown) sel[u.id] = on;
  }

  async function install(): Promise<void> {
    if (chosen.length === 0 || busy) return;
    if (!(await confirmAsk({ title: t('sp.upd.install'), text: t('wup.confirm', { n: chosen.length }), ok: t('sp.upd.install') }))) return;
    // the server takes up to 200 ids; no ids at all means everything
    const ids = chosen.length > 200 && chosen.length === list?.length ? '' : chosen.join(',');
    run = newWinRun();
    runErr = '';
    installing = true;
    const ws = openStream(sid, 'winupdate', ids ? { ids } : {});
    socket = ws;
    const dec = new TextDecoder();
    let done = false;
    const finish = (): void => {
      if (done) return;
      done = true;
      installing = false;
      socket = null;
      endWin(run);
      if (run.failure) runErr ||= run.failure;
      void check();
    };
    ws.onmessage = (ev: MessageEvent<unknown>) => {
      if (typeof ev.data !== 'string') {
        feedWin(run, dec.decode(new Uint8Array(ev.data as ArrayBuffer), { stream: true }));
        return;
      }
      try {
        const f = JSON.parse(ev.data) as { closed?: unknown; error?: unknown };
        if (f.error !== undefined) runErr = String(f.error);
        if (f.closed !== undefined) {
          finish();
          ws.close();
        }
      } catch {
        // not JSON: nothing to show
      }
    };
    ws.onclose = finish;
  }
  onDestroy(() => {
    if (socket) socket.onclose = null;
    socket?.close();
  });

  const size = (b: number): string => (b <= 0 ? '' : b > 1 << 20 ? `${(b / (1 << 20)).toFixed(1)} MB` : `${Math.max(1, Math.round(b / 1024))} KB`);
  const about = (u: WinUpdate): string => [u.kb, size(u.size)].filter(Boolean).join(' · ');
  const stateTone = (v: WinState): string => (v === 'done' ? 'b-ok' : v === 'error' ? 'b-crit' : v === 'running' ? 'b-info' : 'b-mute');
  const stateIcon = (v: WinState): string => (v === 'done' ? 'circle-check' : v === 'error' ? 'circle-x' : v === 'running' ? 'refresh-cw' : 'clock');
  const securityTitle = (u: WinUpdate): string => t('sp.upd.mark.security') + (u.severity ? ` · ${u.severity}` : '');
</script>

<div class="sp-fill">
  <div class="sp-tools">
    <button class="btn flat sm" type="button" disabled={busy || !s.online} onclick={recheck}><Icon name="refresh-cw" size={14} />{t('sp.upd.check')}</button>
    <button class="btn sm primary" type="button" disabled={busy || !s.online || chosen.length === 0} onclick={install}><Icon name="download" size={14} />{t('sp.upd.install')}{chosen.length > 0 ? ` (${chosen.length})` : ''}</button>
    <button class="chip" type="button" aria-pressed={filter === 'security'} onclick={() => (filter = filter === 'security' ? 'all' : 'security')}>{t('sp.upd.security')}</button>
    <span class="grow"></span>
    {#if list}<span class="dim">{t('sp.upd.count', { n: list.length })}{#if checkedAt}{' · '}{t('sp.upd.checked', { v: checkedAt.toLocaleString() })}{/if}</span>{/if}
  </div>
  {#if error}<div class="err" role="alert">{error}</div>{/if}
  {#if runErr}<div class="err" role="alert">{runErr}</div>{/if}
  {#if rebootPending || s.sample?.reboot_required}<div class="banner">{t('wup.rebootPending')}</div>{/if}
  {#if busy}
    <div class="run-line"><span class="dim">{installing ? t('sp.upd.installing') : t('wup.checking')}{installing && run.stage ? ` · ${t(`sp.upd.${run.stage}`)}` : ''}</span>
      <span class="bar busy"><i></i></span></div>
  {/if}
  <div class="panel flush fill"><table class="tbl compact fixed">
    <thead><tr><th class="ck-c" style="width:40px"><input type="checkbox" aria-label={t('sp.upd.all')} checked={allOn} disabled={busy || shown.length === 0} onchange={toggleAll} /></th><th>{t('wup.colTitle')}</th><th style="width:210px">{t('wup.colAbout')}</th><th style="width:120px"></th></tr></thead>
    <tbody>
      {#each shown as u (u.id)}
        {@const state = run.states[u.title]}
        <tr>
          <td class="ck-c"><input type="checkbox" aria-label={u.title} bind:checked={sel[u.id]} disabled={busy} /></td>
          <td class="mono" title={u.title}><b>{u.title}</b></td>
          {#if run.messages[u.title]}<td class="mono bad-t" title={t('wup.result', { v: run.messages[u.title] })}>{t('wup.result', { v: run.messages[u.title] })}</td>{:else}<td class="mono dim">{about(u)}</td>{/if}
          <td class="r"><span class="pk-marks">
            {#if u.security}<span class="badge b-warn" role="img" title={securityTitle(u)} aria-label={securityTitle(u)}><Icon name="shield" size={13} /></span>{:else if has.security}<span class="pk-gap"></span>{/if}
            {#if u.need_reboot}<span class="badge b-mute" role="img" title={t('sp.upd.mark.reboot')} aria-label={t('sp.upd.mark.reboot')}><Icon name="power" size={13} /></span>{:else if has.reboot}<span class="pk-gap"></span>{/if}
            {#if state}<span class="badge {stateTone(state)}" role="img" title={t(`sp.upd.st.${state}`)} aria-label={t(`sp.upd.st.${state}`)}><span class:spin={state === 'running'}><Icon name={stateIcon(state)} size={14} /></span></span>{:else if has.state}<span class="pk-gap"></span>{/if}
          </span></td>
        </tr>
      {:else}
        <tr><td colspan="4" class="dim">{list === null ? (searching ? t('wup.checking') : t('wup.first')) : t('sp.upd.none')}</td></tr>
      {/each}
    </tbody>
  </table></div>
</div>

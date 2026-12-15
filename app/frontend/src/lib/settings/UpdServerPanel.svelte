<script lang="ts">
  import type { UpdateStep, UpdatesInfo } from '../api';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import { fmtDateTime, fmtDuration, SERVER_STEPS } from './upd-format';

  let { info, busy, restarting, channelBusy, checking, oncheck, onchannel, onupdate }: {
    info: UpdatesInfo;
    /** Server update running or being started. */
    busy: boolean;
    restarting: boolean;
    channelBusy: boolean;
    /** The releases are being asked for. */
    checking: boolean;
    oncheck: () => void;
    onchannel: (channel: 'stable' | 'beta') => void;
    onupdate: (version: string) => void;
  } = $props();

  let confirmOpen = $state(false);
  let notesOpen = $state(false);

  const srv = $derived(info.server);
  const run = $derived(srv.update_run);
  const available = $derived(srv.available);
  const canUpdate = $derived(Boolean(available) && srv.can_update);
  const noUpdater = $derived(Boolean(available) && !srv.can_update);

  // The progress of a server update is a dialog: it opens when the update is confirmed (or a run is seen going on), and
  // after a good result it closes by itself in 5 seconds or by the OK button.
  const CLOSE_AFTER_MS = 5000;
  let statusOpen = $state(false);
  /** The run that was the latest before the update was confirmed: its state is not the one of the new update. */
  let staleRun = $state('');
  /** The run whose dialog the person closed; it is not opened again. */
  let dismissedRun = $state('');
  const freshRun = $derived(run.run_id !== staleRun);
  const finished = $derived(freshRun && (run.state === 'done' || run.state === 'failed' || run.state === 'rolled_back'));
  const working = $derived(!finished);

  $effect(() => {
    if ((run.state === 'running' || restarting) && run.run_id !== dismissedRun) statusOpen = true;
  });
  $effect(() => {
    if (!statusOpen || !finished || run.state !== 'done') return;
    const timer = setTimeout(closeStatus, CLOSE_AFTER_MS);
    return () => clearTimeout(timer);
  });
  // the update did not start (the request failed): nothing to show
  $effect(() => {
    if (statusOpen && !busy && !restarting && !freshRun) statusOpen = false;
  });
  function closeStatus(): void {
    statusOpen = false;
    dismissedRun = run.run_id;
  }
  function stepState(id: UpdateStep['id']): UpdateStep['state'] {
    return freshRun ? (run.steps?.find((s) => s.id === id)?.state ?? 'pending') : 'pending';
  }

  // The server is stopped by the update for a few seconds, so for that time nothing can tell which step is going on: the
  // steps that were not finished at that moment are shown as "going on", and the real result appears when it is back.
  let now = $state(Date.now());
  let restartSince = $state(0);
  $effect(() => {
    if (!restarting) {
      restartSince = 0;
      return;
    }
    restartSince = now = Date.now();
    const timer = setInterval(() => (now = Date.now()), 1000);
    return () => clearInterval(timer);
  });
  const waiting = $derived(restarting && freshRun && !finished);
  const waitedSec = $derived(restartSince ? Math.max(0, Math.round((now - restartSince) / 1000)) : 0);
  function shownState(id: UpdateStep['id']): UpdateStep['state'] | 'unknown' {
    const st = stepState(id);
    return waiting && st !== 'done' && st !== 'failed' ? 'unknown' : st;
  }
  /** How long a finished step took ("" while it has not finished or the times are not known). */
  function took(id: UpdateStep['id']): string {
    const step = freshRun ? run.steps?.find((s) => s.id === id) : undefined;
    if (!step || (step.state !== 'done' && step.state !== 'failed') || !step.started_ms || !step.finished_ms) return '';
    return fmtDuration(step.finished_ms - step.started_ms);
  }

  const notes = $derived(srv.notes ?? []);
  const notesVersion = $derived(srv.notes_version ?? available ?? srv.current);
  // the same names as in the settings of the application ("Стабильный", "Бета"), not the raw values
  const channels = $derived([{ v: 'stable', t: t('set.upd.ch.stable') }, { v: 'beta', t: t('set.upd.ch.beta') }]);

  function confirmUpdate(): void {
    confirmOpen = false;
    if (!available) return;
    staleRun = run.run_id;
    dismissedRun = '';
    statusOpen = true;
    onupdate(available);
  }
</script>

<section>
  <h4 class="gr-t">{t('st.upd.srv.title')}</h4>
  <div class="pf-list">
    <div class="pfr gr">
      <span class="gr-l">
        <span class="mono gr-ver">{srv.current}{#if available}<span class="dim"> → </span><span class="gr-new">{available}</span>{/if}</span>
        {#if srv.check_error}<small class="gr-bad" role="alert">{srv.check_error}</small>
        {:else}<small>{#if available}{t('st.upd.srv.newVersion')} · {/if}{t('st.upd.srv.checked')}: {fmtDateTime(srv.checked_at)} · {srv.source}</small>{/if}
      </span>
      <span class="grow"></span>
      {#if !available && !srv.check_error}<span class="badge b-ok">{t('st.upd.srv.current')}</span>{/if}
      {#if notes.length > 0}<button class="linkbtn" type="button" onclick={() => (notesOpen = true)}>{t('st.upd.srv.whatsNew')}</button>{/if}
      <button class="btn sm" type="button" disabled={busy || checking} onclick={oncheck}>{checking ? t('st.upd.srv.checking') : t('st.upd.srv.check')}</button>
      {#if canUpdate}<button class="btn sm primary" type="button" disabled={busy} title={t('st.upd.srv.update', { version: available ?? '' })} onclick={() => (confirmOpen = true)}>{t('st.upd.srv.updateShort')}</button>{/if}
    </div>
    {#if noUpdater}<div class="gr-more"><p class="dim">{t('st.upd.srv.noUpdater')}</p></div>{/if}
    <div class="kvg">
    <div>
      <small>{t('st.upd.srv.channel')}</small>
      <span class="seg" role="radiogroup" aria-label={t('st.upd.srv.channelAria')}>
        {#each channels as c (c.v)}<button type="button" role="radio" aria-checked={info.channel === c.v} class:on={info.channel === c.v} disabled={busy || channelBusy} onclick={() => info.channel !== c.v && onchannel(c.v as 'stable' | 'beta')}>{c.t}</button>{/each}
      </span>
    </div>
    <div>
      <small>{t('st.upd.srv.migrationsTitle')}</small>
      <span><span class="badge {srv.db_migrations.pending > 0 ? 'b-warn' : 'b-ok'}"><Icon name={srv.db_migrations.pending > 0 ? 'clock' : 'check'} size={12} />{srv.db_migrations.pending > 0 ? t('st.upd.srv.migrationsPending') : t('st.upd.srv.migrationsOk')}</span></span>
    </div>
    <div>
      <small>{t('st.upd.srv.backup')}</small>
      <b>{t('st.upd.srv.backupNext')}</b>
    </div>
    </div>
    <div class="pfr gr"><ol class="stps" aria-label={t('st.upd.srv.progressAria')}>{#each SERVER_STEPS as id, i (id)}<li><i>{i + 1}</i>{t(`st.upd.srvstep.${id}`)}</li>{/each}</ol></div>
  </div>
</section>

{#if statusOpen}
  <Modal title={t('st.upd.status.title')} onclose={closeStatus}>
    <div class="mdl-stack" aria-label={t('st.upd.srv.progressAria')}>
      {#if waiting}
        <p class="dim" role="status">{t('st.upd.restarting')} {t('st.upd.restart.elapsed', { n: waitedSec })}</p>
        <p class="dim">{t('st.upd.restart.note')}</p>
      {:else if restarting}<p class="dim">{t('st.upd.restarting')}</p>{/if}
      <ol class="ustep">
        {#each SERVER_STEPS as id (id)}
          {@const st = shownState(id)}
          {@const dur = took(id)}
          <li class="s-{st}">
            <span class="ico" aria-hidden="true">{#if st === 'done'}<Icon name="check" size={12} />{:else if st === 'running'}<span class="spin"><i></i><i></i></span>{:else if st === 'unknown'}<Icon name="ellipsis" size={12} />{:else if st === 'failed'}<Icon name="x" size={12} />{:else}<Icon name="minus" size={12} />{/if}</span>
            <span>{t(`st.upd.srvstep.${id}`)}</span>
            {#if dur}<span class="dim mono">{dur}</span>{/if}
          </li>
        {/each}
      </ol>
      {#if finished && run.state === 'done'}<p class="okt">{t('st.upd.run.done', { version: run.to })}</p>
      {:else if finished && run.state === 'failed'}<div class="err">{t('st.upd.run.failed', { error: run.error ?? '' })}</div>
      {:else if finished && run.state === 'rolled_back'}<div class="err">{t('st.upd.run.rolledBack', { error: run.error ?? '' })}</div>{/if}
    </div>
    {#snippet foot()}<span class="spacer"></span><button class="btn primary" type="button" disabled={working} onclick={closeStatus}>{t('st.upd.status.ok')}</button>{/snippet}
  </Modal>
{/if}

{#if notesOpen}
  <Modal title={t('st.upd.notes.title', { version: notesVersion })} onclose={() => (notesOpen = false)}>
    {#if notes.length > 0}<ul class="upd-notes">{#each notes as note, i (i)}<li>{note}</li>{/each}</ul>{:else}<p class="dim">{t('st.upd.notes.empty')}</p>{/if}
    {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (notesOpen = false)}>{t('st.upd.notes.close')}</button>{/snippet}
  </Modal>
{/if}

{#if confirmOpen && available}
  <Modal title={t('st.upd.confirm.title', { version: available })} onclose={() => (confirmOpen = false)}>
    <p>{t('st.upd.confirm.text1')}</p>
    <p>{t('st.upd.confirm.text2')}</p>
    <p>{t('st.upd.confirm.text3')}</p>
    {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (confirmOpen = false)}>{t('st.upd.cancel')}</button><button class="btn primary" type="button" onclick={confirmUpdate}>{t('st.upd.confirm.ok')}</button>{/snippet}
  </Modal>
{/if}

<script lang="ts">
  import type { UpdatesInfo } from '../api';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import { showToast } from '../toast';
  import UpdRunLine from './UpdRunLine.svelte';
  import { fmtDateTime } from './upd-format';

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

  // The progress of an update is a line inside the block (no dialog, no steps): a bar and the time. It is there while the update runs
  // and while the server is away (the restart); the end is told in the block itself and by a toast.
  const going = $derived(busy || restarting);
  /** The run that was the latest before the update was confirmed: its state is not the one of the new update. */
  let staleRun = $state('');
  const freshRun = $derived(run.run_id !== staleRun);
  const finished = $derived(freshRun && (run.state === 'done' || run.state === 'failed' || run.state === 'rolled_back'));
  /** An update was started here or seen going on: its end is told. */
  let watching = $state(false);
  let since = $state(0);
  let result = $state<'' | 'done' | 'failed' | 'rolled_back'>('');
  let resultAt = $state(0);

  $effect(() => {
    if (going) {
      watching = true;
      result = '';
      if (!since) since = Date.now();
    } else since = 0;
  });
  $effect(() => {
    if (!watching || going || !finished) return;
    watching = false;
    result = run.state === 'done' ? 'done' : run.state === 'rolled_back' ? 'rolled_back' : 'failed';
    resultAt = Math.floor(Date.now() / 1000);
    if (result === 'done') showToast(t('st.upd.run.done', { version: run.to }));
  });

  const bad = $derived(result === 'failed' || result === 'rolled_back');
  const notes = $derived(srv.notes ?? []);
  const notesVersion = $derived(srv.notes_version ?? available ?? srv.current);
  // the same names as in the settings of the application ("Стабильный", "Бета"), not the raw values
  const channels = $derived([{ v: 'stable', t: t('set.upd.ch.stable') }, { v: 'beta', t: t('set.upd.ch.beta') }]);

  function check(): void {
    result = '';
    oncheck();
  }
  function confirmUpdate(): void {
    confirmOpen = false;
    if (!available) return;
    staleRun = run.run_id;
    result = '';
    watching = true;
    onupdate(available);
  }
</script>

<section>
  <h4 class="gr-t">{t('st.upd.srv.title')}</h4>
  <div class="pf-list">
    <div class="pfr gr srv-head">
      <span class="gr-l">
        <span class="mono gr-ver">{srv.current}{#if available}<span class="dim gr-arr">→</span><span class="gr-new">{available}</span>{/if}</span>
        {#if going}<small>{restarting ? t('st.upd.srv.restartingSub') : t('st.upd.srv.runningSub')}</small>
        {:else if result === 'done'}<small class="okline"><Icon name="circle-check" size={14} />{t('st.upd.srv.doneSub', { time: fmtDateTime(resultAt) })}</small>
        {:else if bad}<small class="gr-bad" role="alert">{result === 'rolled_back' ? t('st.upd.srv.rolledSub') : t('st.upd.srv.failSub')}</small>
        {:else if srv.check_error}<small class="gr-bad" role="alert">{srv.check_error}</small>
        {:else}<small class="srv-facts">{#if available}<span>{t('st.upd.srv.newVersion')}</span>{/if}<span>{t('st.upd.srv.checked')}: {fmtDateTime(srv.checked_at)}</span><span class="mono">{srv.source}</span></small>{/if}
      </span>
      <span class="srv-act">
        {#if going}
          <button class="btn flat sm" type="button" disabled>{t('st.upd.srv.check')}</button>
          <button class="btn sm primary" type="button" disabled><span class="spin"><i></i><i></i></span>{restarting ? t('st.upd.srv.restartingBtn') : t('st.upd.srv.updating')}</button>
        {:else}
          {#if !available && !srv.check_error}<span class="badge b-ok">{t('st.upd.srv.current')}</span>{/if}
          {#if notes.length > 0}<button class="linkbtn" type="button" onclick={() => (notesOpen = true)}>{t('st.upd.srv.whatsNew')}</button>{/if}
          <button class="btn flat sm" type="button" disabled={checking} onclick={check}>{checking ? t('st.upd.srv.checking') : t('st.upd.srv.check')}</button>
          {#if canUpdate}<button class="btn sm primary" type="button" title={t('st.upd.srv.update', { version: available ?? '' })} onclick={() => (confirmOpen = true)}>{bad ? t('st.upd.srv.retry') : t('st.upd.srv.updateShort')}</button>{/if}
        {/if}
      </span>
    </div>
    {#if going}<UpdRunLine label={restarting ? t('st.upd.line.waiting') : t('st.upd.line.updating')} warn={restarting} {since} />{/if}
    {#if bad}<div class="err" role="alert">{run.state === 'rolled_back' ? t('st.upd.run.rolledBack', { error: run.error ?? '' }) : t('st.upd.run.failed', { error: run.error ?? '' })}</div>{/if}
    {#if noUpdater}<div class="gr-more"><p class="dim">{t('st.upd.srv.noUpdater')}</p></div>{/if}
    <div class="kvg" class:lock={going}>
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
  </div>
</section>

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

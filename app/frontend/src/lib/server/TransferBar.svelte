<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from '../Icon.svelte';
  import Modal from '../Modal.svelte';
  import { t } from '../i18n.svelte';
  import { answerJob, cancelJob, isFinal, watchXfer, xfer } from '../files-xfer.svelte';
  import { fmtBytes } from '../status';
  import { jobsFor } from '../files-xfer-view';

  /** The machine of the window and its Linager server. */
  let { id, server }: { id: string; server: string } = $props();
  const since = Math.floor(Date.now() / 1000);
  const jobs = $derived(jobsFor(xfer.jobs, { id, server }, since));

  // The transfers of the file manager: a line for every job with its progress and a button to stop it (or to remove it when it is over),
  // and the question of a job that has met a name that is already at the destination.
  onMount(() => watchXfer());

  let all = $state(false); // "for all the rest"
  const waiting = $derived(jobs.find((j) => j.state === 'waiting' && j.conflict));
  const fmtDate = (s: number): string => (s ? new Date(s * 1000).toLocaleString(undefined, { day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' }) : '—');
  const pct = (done: number, total: number): number => (total > 0 ? Math.min(100, Math.round((done / total) * 100)) : 0);
  const stateText = (j: (typeof xfer.jobs)[number]): string =>
    j.state === 'done' ? (j.skipped > 0 ? t('files.xfer.doneSkipped', { n: j.skipped }) : t('files.xfer.done')) : j.state === 'failed' ? (j.error ?? t('files.xfer.failed')) : t(`files.xfer.${j.state}`);
  function answer(action: 'replace' | 'skip' | 'both'): void {
    if (!waiting) return;
    void answerJob(waiting.id, action, all);
    all = false;
  }
</script>

{#if jobs.length > 0}
  <div class="xf-bar" role="status">
    {#each jobs.slice(0, 4) as j (j.id)}
      <div class="xf-row" class:bad={j.state === 'failed'}>
        <span class="xf-t" title={j.title}><Icon name={j.state === 'done' ? 'check' : j.state === 'failed' || j.state === 'cancelled' ? 'x' : 'arrow-left-right'} size={13} />{j.title}</span>
        {#if !isFinal(j)}
          <span class="bar"><i style="width:{pct(j.done, j.total)}%"></i></span>
          <span class="xf-s dim">{fmtBytes(j.done)} / {fmtBytes(j.total)}{#if j.current} · {j.current}{/if}</span>
        {:else}
          <span class="xf-s dim">{stateText(j)}</span>
        {/if}
        <button class="btn xs icon" type="button" title={isFinal(j) ? t('files.xfer.remove') : t('files.xfer.cancel')} aria-label={isFinal(j) ? t('files.xfer.remove') : t('files.xfer.cancel')} onclick={() => void cancelJob(j.id)}><Icon name="x" size={13} /></button>
      </div>
    {/each}
  </div>
{/if}

{#if waiting && waiting.conflict}
  {@const c = waiting.conflict}
  <Modal title={t('files.conflict.title')} onclose={() => void cancelJob(waiting.id)}>
    <p>{t('files.xfer.conflict', { name: c.name })}</p>
    <div class="xf-cmp">
      <div><b>{t('files.xfer.new')}</b><span>{fmtBytes(c.src.size)}</span><span class="dim">{fmtDate(c.src.mtime)}</span></div>
      <div><b>{t('files.xfer.old')}</b><span>{fmtBytes(c.dst.size)}</span><span class="dim">{fmtDate(c.dst.mtime)}</span></div>
    </div>
    <label class="ck"><input type="checkbox" bind:checked={all} /><span>{t('files.xfer.all')}</span></label>
    {#snippet foot()}
      <button class="btn" type="button" onclick={() => answer('skip')}>{t('files.xfer.skip')}</button>
      <button class="btn" type="button" onclick={() => answer('both')}>{t('files.conflict.keep')}</button>
      <span class="spacer"></span>
      <button class="btn danger" type="button" onclick={() => answer('replace')}>{t('files.conflict.overwrite')}</button>
    {/snippet}
  </Modal>
{/if}

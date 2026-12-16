<script lang="ts">
  import { api, forServer } from '../api';
  import { errorText } from '../errors';
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import Modal from '../Modal.svelte';
  import OsIcon from '../OsIcon.svelte';
  import { servers } from '../servers.svelte';
  import { cancelable, cancelMove, loadMoves, moves, retryMove, type Move } from './moves.svelte';
  import { moveCounts, moveLabel, moveTone } from './progress';

  // How the moves go. Closing it changes nothing: the jobs are kept by the servers the devices leave.
  let { onclose }: { onclose: () => void } = $props();

  const counts = $derived(moveCounts(moves.list));
  const targets = $derived([...new Set(moves.list.map((m) => m.target))]);
  const title = $derived(targets.length === 1 && targets[0] ? t('mig.progressTo', { name: targets[0] }) : t('mig.name'));
  let error = $state('');

  async function run(f: () => Promise<unknown>): Promise<void> {
    error = '';
    try {
      await f();
    } catch (e) {
      error = errorText(e);
    }
    await loadMoves();
  }
  const cancelAll = (): Promise<void> => run(async () => {
    for (const m of moves.list.filter(cancelable)) await cancelMove(m);
  });
  /** The finished moves leave the list when the window is closed; the failed ones stay until they are dealt with. */
  async function done(): Promise<void> {
    if (counts.active === 0 && counts.failed === 0) {
      await run(async () => {
        for (const sid of new Set(moves.list.map((m) => m.sid))) await forServer(sid, api).migrationsForget();
      });
    }
    onclose();
  }
  const serverName = (m: Move): string => servers.list.find((s) => s.id === m.sid)?.title ?? '';
</script>

<Modal {title} {onclose} cls="mig-dlg narrow">
  <div>{t('mig.done', { done: counts.done, total: counts.total })}</div>
  <div class="mig-prog"><i style="width:{counts.total ? (100 * counts.done) / counts.total : 0}%"></i></div>
  <div class="mig-list tall">
    {#each moves.list as m (m.card)}
      <div class="mig-row">
        <OsIcon os={m.os} /><b>{m.name}</b>{#if targets.length > 1}<small>{serverName(m)} → {m.target}</small>{/if}
        <span class="mig-st {moveTone(m)}">
          <Icon name={m.state === 'done' ? 'circle-check' : m.state === 'failed' ? 'circle-x' : m.state === 'canceled' ? 'x' : !m.online && m.state === 'waiting' ? 'wifi-off' : 'refresh-cw'} size={14} />
          <span>{moveLabel(m, t)}</span>
          {#if m.state === 'failed' || m.state === 'canceled'}<button class="btn flat sm icon" type="button" title={t('mig.retry')} aria-label={t('mig.retry')} onclick={() => void run(() => retryMove(m))}><Icon name="rotate-ccw" size={14} /></button>{/if}
          {#if cancelable(m)}<button class="btn flat sm icon dng" type="button" title={t('mig.cancel')} aria-label={t('mig.cancel')} onclick={() => void run(() => cancelMove(m))}><Icon name="x" size={14} /></button>
          {:else if m.state === 'failed' || m.state === 'canceled'}<button class="btn flat sm icon" type="button" title={t('mig.forget')} aria-label={t('mig.forget')} onclick={() => void run(() => cancelMove(m))}><Icon name="x" size={14} /></button>{/if}
        </span>
      </div>
    {/each}
  </div>
  <p class="mig-note">{t(counts.active > 0 ? 'mig.keepSource' : counts.failed > 0 ? 'mig.someFailed' : 'mig.allDone')}</p>
  {#if error}<div class="err" role="alert">{error}</div>{/if}
  {#snippet foot()}
    {#if moves.list.some(cancelable)}<button class="btn danger" type="button" onclick={() => void cancelAll()}>{t('mig.cancelRest')}</button>{/if}
    <span class="spacer"></span>
    {#if counts.active === 0}
      <button class="btn primary done-btn" type="button" title={t('common.done')} aria-label={t('common.done')} onclick={() => void done()}><Icon name="check" size={16} /></button>
    {:else}
      <button class="btn" type="button" onclick={() => void done()}>{t('mig.hide')}</button>
    {/if}
  {/snippet}
</Modal>

<script lang="ts">
  import { onDestroy } from 'svelte';
  import { ApiError, assistantApi } from '../api';
  import { callAt } from '../fleet';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { fmtBytes } from '../status';
  import { readDrop } from '../server/upload-tree';
  import { DROP_FOLDERS, dropErrorKey, dropFraction, dropSteps, newBatch, summarize, type DropDirs, type DropFolderId, type DropSummary } from './drop';

  // A file dropped on the picture: while it is carried over the window, this small window shows whose folders it can go into (the
  // person signed in at the computer) and three folders; a drop on one of them sends it there. The computer finds the paths and
  // writes as that person; nothing there is replaced.
  let { serverId, session, host, label, user }: {
    serverId: string;
    session: string;
    /** The element of the picture: a file carried over it is what this window answers to. */
    host: HTMLElement | null;
    /** "console" or "session 3", shown under the name. */
    label: string;
    /** The user of the session as the computer said it in its first message. */
    user: string;
  } = $props();

  type Phase = 'idle' | 'ready' | 'send' | 'done' | 'error';
  let phase = $state<Phase>('idle');
  let dirs = $state<DropDirs | null>(null);
  /** The old agent or a computer without Files: said once, while a file is over the window. */
  let unavailable = $state(false);
  let count = $state(0);
  let hot = $state<DropFolderId | null>(null);
  let folder = $state<DropFolderId>('docs');
  let progress = $state(0);
  let total = $state(0);
  let current = $state('');
  let summary = $state<DropSummary | null>(null);
  let errorKey = $state('');
  let sentSome = $state(false);

  let depth = 0;
  let loadedAt = 0;
  let loading = false;
  let abort: AbortController | null = null;
  let closer: ReturnType<typeof setTimeout> | undefined;

  const NAMES: Record<DropFolderId, string> = { desk: 'assist.drop.desk', docs: 'assist.drop.docs', down: 'assist.drop.down' };
  const ICONS: Record<DropFolderId, string> = { desk: 'monitor', docs: 'file-text', down: 'download' };
  const nobody = $derived(dirs?.ok === false);
  const who = $derived(nobody ? t('assist.drop.nobody') : dirs?.user || user);
  const pathOf = (id: DropFolderId): string => dirs?.dirs?.find((d) => d.id === id)?.path ?? '';
  const folderName = $derived(t(NAMES[folder]));

  const hasFiles = (e: DragEvent): boolean => !!e.dataTransfer && [...e.dataTransfer.types].includes('Files');

  async function load(): Promise<void> {
    if (loading) return;
    loading = true;
    try {
      dirs = await callAt(serverId, (dev) => assistantApi.dropDirs(dev, session));
      unavailable = false;
      loadedAt = Date.now();
    } catch (e) {
      dirs = null;
      // no right, or a computer of Quick Support: the window does not come up at all; anything else is said
      unavailable = !(e instanceof ApiError && (e.status === 403 || e.status === 404));
    } finally {
      loading = false;
    }
    if (depth > 0 && phase === 'idle') phase = dirs || unavailable ? 'ready' : 'idle';
  }

  function enter(e: DragEvent): void {
    if (!hasFiles(e) || phase === 'send') return;
    e.preventDefault();
    if (depth++ > 0) return;
    count = e.dataTransfer?.items?.length ?? 0;
    clearTimeout(closer);
    if (phase === 'done' || phase === 'error') phase = 'idle';
    // the folders are asked again when the last answer is old: somebody may have signed out or in since
    if (!dirs || Date.now() - loadedAt > 15000) void load();
    else phase = 'ready';
  }

  function over(e: DragEvent): void {
    if (!hasFiles(e)) return;
    e.preventDefault(); // without it the web view opens the file itself
    hot = phase === 'ready' ? zoneOf(e) : null;
    if (e.dataTransfer) e.dataTransfer.dropEffect = hot ? 'copy' : 'none';
  }

  function leave(e: DragEvent): void {
    if (!hasFiles(e) || phase === 'send') return;
    depth = Math.max(0, depth - 1);
    if (depth === 0) close();
  }

  const zoneOf = (e: Event): DropFolderId | null => {
    const el = (e.target as HTMLElement | null)?.closest?.('[data-zone]') as HTMLElement | null;
    if (!el || el.hasAttribute('disabled')) return null;
    return el.dataset.zone as DropFolderId;
  };

  function drop(e: DragEvent): void {
    if (!hasFiles(e)) return;
    e.preventDefault();
    depth = 0;
    const zone = zoneOf(e);
    if (phase === 'send' || !zone || !e.dataTransfer) {
      if (phase !== 'send') close();
      return;
    }
    folder = zone;
    hot = null;
    // the items of a drop stop being valid when this handler returns: readDrop takes them at once
    void send(readDrop(e.dataTransfer));
  }

  async function send(pending: ReturnType<typeof readDrop>): Promise<void> {
    phase = 'send';
    progress = 0;
    current = '';
    sentSome = false;
    abort = new AbortController();
    const signal = abort.signal;
    try {
      const steps = dropSteps(await pending);
      if (steps.length === 0) {
        close();
        return;
      }
      total = steps.reduce((n, s) => n + s.size, 0);
      const batch = newBatch();
      const answers: { a: Awaited<ReturnType<typeof assistantApi.dropSend>> }[] = [];
      for (let i = 0; i < steps.length; i++) {
        const s = steps[i];
        current = s.path.split('/').pop() ?? s.path;
        progress = dropFraction(steps, i, 0);
        const a = await callAt(serverId, (dev) =>
          assistantApi.dropSend(dev, session, folder, batch, s.path, s.file ?? null, (f) => (progress = dropFraction(steps, i, f)), signal),
        );
        sentSome = true;
        answers.push({ a });
      }
      progress = 1;
      summary = summarize(answers);
      phase = 'done';
      // the window stays for a second and goes; with a renamed file it stays long enough to read the warning
      closer = setTimeout(close, summary.renamed ? 4000 : 1000);
    } catch (e) {
      errorKey = e instanceof ApiError ? dropErrorKey(e.status, e.code) : e instanceof Error && e.message === 'too many' ? 'assist.drop.err.tooMany' : 'assist.drop.err.failed';
      phase = 'error';
    } finally {
      abort = null;
    }
  }

  function close(): void {
    clearTimeout(closer);
    depth = 0;
    hot = null;
    if (phase !== 'send') phase = 'idle';
  }

  function cancel(): void {
    abort?.abort();
  }

  $effect(() => {
    const el = host;
    if (!el) return;
    el.addEventListener('dragenter', enter);
    el.addEventListener('dragover', over);
    el.addEventListener('dragleave', leave);
    el.addEventListener('drop', drop);
    return () => {
      el.removeEventListener('dragenter', enter);
      el.removeEventListener('dragover', over);
      el.removeEventListener('dragleave', leave);
      el.removeEventListener('drop', drop);
    };
  });
  onDestroy(() => {
    clearTimeout(closer);
    abort?.abort();
  });
</script>

{#if phase !== 'idle'}
  <div class="adrop-dim" class:busy={phase === 'send'} aria-hidden="true"></div>
  <div class="adrop" role="dialog" aria-label={t('assist.drop.title')}>
    {#if phase === 'ready' && unavailable && !dirs}
      <div class="adrop-who"><Icon name="triangle-alert" size={24} /><span class="grow"><b>{t('assist.drop.unavailable')}</b><small>{t('assist.drop.unavailableText')}</small></span></div>
    {:else if phase === 'ready'}
      <div class="adrop-who">
        <Icon name={nobody ? 'lock' : 'circle-user-round'} size={24} />
        <span class="grow"><b>{who}</b><small>{nobody ? t('assist.drop.signin') : label}</small></span>
      </div>
      {#if count > 0}<div class="adrop-file"><Icon name="upload" size={15} /><span>{t('assist.drop.count', { n: count })}</span></div>{/if}
      <div class="adrop-zones">
        {#each DROP_FOLDERS as id (id)}
          <button type="button" class="adrop-zone" class:hot={hot === id} data-zone={id} disabled={nobody || !pathOf(id)} tabindex="-1">
            <span class="ico"><Icon name={ICONS[id]} size={18} /></span>
            <span class="grow"><b>{t(NAMES[id])}</b><small>{nobody ? '—' : pathOf(id)}</small></span>
          </button>
        {/each}
      </div>
      <div class="adrop-hint">{nobody ? t('assist.drop.nobodyHint') : t('assist.drop.hint')}</div>
    {:else if phase === 'send'}
      <div class="adrop-who"><Icon name={nobody ? 'lock' : 'circle-user-round'} size={24} /><span class="grow"><b>{who}</b><small>{label}</small></span></div>
      <div class="adrop-row"><Icon name="upload" size={15} /><span>{t('assist.drop.sending', { folder: folderName })}</span><em>{Math.round(progress * 100)}%</em></div>
      <div class="adrop-bar"><i style:width="{Math.round(progress * 100)}%"></i></div>
      <div class="adrop-hint">{current}{total > 0 ? ` · ${fmtBytes(total)}` : ''}</div>
      <div class="adrop-btns"><button class="btn sm" type="button" onclick={cancel}>{t('common.cancel')}</button></div>
    {:else if phase === 'done' && summary}
      <div class="adrop-done"><Icon name="circle-check" size={26} /><span class="grow"><b>{t('assist.drop.done', { folder: folderName })}</b><small>{summary.user || who}, {label}</small></span></div>
      <div class="adrop-path">{summary.path || summary.names.join(', ')}</div>
      {#if summary.renamed}<div class="adrop-hint warn">{t('assist.drop.renamed')}</div>{/if}
    {:else if phase === 'error'}
      <div class="adrop-done err"><Icon name="triangle-alert" size={26} /><span class="grow"><b>{t('assist.drop.failed')}</b><small>{t(errorKey)}</small></span></div>
      {#if sentSome}<div class="adrop-hint">{t('assist.drop.partial')}</div>{/if}
      <div class="adrop-btns"><button class="btn sm" type="button" onclick={close}>{t('common.close')}</button></div>
    {/if}
  </div>
{/if}

<style>
  .adrop-dim { position: absolute; inset: 0; z-index: 5; background: rgba(10, 14, 22, 0.5); pointer-events: none; }
  .adrop-dim::before { content: ''; position: absolute; inset: 10px; border: 2px dashed var(--accent); border-radius: 12px; opacity: 0.75; }
  .adrop-dim.busy::before { display: none; }
  .adrop {
    position: absolute; z-index: 6; left: 50%; top: 50%; transform: translate(-50%, -50%);
    width: min(312px, calc(100% - 24px)); display: grid; gap: 10px; padding: 12px;
    background: var(--pop-bg); border: 1px solid var(--border-h); border-radius: 14px; box-shadow: var(--shadow-pop);
  }
  .grow { flex: 1; min-width: 0; display: grid; line-height: 1.25; }
  .adrop-who, .adrop-done { display: flex; align-items: center; gap: 10px; padding: 2px 4px; }
  .adrop-who :global(.ic) { color: var(--text2); flex: none; }
  .adrop-done :global(.ic) { color: var(--ok-t); flex: none; }
  .adrop-done.err :global(.ic) { color: var(--warn-t); }
  .adrop-who b, .adrop-done b { font-size: 14px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .adrop small { font-size: 11.5px; color: var(--text3); }
  .adrop-file { display: flex; align-items: center; gap: 8px; background: var(--hover); border-radius: var(--radius-sm); padding: 7px 10px; font-size: 12.5px; }
  .adrop-file :global(.ic) { color: var(--text2); flex: none; }
  .adrop-zones { display: grid; gap: 6px; }
  .adrop-zone {
    display: flex; align-items: center; gap: 12px; width: 100%; min-height: 54px; text-align: left; padding: 8px 10px;
    border: 1.5px dashed var(--border-hh); background: none; border-radius: 10px; color: var(--text); line-height: 1.25;
  }
  .adrop-zone .ico { width: 34px; height: 34px; border-radius: 9px; background: var(--hover); display: flex; align-items: center; justify-content: center; color: var(--text2); flex: none; }
  .adrop-zone b { font-size: 14px; font-weight: 550; }
  .adrop-zone small { font: 11px var(--mono); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .adrop-zone.hot:not(:disabled) { border-style: solid; border-color: var(--accent); background: var(--accent-soft); }
  .adrop-zone.hot:not(:disabled) .ico { background: var(--accent); color: var(--accent-fg); }
  .adrop-zone:disabled { opacity: 0.45; }
  .adrop-hint { font-size: 11.5px; color: var(--text3); padding: 0 4px; line-height: 1.35; overflow-wrap: anywhere; }
  .adrop-hint.warn { color: var(--warn-t); }
  .adrop-row { display: flex; align-items: center; gap: 8px; font-size: 12.5px; }
  .adrop-row em { margin-left: auto; font: 11.5px var(--mono); font-style: normal; color: var(--text3); }
  .adrop-bar { height: 6px; border-radius: 99px; background: var(--track); overflow: hidden; }
  .adrop-bar i { display: block; height: 100%; background: var(--accent); border-radius: 99px; transition: width 0.1s linear; }
  .adrop-path { font: 11px var(--mono); color: var(--text2); overflow-wrap: anywhere; padding: 0 4px; }
  .adrop-btns { display: flex; justify-content: flex-end; gap: 8px; }
</style>

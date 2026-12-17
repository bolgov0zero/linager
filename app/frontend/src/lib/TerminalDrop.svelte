<script lang="ts">
  import { onDestroy } from 'svelte';
  import { ApiError, terminalApi, type TermDropDir } from './api';
  import { callAt } from './fleet';
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';
  import { fmtBytes } from './status';
  import { readDrop } from './server/upload-tree';
  import { dropFraction, dropSteps, newBatch, summarize, termDropErrorKey, type DropSummary } from './assistant/drop';

  // A file dropped on a terminal: while it is carried over the window, a small window says which folder it would go into (the one the
  // shell is in now); dropped anywhere on the terminal, it is sent there. The computer finds the folder and writes as the one the shell
  // runs as; nothing there is replaced.
  let { serverId, tid, host }: {
    serverId: string;
    /** The mark the terminal was opened with. */
    tid: string;
    /** The element of the terminal: a file carried over it is what this window answers to. */
    host: HTMLElement | null;
  } = $props();

  type Phase = 'idle' | 'ready' | 'send' | 'done' | 'error';
  let phase = $state<Phase>('idle');
  let dir = $state<TermDropDir | null>(null);
  /** The old agent or a computer without Files: said while a file is over the window. */
  let unavailable = $state(false);
  let count = $state(0);
  let progress = $state(0);
  let total = $state(0);
  let current = $state('');
  let summary = $state<DropSummary | null>(null);
  let errorKey = $state('');
  let sentSome = $state(false);
  let target = $state('');

  let depth = 0;
  let loading = false;
  let abort: AbortController | null = null;
  let closer: ReturnType<typeof setTimeout> | undefined;

  const hasFiles = (e: DragEvent): boolean => !!e.dataTransfer && [...e.dataTransfer.types].includes('Files');
  const usable = $derived(!!dir?.ok && !!dir.path);

  async function load(): Promise<void> {
    if (loading) return;
    loading = true;
    dir = null;
    try {
      dir = await callAt(serverId, (dev) => terminalApi.dropDir(dev, tid));
      unavailable = false;
    } catch (e) {
      dir = null;
      // no right: the window does not come up at all; anything else is said
      unavailable = !(e instanceof ApiError && e.status === 403);
      errorKey = e instanceof ApiError && e.status === 404 ? 'term.drop.err.closed' : 'term.drop.unavailableText';
    } finally {
      loading = false;
    }
    if (depth > 0 && phase === 'idle') phase = dir || unavailable ? 'ready' : 'idle';
  }

  function enter(e: DragEvent): void {
    if (!hasFiles(e) || phase === 'send') return;
    e.preventDefault();
    if (depth++ > 0) return;
    count = e.dataTransfer?.items?.length ?? 0;
    clearTimeout(closer);
    if (phase === 'done' || phase === 'error') phase = 'idle';
    // the folder is asked for every time: the shell is somewhere else after every "cd"
    void load();
  }

  function over(e: DragEvent): void {
    if (!hasFiles(e)) return;
    e.preventDefault(); // without it the web view opens the file itself
    if (e.dataTransfer) e.dataTransfer.dropEffect = usable ? 'copy' : 'none';
  }

  function leave(e: DragEvent): void {
    if (!hasFiles(e) || phase === 'send') return;
    depth = Math.max(0, depth - 1);
    if (depth === 0) close();
  }

  function drop(e: DragEvent): void {
    if (!hasFiles(e)) return;
    e.preventDefault();
    depth = 0;
    if (phase === 'send' || !usable || !e.dataTransfer) {
      if (phase !== 'send') close();
      return;
    }
    target = dir?.path ?? '';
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
      const answers: { a: Awaited<ReturnType<typeof terminalApi.dropSend>> }[] = [];
      for (let i = 0; i < steps.length; i++) {
        const s = steps[i];
        current = s.path.split('/').pop() ?? s.path;
        progress = dropFraction(steps, i, 0);
        const a = await callAt(serverId, (dev) => terminalApi.dropSend(dev, tid, batch, s.path, s.file ?? null, (f) => (progress = dropFraction(steps, i, f)), signal));
        sentSome = true;
        answers.push({ a });
      }
      progress = 1;
      summary = summarize(answers);
      phase = 'done';
      // the window stays for a second and goes; with a renamed file it stays long enough to read the warning
      closer = setTimeout(close, summary.renamed ? 4000 : 1000);
    } catch (e) {
      errorKey = e instanceof ApiError ? termDropErrorKey(e.status, e.code) : e instanceof Error && e.message === 'too many' ? 'assist.drop.err.tooMany' : 'term.drop.err.failed';
      phase = 'error';
    } finally {
      abort = null;
    }
  }

  function close(): void {
    clearTimeout(closer);
    depth = 0;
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
  <div class="tdrop-dim" class:busy={phase === 'send'} aria-hidden="true"></div>
  <div class="tdrop" role="dialog" aria-label={t('term.drop.title')}>
    {#if phase === 'ready' && !usable}
      <div class="tdrop-head"><Icon name="triangle-alert" size={24} /><span class="grow"><b>{t('term.drop.unavailable')}</b><small>{dir && !dir.ok ? t(dir.reason === 'closed' ? 'term.drop.err.closed' : 'term.drop.err.nofolder') : t(errorKey || 'term.drop.unavailableText')}</small></span></div>
    {:else if phase === 'ready'}
      <div class="tdrop-head"><Icon name="folder-input" size={24} /><span class="grow"><b>{t('term.drop.title')}</b><small>{dir?.user}</small></span></div>
      <div class="tdrop-path">{dir?.path}</div>
      {#if count > 0}<div class="tdrop-file"><Icon name="upload" size={15} /><span>{t('assist.drop.count', { n: count })}</span></div>{/if}
      <div class="tdrop-hint">{t('term.drop.hint')}</div>
    {:else if phase === 'send'}
      <div class="tdrop-head"><Icon name="folder-input" size={24} /><span class="grow"><b>{t('term.drop.sending')}</b><small>{target}</small></span><em>{Math.round(progress * 100)}%</em></div>
      <div class="tdrop-bar"><i style:width="{Math.round(progress * 100)}%"></i></div>
      <div class="tdrop-hint">{current}{total > 0 ? ` · ${fmtBytes(total)}` : ''}</div>
      <div class="tdrop-btns"><button class="btn sm" type="button" onclick={cancel}>{t('common.cancel')}</button></div>
    {:else if phase === 'done' && summary}
      <div class="tdrop-head ok"><Icon name="circle-check" size={26} /><span class="grow"><b>{t('term.drop.done')}</b><small>{target}</small></span></div>
      <div class="tdrop-path">{summary.path || summary.names.join(', ')}</div>
      {#if summary.renamed}<div class="tdrop-hint warn">{t('assist.drop.renamed')}</div>{/if}
    {:else if phase === 'error'}
      <div class="tdrop-head err"><Icon name="triangle-alert" size={26} /><span class="grow"><b>{t('assist.drop.failed')}</b><small>{t(errorKey)}</small></span></div>
      {#if sentSome}<div class="tdrop-hint">{t('term.drop.partial')}</div>{/if}
      <div class="tdrop-btns"><button class="btn sm" type="button" onclick={close}>{t('common.close')}</button></div>
    {/if}
  </div>
{/if}

<style>
  .tdrop-dim { position: absolute; inset: 0; z-index: 5; background: rgba(10, 14, 22, 0.5); pointer-events: none; }
  .tdrop-dim::before { content: ''; position: absolute; inset: 10px; border: 2px dashed var(--accent); border-radius: 12px; opacity: 0.75; }
  .tdrop-dim.busy::before { display: none; }
  .tdrop {
    position: absolute; z-index: 6; left: 50%; top: 50%; transform: translate(-50%, -50%);
    width: min(340px, calc(100% - 24px)); display: grid; gap: 10px; padding: 12px;
    background: var(--pop-bg); border: 1px solid var(--border-h); border-radius: 14px; box-shadow: var(--shadow-pop); color: var(--text);
  }
  .grow { flex: 1; min-width: 0; display: grid; line-height: 1.25; }
  .tdrop-head { display: flex; align-items: center; gap: 10px; padding: 2px 4px; }
  .tdrop-head :global(.ic) { color: var(--text2); flex: none; }
  .tdrop-head.ok :global(.ic) { color: var(--ok-t); }
  .tdrop-head.err :global(.ic) { color: var(--warn-t); }
  .tdrop-head b { font-size: 14px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .tdrop-head em { font: 11.5px var(--mono); font-style: normal; color: var(--text3); }
  .tdrop small { font-size: 11.5px; color: var(--text3); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .tdrop-path { font: 12px var(--mono); color: var(--text); background: var(--hover); border-radius: var(--radius-sm); padding: 8px 10px; overflow-wrap: anywhere; }
  .tdrop-file { display: flex; align-items: center; gap: 8px; font-size: 12.5px; padding: 0 4px; }
  .tdrop-file :global(.ic) { color: var(--text2); flex: none; }
  .tdrop-hint { font-size: 11.5px; color: var(--text3); padding: 0 4px; line-height: 1.35; overflow-wrap: anywhere; }
  .tdrop-hint.warn { color: var(--warn-t); }
  .tdrop-bar { height: 6px; border-radius: 99px; background: var(--track); overflow: hidden; }
  .tdrop-bar i { display: block; height: 100%; background: var(--accent); border-radius: 99px; transition: width 0.1s linear; }
  .tdrop-btns { display: flex; justify-content: flex-end; gap: 8px; }
</style>

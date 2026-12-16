<script lang="ts">
  import { getPref, setPref } from '../prefs';
  import { onMount } from 'svelte';
  import { serverApi2 } from '../api';
  import { t } from '../i18n.svelte';
  import CodeEditor from '../editor/CodeEditor.svelte';
  import Icon from '../Icon.svelte';
  import ModeBar from '../ModeBar.svelte';

  let { id, path }: { id: string; path: string } = $props();

  let text = $state('');
  let orig = '';
  let mtime = 0;
  let status = $state<'loading' | 'ready' | 'saved' | 'error' | 'conflict' | 'toobig'>('loading');
  let busy = $state(false);
  // long lines are wrapped or scrolled sideways; the choice is remembered for every file
  const WRAP = 'linager.editor.wrap';
  let wrap = $state(getPref(WRAP) === '1');
  function toggleWrap(): void {
    wrap = !wrap;
    setPref(WRAP, wrap ? '1' : '0');
  }

  const dirty = $derived(status !== 'loading' && text !== orig);
  const name = $derived(path.split('/').pop() ?? path);

  onMount(async () => {
    document.title = `${t('win.editor')} · ${name}`;
    try {
      const c = await serverApi2.fileContent(id, path);
      text = orig = c.content;
      mtime = c.mtime;
      status = 'ready';
    } catch {
      status = 'toobig';
    }
  });

  async function save(): Promise<void> {
    if (busy || !dirty) return;
    busy = true;
    try {
      const r = await serverApi2.fileSave(id, path, text, mtime);
      orig = text;
      mtime = r.mtime;
      status = 'saved';
    } catch (e) {
      status = (e as { status?: number }).status === 409 ? 'conflict' : 'error';
    } finally {
      busy = false;
    }
  }
</script>

<svelte:window onkeydown={(e) => (e.metaKey || e.ctrlKey) && e.key === 's' && (e.preventDefault(), void save())} />

{#snippet pathCtx()}<span class="mb-path" title={path}>{path}</span>{#if dirty}<span class="badge b-warn">{t('win.editor.changed')}</span>{/if}{/snippet}
{#snippet actions()}
  <button class="btn sm icon" type="button" aria-pressed={wrap} title={t('files.editor.wrap')} aria-label={t('files.editor.wrap')} onclick={toggleWrap}><Icon name="wrap-text" size={14} /></button>
  <button class="btn sm primary" type="button" title="{t('win.editor.save')} · Ctrl+S" disabled={!dirty || busy} onclick={save}>{t('win.editor.save')}</button>
{/snippet}

<div class="edw win-full">
  <ModeBar ctx={pathCtx} session={actions} />
  <div class="ed">
    {#if status !== 'loading' && status !== 'toobig'}
      <CodeEditor bind:value={text} {path} label={name} {wrap} />
    {/if}
  </div>
  <div class="ed-s mono">
    <span>UTF-8</span>
    <span class="grow"></span>
    <span class:err-t={status === 'error' || status === 'conflict' || status === 'toobig'}>{status === 'saved' ? t('win.editor.saved') : status === 'conflict' ? t('win.editor.conflict') : status === 'error' ? t('win.editor.error') : status === 'toobig' ? t('win.editor.toobig') : ''}</span>
    <span>{text.split('\n').length} {t('win.editor.lines')}</span>
  </div>
</div>

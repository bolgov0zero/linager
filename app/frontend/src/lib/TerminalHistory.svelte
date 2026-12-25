<script lang="ts">
  import { onMount, tick } from 'svelte';
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';
  import { native } from './native';
  import { showToast } from './toast';
  import { filterHistory, oneLine } from './terminal-history';

  // The history of commands over the terminal: a search and the list, the newest first. Enter or a click gives the command to the
  // terminal (which types it without running it), Escape closes.
  let { user, load, onpick, onclose }: {
    /** The account the terminal is opened as ('' is the one of the agent). */
    user: string;
    load: () => Promise<{ supported: boolean; account: string; commands: string[] }>;
    onpick: (command: string) => void;
    onclose: () => void;
  } = $props();

  let commands = $state<string[]>([]);
  // svelte-ignore state_referenced_locally
  let account = $state(user);
  let phase = $state<'loading' | 'ok' | 'none' | 'failed'>('loading');
  let query = $state('');
  let hi = $state(0);
  let input = $state<HTMLInputElement | null>(null);
  let list = $state<HTMLDivElement | null>(null);
  const shown = $derived(filterHistory(commands, query));

  onMount(() => {
    input?.focus();
    load().then(
      (r) => {
        account = r.account || user;
        commands = r.commands;
        phase = r.supported ? 'ok' : 'none';
      },
      () => (phase = 'failed'),
    );
  });

  async function move(step: number): Promise<void> {
    if (shown.length === 0) return;
    hi = (hi + step + shown.length) % shown.length;
    await tick();
    list?.querySelector('.on')?.scrollIntoView({ block: 'nearest' });
  }

  function onKey(e: KeyboardEvent): void {
    if (e.isComposing) return;
    if (e.key === 'ArrowDown') void move(1);
    else if (e.key === 'ArrowUp') void move(-1);
    else if (e.key === 'Enter') {
      if (shown[hi] !== undefined) onpick(shown[hi]);
    } else if (e.key === 'Escape') {
      if (query) {
        query = '';
        hi = 0;
      } else onclose();
    } else return;
    e.preventDefault();
    e.stopPropagation();
  }

  async function copy(command: string): Promise<void> {
    try {
      await native.clipboardWrite(command).catch(() => navigator.clipboard.writeText(command));
      showToast(t('term.copied'));
    } catch {
      showToast(t('term.copyFailed'));
    }
    input?.focus();
  }
</script>

<button class="th-back" type="button" tabindex="-1" aria-label={t('common.close')} onclick={onclose}></button>
<div class="th" role="dialog" aria-modal="true" aria-label={t('term.history')}>
  <div class="th-head">
    <b>{account ? t('term.history.of', { name: account }) : t('term.history')}</b>
    <button class="btn xs" type="button" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><Icon name="x" size={14} /></button>
  </div>
  <label class="field th-q"><Icon name="search" size={14} /><input bind:this={input} value={query} oninput={(e) => { query = e.currentTarget.value; hi = 0; }} onkeydown={onKey} placeholder={t('term.history.search')} aria-label={t('term.history.search')} spellcheck="false" autocomplete="off" autocapitalize="off" /></label>
  <div class="th-list" bind:this={list}>
    {#if phase === 'ok' && shown.length > 0}
      {#each shown as c, i (c)}
        <div class="th-row" class:on={i === hi}>
          <button type="button" class="th-cmd" title={c} onclick={() => onpick(c)}>{oneLine(c)}</button>
          <button type="button" class="btn xs th-copy" title={t('term.history.copy')} aria-label={t('term.history.copy')} onclick={() => void copy(c)}><Icon name="copy" size={13} /></button>
        </div>
      {/each}
    {:else}
      <div class="th-note">{phase === 'loading' ? t('dash.loading') : phase === 'failed' ? t('term.history.failed') : phase === 'none' ? t('term.history.none') : query.trim() ? t('files.noMatch') : t('term.history.empty')}</div>
    {/if}
  </div>
  <div class="th-foot">{t('term.history.hint')}</div>
</div>

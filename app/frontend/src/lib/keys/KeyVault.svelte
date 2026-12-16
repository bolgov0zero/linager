<script lang="ts">
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import SearchField from '../SearchField.svelte';
  import { showToast } from '../toast';
  import KeyForm from './KeyForm.svelte';
  import { USE_ICONS, bindText } from './labels';
  import { SECRET_CLIP_SECONDS, copySecret, secretClip } from './secret-clip';
  import { removeEntry, vault } from './store';
  import { USES, accountOf, usesOf, type Entry, type KeyUse } from './vault';

  // The open vault: the keys at the left, the chosen one at the right, where it is also changed. No window over the window.
  let { dirty = $bindable(false) }: { /** A change of a key that is not taken yet. */ dirty?: boolean } = $props();

  let filter = $state<'all' | KeyUse>('all');
  let query = $state('');
  let selected = $state('');
  let editing = $state<string>(''); // the id of the key in the form, "new" for a new one
  let asking = $state(false);
  let revealed = $state(false);
  let held = $state(false); // the person tried to leave a changed form

  const entries = $derived($vault?.entries ?? []);
  const shown = $derived(entries.filter((e) => filter === 'all' || usesOf(e).includes(filter)).filter((e) => {
    const q = query.trim().toLowerCase();
    return !q || `${e.name} ${e.login} ${e.domain} ${bindText(e, t)}`.toLowerCase().includes(q);
  }).sort((a, b) => a.name.localeCompare(b.name)));
  const current = $derived(shown.find((e) => e.id === selected) ?? shown[0] ?? null);
  const edited = $derived(editing && editing !== 'new' ? (entries.find((e) => e.id === editing) ?? null) : null);

  $effect(() => {
    if (!editing) dirty = false;
    if (!dirty) held = false;
  });
  // a key that is gone (removed in another window) takes its form with it
  $effect(() => {
    if (editing && editing !== 'new' && !edited) editing = '';
  });

  /** The window is about to be closed or the vault locked: false while a change would be lost, and the form says so. */
  export function mayLeave(): boolean {
    if (!editing || !dirty) return true;
    held = true;
    return false;
  }
  function go(id: string, edit: string): void {
    if (!mayLeave()) return;
    selected = id;
    editing = edit;
    asking = false;
    revealed = false;
  }
  function cancel(): void {
    editing = '';
    dirty = false;
  }
  function saved(id: string): void {
    selected = id;
    editing = '';
    revealed = false;
  }
  async function copy(e: Entry, what: 'l' | 'p'): Promise<void> {
    const ok = await copySecret(`${e.id}${what}`, what === 'l' ? accountOf(e) : e.password);
    showToast(ok ? t('keys.web.copied', { s: SECRET_CLIP_SECONDS }) : t('term.copyFailed'));
  }
  const left = (e: Entry, what: 'l' | 'p'): number | null => ($secretClip && $secretClip.id === `${e.id}${what}` ? $secretClip.left : null);
  // Escape takes back the form or the question before it closes the window
  function escape(ev: KeyboardEvent): void {
    if (ev.key !== 'Escape' || ev.defaultPrevented || (!editing && !asking)) return;
    ev.preventDefault();
    if (editing) cancel();
    else asking = false;
  }
</script>

<svelte:window onkeydowncapture={escape} />

{#snippet marks(e: Entry, words: boolean)}
  <span class="kv-uses" class:mini={!words}>{#each USES.filter((u) => usesOf(e).includes(u)) as u (u)}<span class="kv-use k-{u}" title={t(`keys.type.${u}`)}><Icon name={USE_ICONS[u]} size={12} />{#if words}{t(`keys.type.${u}`)}{/if}</span>{/each}</span>
{/snippet}

{#snippet copyButton(e: Entry, what: 'l' | 'p')}
  {@const label = what === 'l' ? t('keys.copy.login') : t('keys.copy.pass')}
  <button class="btn sm" class:icon={left(e, what) === null} type="button" title={label} aria-label={label} onclick={() => void copy(e, what)}><Icon name="copy" size={13} />{#if left(e, what) !== null}<span class="mono">{left(e, what)}</span>{/if}</button>
{/snippet}

<div class="kvault">
  <div class="kv-left">
    <div class="kv-tools">
      <SearchField placeholder={t('keys.search')} bind:value={query} spellcheck={false} />
      <div class="seg" role="group" aria-label={t('keys.col.use')}>
        <button type="button" aria-pressed={filter === 'all'} onclick={() => (filter = 'all')}>{t('keys.filter.all')}</button>
        {#each USES as u (u)}<button type="button" aria-pressed={filter === u} onclick={() => (filter = u)}>{t(`keys.type.${u}`)}</button>{/each}
      </div>
    </div>
    <div class="kv-items">
      {#each shown as e (e.id)}
        <button class="kv-item" type="button" aria-current={editing !== 'new' && (edited ?? current)?.id === e.id} onclick={() => go(e.id, '')}>
          <span class="kv-av" aria-hidden="true">{e.name.slice(0, 1).toUpperCase()}</span>
          <span class="kv-t"><span class="kv-l1">{e.name}</span><span class="kv-l2 mono">{accountOf(e)}</span></span>
          {@render marks(e, false)}
        </button>
      {:else}<p class="kv-none">{entries.length === 0 ? '' : t('keys.nomatch')}</p>{/each}
    </div>
    <div class="kv-add"><button class="btn primary" type="button" onclick={() => go('', 'new')}><Icon name="plus" size={14} />{t('keys.add')}</button></div>
  </div>

  <div class="kv-right">
    {#if editing}
      {#if held}<p class="warnbox warn" role="alert">{t('keys.edit.unsaved')}</p>{/if}
      {#if editing === 'new'}<h4>{t('keys.edit.new')}</h4>{/if}
      {#key editing}<KeyForm entry={edited} onsaved={saved} oncancel={cancel} bind:dirty />{/key}
    {:else if current}
      <div class="kv-head">
        <span class="kv-av big" aria-hidden="true">{current.name.slice(0, 1).toUpperCase()}</span>
        <span class="kv-t"><b title={current.name}>{current.name}</b>{@render marks(current, true)}</span>
        <button class="btn flat sm icon" type="button" title={t('keys.edit')} aria-label={t('keys.edit')} onclick={() => go(current.id, current.id)}><Icon name="pencil" size={13} /></button>
        <button class="btn flat sm icon dng kv-del" type="button" title={t('keys.delete')} aria-label={t('keys.delete')} onclick={() => (asking = true)}><Icon name="trash-2" size={13} /></button>
      </div>
      {#if asking}
        <div class="kv-ask" role="alertdialog" aria-label={t('keys.delete')}>
          <span>{t('keys.delete.text', { name: current.name })}</span>
          <button class="btn sm danger" type="button" onclick={() => { asking = false; removeEntry(current.id); }}>{t('keys.delete')}</button>
          <button class="btn sm" type="button" onclick={() => (asking = false)}>{t('common.cancel')}</button>
        </div>
      {/if}
      <div class="kv-row"><span>{t('keys.col.login')}</span><span class="kv-v mono">{accountOf(current)}</span><span class="kv-acts">{@render copyButton(current, 'l')}</span></div>
      <div class="kv-row"><span>{t('keys.f.pass')}</span><span class="kv-v mono">{revealed ? current.password : current.password ? '••••••••••' : '—'}</span>
        <span class="kv-acts"><button class="btn flat sm icon" type="button" title={revealed ? t('keys.pass.hide') : t('keys.pass.show')} aria-label={revealed ? t('keys.pass.hide') : t('keys.pass.show')} disabled={!current.password} onclick={() => (revealed = !revealed)}><Icon name={revealed ? 'eye-off' : 'eye'} size={13} /></button>{@render copyButton(current, 'p')}</span></div>
      <div class="kv-row"><span>{t('keys.col.bind')}</span><span class="kv-chips">
        {#each current.groups as g (g.id)}<span class="kv-chip">{t('keys.bind.group', { name: g.name })}</span>{/each}
        {#each current.servers as s (s.id)}<span class="kv-chip">{s.name}</span>{/each}
        {#if current.groups.length + current.servers.length === 0}<span class="kv-chip all">{t('keys.bind.all')}</span>{/if}
      </span><span></span></div>
      <div class="kv-row"><span>{t('keys.note')}</span><span class="kv-v kv-note" class:dim={!current.note}>{current.note || t('keys.note.none')}</span><span></span></div>
    {:else}
      <p class="kv-none">{entries.length === 0 ? t('keys.empty') : t('keys.nomatch')}</p>
    {/if}
  </div>
</div>

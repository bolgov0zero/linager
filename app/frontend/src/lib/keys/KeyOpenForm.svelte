<script lang="ts">
  import { onMount } from 'svelte';
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { forgetKnown, openPicked } from './store';
  import { VaultError } from './vault';
  import { forgetVaultFile, pickVaultFile, rememberedVaultFile, type Picked } from './vaultFile';

  /**
   * The fields that open the vault: the file and the passphrase. Used by the window "Keys" and by the small window of a form.
   * `compact` is the small window: one field (the lock, the passphrase, the menu "other file / forget", the arrow) instead of the form.
   */
  let { onopened, compact = false, known = $bindable(false) }: { onopened?: () => void; compact?: boolean; /** A file is chosen: the window shows its menu. */ known?: boolean } = $props();

  let picked = $state<Picked | null>(null);
  let pass = $state('');
  let busy = $state(false);
  let error = $state('');
  // the file chosen in the last seven days is offered again: only the passphrase is asked
  let remembered = $state(false);
  let menuOpen = $state(false);
  let input = $state<HTMLInputElement | null>(null);
  // the passphrase is asked for at once: where the file is known the cursor is in its field
  $effect(() => {
    if (picked && input) input.focus();
  });
  $effect(() => {
    known = !!picked;
  });
  // the menu closes on a click elsewhere and on Escape (which then does not close the window under it)
  $effect(() => {
    if (!menuOpen) return;
    const off = (e: PointerEvent): void => {
      if (!(e.target as Element | null)?.closest('.kc-menu, .kc-dots')) menuOpen = false;
    };
    const esc = (e: KeyboardEvent): void => {
      if (e.key !== 'Escape') return;
      e.stopImmediatePropagation();
      menuOpen = false;
    };
    window.addEventListener('pointerdown', off, true);
    window.addEventListener('keydown', esc, true);
    return () => {
      window.removeEventListener('pointerdown', off, true);
      window.removeEventListener('keydown', esc, true);
    };
  });
  onMount(async () => {
    const r = await rememberedVaultFile();
    if (r && !picked) {
      picked = r;
      remembered = true;
    }
  });

  export async function choose(): Promise<void> {
    error = '';
    try {
      const p = await pickVaultFile();
      if (p) {
        picked = p;
        remembered = false;
      }
    } catch {
      error = t('common.genericError');
    }
  }
  export async function forget(): Promise<void> {
    await forgetVaultFile();
    forgetKnown();
    picked = null;
    remembered = false;
  }
  async function submit(): Promise<void> {
    if (!picked || !pass || busy) return;
    busy = true;
    error = '';
    try {
      await openPicked(picked, pass);
      pass = '';
      picked = null;
      remembered = false;
      onopened?.();
    } catch (e) {
      error = e instanceof VaultError ? t(`keys.err.${e.code}`) : t('common.genericError');
    } finally {
      busy = false;
    }
  }
</script>

{#if compact}
  <form class="kc" onsubmit={(e) => { e.preventDefault(); void submit(); }}>
    <div class="kc-box">
      {#if picked}
        <span class="kc-ic"><Icon name="lock" size={15} /></span>
        <input class="kc-in" type="password" bind:this={input} bind:value={pass} autocomplete="current-password" placeholder={t('keys.compact.ph', { name: picked.name })} aria-label={t('keys.compact.ph', { name: picked.name })} oninput={() => (error = '')} />
        <button class="kc-dots" type="button" title={t('keys.compact.menu')} aria-label={t('keys.compact.menu')} aria-haspopup="menu" aria-expanded={menuOpen} disabled={busy} onclick={() => (menuOpen = !menuOpen)}><Icon name="ellipsis" size={15} /></button>
      {:else}
        <span class="kc-ic dim"><Icon name="folder" size={15} /></span>
        <button class="kc-pick" type="button" onclick={choose}>{t('keys.compact.pick')}</button>
      {/if}
      <button class="kc-go" type="submit" title={busy ? t('keys.open.busy') : t('keys.unlock.go')} aria-label={t('keys.unlock.go')} disabled={!picked || !pass || busy}><Icon name="arrow-right" size={16} /></button>
    </div>
    {#if error}<div class="kc-err" role="alert">{error}</div>{/if}
    {#if menuOpen}
      <div class="kc-menu" role="menu">
        <button type="button" role="menuitem" onclick={() => { menuOpen = false; void choose(); }}>{t('keys.unlock.other')}</button>
        <button type="button" role="menuitem" class="danger" onclick={() => { menuOpen = false; void forget(); }}>{t('keys.file.forget')}</button>
      </div>
    {/if}
  </form>
{:else}
<form class="kstart-open" onsubmit={(e) => { e.preventDefault(); void submit(); }}>
  {#if picked}
    <div class="kstart-hero">
      <span class="ki"><Icon name="lock" size={24} /></span>
      <b title={picked.name}>{picked.name}</b>
      <small class="dim">{busy ? t('keys.open.busy') : remembered ? t('keys.remembered.hint') : t('keys.open.hint')}</small>
    </div>
    <span class="kstart-in">
      <Icon name="lock" size={15} />
      <input type="password" bind:this={input} bind:value={pass} autocomplete="current-password" placeholder={t('keys.pass')} aria-label={t('keys.pass')} oninput={() => (error = '')} />
      <button class="kstart-go" type="submit" title={t('keys.unlock.go')} aria-label={t('keys.unlock.go')} disabled={!pass || busy}><Icon name="arrow-right" size={16} /></button>
    </span>
  {:else}
    <button class="kstart-pick" type="button" onclick={choose}><Icon name="folder-open" size={24} />{t('keys.compact.pick')}<small class="dim">{t('keys.open.pickHint')}</small></button>
  {/if}
  {#if error}<div class="err" role="alert">{error}</div>{/if}
</form>
{/if}

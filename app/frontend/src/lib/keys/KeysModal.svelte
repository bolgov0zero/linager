<script lang="ts">
  import { onMount } from 'svelte';
  import CustomSelect from '../CustomSelect.svelte';
  import Icon from '../Icon.svelte';
  import Menu from '../Menu.svelte';
  import { confirmAsk } from '../dialogs.svelte';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import { showToast } from '../toast';
  import KeyOpenForm from './KeyOpenForm.svelte';
  import KeyVault from './KeyVault.svelte';
  import { LOCK_CHOICES, autosave, closeVault, createVault, flush, lockMinutes, lockWaiting, saveFile, setLockMinutes, touch, vault } from './store';
  import { DEFAULT_FILE, PASSPHRASE_MIN, VaultError } from './vault';

  // The window "Keys": create or open the personal vault, then list, add, change and delete the keys.
  let { onclose }: { onclose: () => void } = $props();

  // ---- the vault is closed ----
  // opening the known file is on the surface; the new vault and the explanation are folded, one at a time
  let fold = $state<'' | 'create' | 'about'>('');
  let known = $state(false);
  let opener = $state<KeyOpenForm | null>(null);
  const toggle = (which: 'create' | 'about'): void => {
    fold = fold === which ? '' : which;
  };
  let p1 = $state('');
  let p2 = $state('');
  let createBusy = $state(false);
  let createError = $state('');
  const strength = $derived(p1.length < 8 ? 1 : p1.length < 12 ? 2 : p1.length < 16 ? 3 : 4);
  const createHint = $derived(p1.length > 0 && p1.length < PASSPHRASE_MIN ? t('keys.create.short') : p2 && p1 !== p2 ? t('keys.create.mismatch') : t('keys.create.hint', { n: PASSPHRASE_MIN }));
  const canCreate = $derived(p1.length >= PASSPHRASE_MIN && p1 === p2 && !createBusy);

  async function create(): Promise<void> {
    if (!canCreate) return;
    createBusy = true;
    createError = '';
    try {
      if (await createVault(p1)) {
        showToast(t('keys.created', { name: $vault?.file ?? DEFAULT_FILE }));
        p1 = p2 = '';
      }
    } catch (e) {
      createError = e instanceof VaultError ? t(`keys.err.${e.code}`) : t('common.genericError');
    } finally {
      createBusy = false;
    }
  }

  // ---- the vault is open ----
  let list = $state<KeyVault | null>(null);
  let dirty = $state(false);
  let info = $state(false);
  const entries = $derived($vault?.entries ?? []);
  /** The window closes, unless a changed key would be lost: then the form says so. */
  function close(): void {
    if (!$vault || (list?.mayLeave() ?? true)) onclose();
  }
  // the explanation closes on a press elsewhere and on Escape (which then does not close the window under it)
  const away = (e: PointerEvent): void => {
    if (info && !(e.target as Element | null)?.closest('.kv-info, .pop')) info = false;
  };
  const escape = (e: KeyboardEvent): void => {
    if (!info || e.key !== 'Escape') return;
    e.preventDefault();
    info = false;
  };
  const lockOptions = $derived(LOCK_CHOICES.map((m) => ({ v: String(m), t: m === 0 ? t('keys.lock.off') : t('keys.lock.m', { n: m }) })));

  async function save(): Promise<boolean> {
    const ok = await saveFile();
    if (ok) showToast(t('keys.savedToast', { name: $vault?.file ?? '' }));
    return ok;
  }
  async function closeAsk(): Promise<void> {
    if (!(list?.mayLeave() ?? true)) return;
    if ($vault?.dirty) await flush(); // the last changes go into the file before it closes
    if (!$vault?.dirty) return closeVault();
    // saving first; "drop" closes at once
    const keep = await confirmAsk({ title: t('keys.closeAsk.title'), text: t('keys.closeAsk.text'), ok: t('keys.closeAsk.save'), cancel: t('keys.closeAsk.drop'), danger: false });
    if (keep) {
      if (await save()) closeVault();
    } else closeVault();
  }
  onMount(() => touch());
</script>

<svelte:window onpointerdown={away} onkeydowncapture={escape} />

<Modal title={t('keys.title')} wide={!!$vault} onclose={close} extra={$vault ? vaultHead : known ? fileMenu : undefined}>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="mdl-stack" class:kv-wrap={!!$vault} onpointerdown={touch} onkeydown={touch}>
    {#if !$vault}
      <div class="kstart">
        <KeyOpenForm bind:this={opener} bind:known />

        <section class="kfold">
          <button class="kfold-h" type="button" aria-expanded={fold === 'create'} onclick={() => toggle('create')}><Icon name="plus" size={15} /><span>{t('keys.create.title')}</span><Icon name={fold === 'create' ? 'chevron-down' : 'chevron-right'} size={14} /></button>
          <!-- kept in the page while folded: what was typed stays -->
          <form class="kfold-b" hidden={fold !== 'create'} onsubmit={(e) => { e.preventDefault(); void create(); }}>
            <span class="field"><input type="password" bind:value={p1} autocomplete="new-password" placeholder={t('keys.pass')} aria-label={t('keys.pass')} /></span>
            <span class="meter" aria-hidden="true">{#each [1, 2, 3, 4] as n (n)}<i class:on={p1.length > 0 && n <= strength} class:w={strength === 3} class:c={strength < 3}></i>{/each}</span>
            <span class="field"><input type="password" bind:value={p2} autocomplete="new-password" placeholder={t('keys.pass2')} aria-label={t('keys.pass2')} /></span>
            <p class="dim">{createHint}</p>
            <p class="warnbox warn">{t('keys.create.warnShort')}</p>
            {#if createError}<div class="err" role="alert">{createError}</div>{/if}
            <button class="btn primary" type="submit" disabled={!canCreate}>{createBusy ? t('keys.create.busy') : t('keys.create.go')}</button>
          </form>
        </section>

        <section class="kfold quiet">
          <button class="kfold-h" type="button" aria-expanded={fold === 'about'} onclick={() => toggle('about')}><span>{t('keys.about')}</span><Icon name={fold === 'about' ? 'chevron-down' : 'chevron-right'} size={14} /></button>
          {#if fold === 'about'}<div class="kfold-b"><p>{t('keys.intro')}</p><p>{t('keys.create.warn')}</p></div>{/if}
        </section>
      </div>
    {:else}
      {#if $lockWaiting}<p class="warnbox warn" role="status">{t('keys.lock.waiting')}</p>{/if}
      <KeyVault bind:this={list} bind:dirty />
    {/if}
  </div>
</Modal>
{#snippet vaultHead()}
  {#if $vault}
    <span class="kv-file" title={$vault.saveError ? t('keys.saveFailed') : `${t('keys.state.open')}: ${$vault.file}`}>
      <span class="dot" class:ok={!$vault.saveError} class:crit={!!$vault.saveError}></span><b>{$vault.file}</b><span>{t('keys.count', { n: entries.length })}</span>
    </span>
    {#if $vault.saveError}<span class="badge b-crit">{t('keys.saveFailed')}</span>
    {:else if $vault.dirty || $vault.saving}<span class="dim">{t('keys.saving')}</span>{/if}
    <span class="grow"></span>
    {#if $vault.saveError || !$autosave}<button class="btn sm primary" type="button" onclick={() => void save()}>{t('keys.save')}</button>{/if}
    <span class="kv-info">
      <button class="btn flat sm icon" type="button" title={t('keys.info')} aria-label={t('keys.info')} aria-expanded={info} onclick={() => (info = !info)}><Icon name="info" size={14} /></button>
      {#if info}
        <div class="kv-infobox">
          <div class="kv-lock"><span>{t('keys.lock.label')}</span><CustomSelect small value={String($lockMinutes)} options={lockOptions} onchange={(v) => setLockMinutes(Number(v))} /></div>
          <p>{t('keys.legend')}</p>
        </div>
      {/if}
    </span>
    <button class="btn sm kv-close" type="button" onclick={closeAsk}><Icon name="lock" size={13} />{t('keys.close')}</button>
  {/if}
{/snippet}
{#snippet fileMenu()}
  <Menu iconOnly icon="ellipsis" label={t('keys.compact.menu')} items={[{ v: 'other', t: t('keys.unlock.other') }, { v: 'forget', t: t('keys.file.forget'), danger: true }]} onpick={(v) => void (v === 'forget' ? opener?.forget() : opener?.choose())} />
{/snippet}

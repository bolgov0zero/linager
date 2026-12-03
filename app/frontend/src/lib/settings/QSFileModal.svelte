<script lang="ts">
  import { untrack } from 'svelte';
  import type { QSAddress, QSFile, QSTagRow } from '../api';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import TagChip from '../TagChip.svelte';

  // A new Quick Support program, or the name and the tags of one that was issued (the program itself stays as downloaded).
  let { file, tags, addresses, busy, error, onsave, onclose }: { file: QSFile | null; tags: QSTagRow[]; addresses: QSAddress[]; busy: boolean; error: string; onsave: (label: string, tags: number[], address: string) => void; onclose: () => void } = $props();

  const MAX = 64;
  let label = $state(untrack(() => file?.label ?? ''));
  let picked = $state<number[]>(untrack(() => file?.tags.map((x) => x.id) ?? []));
  let address = $state<string>(untrack(() => addresses[0]?.kind ?? ''));
  const toggle = (id: number): void => {
    picked = picked.includes(id) ? picked.filter((x) => x !== id) : [...picked, id];
  };
</script>

<Modal title={t(file ? 'qs.files.edit' : 'qs.files.new')} {onclose}>
  <form id="qs-file" class="mdl-stack" onsubmit={(e) => { e.preventDefault(); onsave(label.trim(), picked, address); }}>
    <label class="mdl-stack"><span>{t('qs.files.label')}</span><span class="field"><input maxlength={MAX} autocomplete="off" spellcheck="false" placeholder={t('qs.files.labelHint')} bind:value={label} /></span></label>
    {#if !file}
      <div class="mdl-stack">
        <span>{t('qs.files.address')}</span>
        {#each addresses as a (a.kind)}
          <label class="ck"><input type="radio" name="qs-address" value={a.kind} bind:group={address} /><span>{t(`qs.address.${a.kind}`)}</span><span class="mono dim">{a.address}</span></label>
        {:else}<p class="err" role="alert">{t('qs.files.noAddress')}</p>{/each}
        <p class="dim small">{t('qs.files.addressHint')}</p>
      </div>
    {/if}
    <div class="mdl-stack">
      <span>{t('qs.files.tags')}</span>
      <div class="acc-blocks">
        {#each tags as tag (tag.id)}
          <label class="ck acc-sr"><input type="checkbox" checked={picked.includes(tag.id)} onchange={() => toggle(tag.id)} /><TagChip name={tag.name} color={tag.color} /></label>
        {:else}<p class="dim">{t('qs.files.noTags')}</p>{/each}
      </div>
      {#if picked.length === 0}<p class="dim small">{t('qs.files.untagged')}</p>{/if}
    </div>
    {#if error}<div class="err" role="alert">{error}</div>{/if}
  </form>
  {#snippet foot()}
    <span class="spacer"></span>
    <button class="btn" type="button" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" type="submit" form="qs-file" disabled={busy || !label.trim() || (!file && !address)}>{t(file ? 'qs.files.save' : 'qs.files.create')}</button>
  {/snippet}
</Modal>

<script lang="ts">
  import { untrack } from 'svelte';
  import type { QSTagRow } from '../api';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import Switch from '../Switch.svelte';
  import TagToggle from '../TagToggle.svelte';

  // The right "Quick Support" of an operator and the tags of Quick Support that say which computers they reach.
  let { tags, on, selected, onsave, onclose }: { tags: QSTagRow[]; on: boolean; selected: number[]; onsave: (on: boolean, tags: number[]) => void; onclose: () => void } = $props();

  let enabled = $state(untrack(() => on));
  let picked = $state<number[]>(untrack(() => [...selected]));
  const toggle = (id: number): void => {
    picked = picked.includes(id) ? picked.filter((x) => x !== id) : [...picked, id];
  };
</script>

<Modal title={t('qs.access.title')} {onclose}>
  <p class="dim">{t('qs.access.hint')}</p>
  <div class="d-line"><span class="two-l"><span>{t('qs.access.allow')}</span><small>{t('qs.access.allowHint')}</small></span><Switch checked={enabled} label={t('qs.access.allow')} onflip={() => (enabled = !enabled)} /></div>
  {#if enabled}
    <p class="warnbox warn" role="status">{t('qs.access.warn')}</p>
    <div class="tag-pick" role="group" aria-label={t('qs.files.tags')}>
      {#each tags as tag (tag.id)}
        <TagToggle name={tag.name} color={tag.color} on={picked.includes(tag.id)} onflip={() => toggle(tag.id)} />
      {:else}<p class="dim">{t('qs.access.noTags')}</p>{/each}
    </div>
    {#if picked.length === 0 && tags.length > 0}<p class="dim">{t('qs.access.none')}</p>{/if}
  {/if}
  {#snippet foot()}
    <span class="spacer"></span>
    <button class="btn" type="button" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" type="button" onclick={() => onsave(enabled, enabled ? picked : [])}>{t('st.acc.apply')}</button>
  {/snippet}
</Modal>

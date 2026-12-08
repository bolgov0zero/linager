<script lang="ts">
  import { untrack } from 'svelte';
  import type { WebResource } from '../api';
  import Icon from '../Icon.svelte';
  import Modal from '../Modal.svelte';
  import SearchField from '../SearchField.svelte';
  import { t } from '../i18n.svelte';

  // The resources given to an operator. The access of a resource is its own: it is not implied by the access to its server,
  // and an operator opens only the resources chosen here.
  let { resources, selected, onsave, onclose }: { resources: WebResource[]; selected: number[]; onsave: (ids: number[]) => void; onclose: () => void } = $props();

  let picked = $state<number[]>(untrack(() => [...selected]));
  let search = $state('');

  const q = $derived(search.trim().toLowerCase());
  const shown = $derived(resources.filter((r) => !q || `${r.name} ${r.server_name} ${r.address}`.toLowerCase().includes(q)));
  const toggle = (id: number): void => {
    picked = picked.includes(id) ? picked.filter((x) => x !== id) : [...picked, id];
  };
</script>

<Modal title={t('st.acc.web.title')} {onclose}>
  <p class="dim">{t('st.acc.web.hint')}</p>
  {#if resources.length > 8}<SearchField placeholder={t('st.acc.web.search')} bind:value={search} spellcheck={false} />{/if}
  <div class="acc-blocks">
    {#each shown as r (r.id)}
      <label class="ck acc-sr"><input type="checkbox" checked={picked.includes(r.id)} onchange={() => toggle(r.id)} /><Icon name={r.icon} size={14} /><span>{r.name}</span>{#if r.kind === 'tcp'}<span class="badge b-info">TCP</span>{/if}<span class="dim">{r.server_name}</span></label>
    {:else}<p class="dim">{t('st.acc.web.none')}</p>{/each}
  </div>
  {#snippet foot()}
    <span class="dim">{t('st.acc.web.total', { n: picked.length })}</span>
    <span class="spacer"></span>
    <button class="btn" type="button" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" type="button" onclick={() => onsave(picked)}>{t('st.acc.apply')}</button>
  {/snippet}
</Modal>

<script lang="ts">
  import Icon from '../Icon.svelte';
  import { untrack } from 'svelte';
  import Modal from '../Modal.svelte';
  import SearchField from '../SearchField.svelte';
  import { t } from '../i18n.svelte';
  import { chainOf, flatten, subtreesOf } from '../folders';
  import { bindables, type Directory, type KeyKind } from './bind';

  // Where a key is bound: folders and servers. A folder covers all its servers and the folders under it, also the future ones. Nothing marked: all servers.
  let { dir, kind, servers, groups, onapply, onclose }: { dir: Directory; /** What the key is for (its type and, for two of the three, which): what it may be bound to depends on it. */ kind: KeyKind; servers: string[]; groups: number[]; onapply: (servers: string[], groups: number[]) => void; onclose: () => void } = $props();

  let pickedS = $state<string[]>(untrack(() => [...servers]));
  let pickedG = $state<number[]>(untrack(() => [...groups]));
  let q = $state('');

  // the servers of the list (or the web resources) that the type of the key may be bound to; every folder is shown
  const items = $derived(bindables(dir, kind));
  /** The word of the texts: the type, or "multi" for a key that is for two of the three. */
  const word = $derived(kind.uses ? 'multi' : kind.type);
  const coveredFolders = $derived(subtreesOf(dir.groups, pickedG));
  const covered = (id: string): boolean => {
    const g = items.find((s) => s.id === id)?.group_id;
    return g != null && coveredFolders.has(g);
  };
  const nodes = $derived(flatten(dir.groups));
  const viaParent = (id: number): boolean => chainOf(dir.groups, id).slice(1).some((x) => pickedG.includes(x));
  const shown = $derived(items.filter((s) => !q.trim() || s.name.toLowerCase().includes(q.trim().toLowerCase())).sort((a, b) => a.name.localeCompare(b.name)));
  const total = $derived(items.filter((s) => pickedS.includes(s.id) || covered(s.id)).length);
  const toggleS = (id: string): void => {
    pickedS = pickedS.includes(id) ? pickedS.filter((x) => x !== id) : [...pickedS, id];
  };
  const toggleG = (id: number): void => {
    pickedG = pickedG.includes(id) ? pickedG.filter((x) => x !== id) : [...pickedG, id];
  };
</script>

<Modal title={t('keys.bindModal.title')} {onclose}>
  <p class="dim">{t('keys.bindModal.hint')}</p>
  {#if dir.groups.length}
    <div class="bind-list">{#each nodes as g (g.id)}<label class="ck" style="padding-left:{g.depth * 16}px"><input type="checkbox" checked={pickedG.includes(g.id) || viaParent(g.id)} disabled={viaParent(g.id)} onchange={() => toggleG(g.id)} />{g.name}</label>{/each}</div>
  {/if}
  <p class="dim">{t(`keys.bindModal.only.${word}`)}</p>
  <SearchField placeholder={t('pult.search')} bind:value={q} spellcheck={false} />
  <div class="bind-list">
    {#each shown as s (s.id)}
      <label class="ck"><input type="checkbox" checked={pickedS.includes(s.id) || covered(s.id)} disabled={covered(s.id)} onchange={() => toggleS(s.id)} />{s.name}</label>
    {:else}<p class="dim">{t(`keys.bindModal.empty.${word}`)}</p>{/each}
  </div>
  <p class="dim">{pickedS.length + pickedG.length === 0 ? t('keys.bindModal.none') : t('keys.bindModal.total', { n: total })}</p>
  {#snippet foot()}
    <span class="spacer"></span>
    <button class="btn" type="button" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary done-btn" type="button" title={t('keys.edit.done')} aria-label={t('keys.edit.done')} onclick={() => onapply(pickedS, pickedG)}><Icon name="check" size={16} /></button>
  {/snippet}
</Modal>

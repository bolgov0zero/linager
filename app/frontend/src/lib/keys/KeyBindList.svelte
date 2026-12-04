<script lang="ts">
  import { chainOf, flatten, subtreesOf } from '../folders';
  import { t } from '../i18n.svelte';
  import SearchField from '../SearchField.svelte';
  import { bindables, type Directory, type KeyKind } from './bind';

  // Where a key is bound: folders and servers. A folder covers all its servers and the folders under it, also the future ones. Nothing marked: all servers.
  let { dir, kind, servers, groups, onchange }: { dir: Directory; /** What the key is for (its type and, for two of the three, which): what it may be bound to depends on it. */ kind: KeyKind; servers: string[]; groups: number[]; onchange: (servers: string[], groups: number[]) => void } = $props();

  let q = $state('');

  // the servers of the list (or the web resources) that the type of the key may be bound to; every folder is shown
  const items = $derived(bindables(dir, kind));
  /** The word of the texts: the type, or "multi" for a key that is for two of the three. */
  const word = $derived(kind.uses ? 'multi' : kind.type);
  const coveredFolders = $derived(subtreesOf(dir.groups, groups));
  const covered = (id: string): boolean => {
    const g = items.find((s) => s.id === id)?.group_id;
    return g != null && coveredFolders.has(g);
  };
  const nodes = $derived(flatten(dir.groups));
  const viaParent = (id: number): boolean => chainOf(dir.groups, id).slice(1).some((x) => groups.includes(x));
  const shown = $derived(items.filter((s) => !q.trim() || s.name.toLowerCase().includes(q.trim().toLowerCase())).sort((a, b) => a.name.localeCompare(b.name)));
  const total = $derived(items.filter((s) => servers.includes(s.id) || covered(s.id)).length);
  const toggleS = (id: string): void => onchange(servers.includes(id) ? servers.filter((x) => x !== id) : [...servers, id], groups);
  const toggleG = (id: number): void => onchange(servers, groups.includes(id) ? groups.filter((x) => x !== id) : [...groups, id]);
</script>

<div class="kv-bind">
  <p class="dim">{t('keys.bindModal.hint')}</p>
  {#if dir.groups.length}
    <div class="bind-list">{#each nodes as g (g.id)}<label class="ck" style="padding-left:{g.depth * 16}px"><input type="checkbox" checked={groups.includes(g.id) || viaParent(g.id)} disabled={viaParent(g.id)} onchange={() => toggleG(g.id)} />{g.name}</label>{/each}</div>
  {/if}
  <p class="dim">{t(`keys.bindModal.only.${word}`)}</p>
  <!-- Enter in the search must not save the whole key -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div onkeydown={(e) => e.key === 'Enter' && e.preventDefault()}><SearchField placeholder={t('pult.search')} bind:value={q} spellcheck={false} /></div>
  <div class="bind-list">
    {#each shown as s (s.id)}
      <label class="ck"><input type="checkbox" checked={servers.includes(s.id) || covered(s.id)} disabled={covered(s.id)} onchange={() => toggleS(s.id)} />{s.name}</label>
    {:else}<p class="dim">{t(`keys.bindModal.empty.${word}`)}</p>{/each}
  </div>
  <p class="dim">{servers.length + groups.length === 0 ? t('keys.bindModal.none') : t('keys.bindModal.total', { n: total })}</p>
</div>

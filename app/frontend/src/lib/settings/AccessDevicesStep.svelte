<script lang="ts">
  import { untrack } from 'svelte';
  import type { Group, ServerCard, TagRow } from '../api';
  import { subtreesOf } from '../folders';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import SearchField from '../SearchField.svelte';
  import TagToggle from '../TagToggle.svelte';
  import { folderState, LOOSE, toggleFolder, treeRows, visibleDevices, whyVisible, type Draft, type FolderKey } from './access-model';

  // Which devices a person sees: the tree of folders (folded at first) and, on the next tab, the tags. A folder covers everything
  // under it, also what joins later; tags add to it.
  let { draft = $bindable(), groups, servers, tags }: { draft: Draft; groups: Group[]; servers: ServerCard[]; tags: TagRow[] } = $props();

  let tab = $state<'tree' | 'tags'>(untrack(() => (draft.tags.length > 0 && draft.groups.length + draft.servers.length === 0 ? 'tags' : 'tree')));
  let open = $state(new Set<FolderKey>());
  let search = $state('');
  let listed = $state(false);

  const covered = $derived(subtreesOf(groups, draft.groups));
  const rows = $derived(treeRows(groups, servers, open, search, t('st.acc.servers.ungrouped')));
  const seen = $derived(visibleDevices(draft, groups, servers));
  const tagName = (id: number): string => tags.find((x) => x.id === id)?.name ?? `#${id}`;

  function fold(key: FolderKey): void {
    const next = new Set(open);
    if (!next.delete(key)) next.add(key);
    open = next;
  }
  const expand = (): void => void (open = new Set<FolderKey>([...groups.map((g) => g.id), LOOSE]));
  const collapse = (): void => void (open = new Set());
  const pickFolder = (key: FolderKey): void => void (draft = { ...draft, ...toggleFolder(draft, groups, servers, key) });
  const pickDevice = (id: string): void => void (draft = { ...draft, servers: draft.servers.includes(id) ? draft.servers.filter((x) => x !== id) : [...draft.servers, id] });
  const pickTag = (id: number): void => void (draft = { ...draft, tags: draft.tags.includes(id) ? draft.tags.filter((x) => x !== id) : [...draft.tags, id] });
</script>

<div class="ax-bar">
  <span class="seg">
    <button type="button" aria-pressed={tab === 'tree'} onclick={() => (tab = 'tree')}><Icon name="folder" size={14} />{t('st.ax.dev.tree')}{draft.groups.length + draft.servers.length > 0 ? ` · ${draft.groups.length + draft.servers.length}` : ''}</button>
    <button type="button" aria-pressed={tab === 'tags'} onclick={() => (tab = 'tags')}><Icon name="tag" size={14} />{t('st.ax.dev.tags')}{draft.tags.length > 0 ? ` · ${draft.tags.length}` : ''}</button>
  </span>
  <span class="grow"></span>
  {#if tab === 'tree'}
    <SearchField placeholder={t('st.acc.servers.search')} bind:value={search} spellcheck={false} />
    <button class="btn flat icon" type="button" title={t('st.ax.dev.expand')} aria-label={t('st.ax.dev.expand')} onclick={expand}><Icon name="chevrons-up-down" size={14} /></button>
    <button class="btn flat icon" type="button" title={t('st.ax.dev.collapse')} aria-label={t('st.ax.dev.collapse')} onclick={collapse}><Icon name="chevrons-down-up" size={14} /></button>
  {/if}
</div>

{#if tab === 'tree'}
  <div class="ax-box">
    {#each rows as r (r.kind === 'folder' ? `f${r.key}` : r.server.id)}
      {#if r.kind === 'folder'}
        {@const st = folderState(draft, groups, servers, r.key)}
        <div class="ax-tr ax-fold" style="padding-left:{8 + r.depth * 22}px">
          <button class="ax-tw" type="button" aria-label={r.name} aria-expanded={r.open} onclick={() => fold(r.key)}><Icon name={r.open ? 'chevron-down' : 'chevron-right'} size={14} /></button>
          <input type="checkbox" aria-label={r.name} checked={st.whole} indeterminate={st.mix} disabled={st.inherited || (r.key === LOOSE && st.total === 0)} onchange={() => pickFolder(r.key)} />
          <button class="ax-name" type="button" onclick={() => fold(r.key)}>
            <Icon name={r.open ? 'folder-open' : 'folder'} size={14} /><span class="ax-nm">{r.name}</span>
            <span class="ax-meta">{st.total > 0 ? t('st.users.nServers', { n: st.total }) : t('st.ax.dev.empty')}</span>
            <span class="grow"></span>
            <span class="ax-picked">{st.whole && r.key !== LOOSE ? t('st.ax.dev.whole') : st.visible > 0 ? t('st.ax.dev.part', { n: st.visible, all: st.total }) : ''}</span>
          </button>
        </div>
      {:else}
        {@const why = whyVisible(draft, covered, r.server)}
        {@const fixed = why !== null && why.by !== 'self'}
        <label class="ax-tr ax-dev" style="padding-left:{34 + r.depth * 22}px">
          <input type="checkbox" checked={why !== null || draft.servers.includes(r.server.id)} disabled={fixed} onchange={() => pickDevice(r.server.id)} />
          <Icon name="monitor" size={14} /><span class="ax-nm">{r.server.name}</span><span class="ax-meta mono">{r.server.address}</span>
          <span class="grow"></span>
          {#if why?.by === 'folder'}<span class="ax-why">{t('st.ax.dev.byFolder')}</span>{:else if why?.by === 'tag'}<span class="ax-why"><Icon name="tag" size={11} />{tagName(why.tag)}</span>{/if}
        </label>
      {/if}
    {:else}<p class="dim ax-none">{t('st.acc.servers.none')}</p>{/each}
  </div>
{:else}
  <div class="tag-pick" role="group" aria-label={t('st.ax.dev.tags')}>
    {#each tags as tag (tag.id)}
      <TagToggle name={tag.name} color={tag.color} note={String(tag.servers)} title={tag.servers === 0 ? t('st.acc.tags.noServers') : t('st.acc.tags.servers', { n: tag.servers })} on={draft.tags.includes(tag.id)} onflip={() => pickTag(tag.id)} />
    {:else}<p class="dim">{t('st.acc.tags.none')}</p>{/each}
  </div>
  <p class="dim">{t('st.acc.tags.hint')}</p>
{/if}

<div class="ax-total">
  <button type="button" aria-expanded={listed} onclick={() => (listed = !listed)}><Icon name="eye" size={14} /><span>{t('st.ax.dev.total', { n: seen.length, all: servers.length })}</span><span class="grow"></span><Icon name={listed ? 'chevron-up' : 'chevron-down'} size={14} /></button>
  {#if listed}<div class="chips-s">{#each seen as s (s.id)}<span class="tag-s">{s.name}</span>{/each}</div>{/if}
</div>

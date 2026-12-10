<script lang="ts">
  import type { Group, ServerCard } from './api';
  import SideGrip from './SideGrip.svelte';
  import { side } from './side-width.svelte';
  import { buildTree, foldersWith, subtreeIds, type FolderNode } from './folders';
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';
  import { isAdmin } from './me.svelte';
  import { getPref, setPref } from './prefs';

  // The sidebar of the dashboard: the tree of the folders with the number of servers in each (everything under a folder counts).
  // The choice is 'all', 'none' (the servers outside any folder) or the id of a folder.
  let { groups, cards, value, onselect }: { groups: Group[]; cards: ServerCard[]; value: string; onselect: (v: string) => void } = $props();

  const FKEY = 'linager.dashboard.folded';
  let folded = $state<Record<number, boolean>>(((): Record<number, boolean> => {
    try {
      const ids: unknown = JSON.parse(getPref(FKEY) || '[]');
      return Array.isArray(ids) ? Object.fromEntries(ids.filter((x): x is number => typeof x === 'number').map((x) => [x, true])) : {};
    } catch {
      return {};
    }
  })());
  function fold(id: number): void {
    folded[id] = !folded[id];
    setPref(FKEY, JSON.stringify(Object.keys(folded).filter((k) => folded[Number(k)]).map(Number)));
  }

  const known = $derived(new Set(groups.map((g) => g.id)));
  const loose = $derived(cards.filter((c) => c.group_id === null || !known.has(c.group_id)).length);
  const rows = $derived.by((): { node: FolderNode; n: number }[] => {
    const out: { node: FolderNode; n: number }[] = [];
    const walk = (nodes: FolderNode[]): void => {
      for (const node of nodes) {
        const ids = subtreeIds(groups, node.id);
        out.push({ node, n: cards.filter((c) => c.group_id !== null && ids.has(c.group_id)).length });
        if (!folded[node.id]) walk(node.children);
      }
    };
    // the administrator manages the folders and sees the empty ones too
    walk(buildTree(isAdmin() ? groups : foldersWith(groups, cards)));
    return out;
  });
</script>

<aside class="con-side dash-side" style:width="{side.w}px" aria-label={t('dash.side.title')}>
  <div class="con-head"><Icon name="folders" size={14} />{t('dash.side.title')}</div>
  <div class="con-list">
    <button class="con-srv" class:on={value === 'all'} type="button" onclick={() => onselect('all')}><Icon name="computer" size={14} /><span class="nm">{t('dash.side.all')}</span><em>{cards.length}</em></button>
    {#each rows as e (e.node.id)}
      <div class="con-fo" class:on={value === String(e.node.id)} style="--d:{e.node.depth}">
        {#if e.node.children.length > 0}<button class="cv" type="button" aria-label={t('dash.side.fold')} aria-expanded={!folded[e.node.id]} onclick={() => fold(e.node.id)}><Icon name={folded[e.node.id] ? 'chevron-right' : 'chevron-down'} size={13} /></button>{:else}<span class="cv"></span>{/if}
        <button class="nm" type="button" onclick={() => onselect(String(e.node.id))}><span>{e.node.name}</span><em>{e.n}</em></button>
      </div>
    {/each}
    {#if loose > 0}<button class="con-srv" class:on={value === 'none'} type="button" onclick={() => onselect('none')}><Icon name="folder" size={14} /><span class="nm">{t('dash.group.none')}</span><em>{loose}</em></button>{/if}
  </div>
  <SideGrip />
</aside>

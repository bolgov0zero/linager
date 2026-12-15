<script lang="ts">
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { foldCrumbs, type Crumb } from './path-crumbs';

  // The address row of a file panel, as in the Explorer of Windows: the arrows, the address (the root, the way after it) and the refresh,
  // and with one panel the search. The root is the computer or the server; in the left panel its arrow offers other places to show.
  // With little room the earlier steps of the way are folded under "…".
  let { root, crumbs, keep = 8, canBack, canForward, canUp, onback, onforward, onup, onopen, onrefresh, sources, query = '', onquery, searchName = '', dnd }: {
    root: { icon: string; label: string; path: string };
    /** The steps after the root. */
    crumbs: Crumb[];
    /** How many steps of the way stay in the line; the earlier ones are in the menu "…". */
    keep?: number;
    canBack: boolean;
    canForward: boolean;
    canUp: boolean;
    onback: () => void;
    onforward: () => void;
    onup: () => void;
    onopen: (path: string) => void;
    onrefresh: () => void;
    /** Other places the panel may show (this computer, a server): the arrow beside the root opens them. */
    sources?: { items: { id: string; label: string; icon: string; checked: boolean; header?: boolean; hint?: string }[]; onpick: (id: string) => void };
    /** The search box (one panel): its text, and the change of it. Without `onquery` there is no box. */
    query?: string;
    onquery?: (q: string) => void;
    searchName?: string;
    /** The steps of the way take what is dragged onto them (the folder under the pointer is `over`). */
    dnd?: { over: string; enter: (to: string, ev: DragEvent) => void; leave: (to: string) => void; drop: (to: string, ev: DragEvent) => void };
  } = $props();

  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  const fold = $derived(foldCrumbs(crumbs, keep));

  function below(e: MouseEvent, items: CtxItem[]): void {
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    menu = { x: r.left, y: r.bottom + 4, items };
  }
  const openSources = (e: MouseEvent): void => {
    if (sources) below(e, sources.items.map((s, i) => ({ key: s.id, label: s.label, icon: s.icon, selected: s.checked, disabled: s.header, separated: !!s.header && i > 0, hint: s.hint, onselect: () => sources.onpick(s.id) })));
  };
  const openHidden = (e: MouseEvent): void => below(e, fold.hidden.map((c) => ({ key: c.path, label: c.name, icon: 'folder', onselect: () => onopen(c.path) })));
</script>

{#snippet step(c: Crumb)}
  <button type="button" class="fa-c" class:over={dnd?.over === c.path} onclick={() => onopen(c.path)}
    ondragover={dnd ? (e) => dnd.enter(c.path, e) : undefined} ondragleave={dnd ? () => dnd.leave(c.path) : undefined} ondrop={dnd ? (e) => dnd.drop(c.path, e) : undefined}>{c.name}</button>
{/snippet}

<div class="fa">
  <button type="button" class="fa-nb" title={t('files.back')} aria-label={t('files.back')} disabled={!canBack} onclick={onback}><Icon name="arrow-left" size={16} /></button>
  <button type="button" class="fa-nb" title={t('files.forward')} aria-label={t('files.forward')} disabled={!canForward} onclick={onforward}><Icon name="arrow-right" size={16} /></button>
  <button type="button" class="fa-nb" title={t('files.up')} aria-label={t('files.up')} disabled={!canUp} onclick={onup}><Icon name="arrow-up" size={16} /></button>
  <div class="fa-addr">
    <button type="button" class="fa-c" class:over={dnd?.over === root.path} title={root.label} onclick={() => onopen(root.path)}
      ondragover={dnd ? (e) => dnd.enter(root.path, e) : undefined} ondragleave={dnd ? () => dnd.leave(root.path) : undefined} ondrop={dnd ? (e) => dnd.drop(root.path, e) : undefined}><Icon name={root.icon} size={14} /><span>{root.label}</span></button>
    {#if sources}<button type="button" class="fa-c fa-dd" title={t('files.address.source')} aria-label={t('files.address.source')} onclick={openSources}><Icon name="chevron-down" size={12} /></button>{/if}
    {#if fold.hidden.length > 0}
      <i class="fa-sep"><Icon name="chevron-right" size={13} /></i>
      <button type="button" class="fa-c fa-dd" title={t('files.address.hidden')} aria-label={t('files.address.hidden')} onclick={openHidden}><Icon name="ellipsis" size={14} /></button>
    {/if}
    {#each fold.shown as c (c.path)}<i class="fa-sep"><Icon name="chevron-right" size={13} /></i>{@render step(c)}{/each}
  </div>
  <button type="button" class="fa-nb" title={t('files.refresh')} aria-label={t('files.refresh')} onclick={onrefresh}><Icon name="refresh-cw" size={15} /></button>
  {#if onquery}
    <label class="fa-srch"><Icon name="search" size={14} /><input value={query} oninput={(e) => onquery(e.currentTarget.value)} placeholder={t('files.search.in', { name: searchName })} aria-label={t('files.search')} /></label>
  {/if}
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

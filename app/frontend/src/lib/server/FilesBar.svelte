<script lang="ts">
  import { tick } from 'svelte';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import type { ListView, PaneApi, PaneState } from './files-pane';
  import type { SortDir, SortKey } from './files-sort';

  // The bar of commands of the window of the files, as in the Explorer of Windows 11. It is common to both panels and works on the active
  // one; what that panel cannot do (the disk of this computer has no renaming, deleting, clipboard, upload, download) is shown disabled.
  let { api, pane, view, two, canTransfer, canMove, ontoggle, onview, oncopyto, onmoveto }: {
    api: PaneApi | null;
    pane: PaneState | null;
    view: ListView;
    two: boolean;
    /** The other panel has a folder to send files to. */
    canTransfer: boolean;
    /** What is chosen can be moved (copied, then deleted at the source): the active panel is a server. */
    canMove: boolean;
    ontoggle: () => void;
    onview: (v: ListView) => void;
    oncopyto: () => void;
    onmoveto: () => void;
  } = $props();

  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);

  // The bar takes the width of the window. It gives up what it can, step by step, until it fits: 0 all the words, 1 the words only on New, the
  // panels and the transfers, 2 icons alone, 3 sort, view and the transfers go into the menu "more" (and the search of two panels shrinks).
  let bar = $state<HTMLDivElement | null>(null);
  let level = $state(0);
  async function fit(): Promise<void> {
    const node = bar;
    if (!node) return;
    for (let l = 0; l <= 3; l++) {
      level = l;
      await tick();
      if (node.scrollWidth <= node.clientWidth + 1) break;
    }
  }
  $effect(() => {
    const node = bar;
    if (!node) return;
    void two; // the other set of buttons: measure again
    const ro = new ResizeObserver(() => void fit());
    ro.observe(node);
    void fit();
    return () => ro.disconnect();
  });
  const wordsA = $derived(!two && level === 0); // upload, download, sort, view
  const wordsB = $derived(level <= 1); // new, the panels, copy and move
  const folded = $derived(level >= 3); // sort, view and the transfers are in "more"
  const server = $derived(pane?.kind === 'server');
  const has = $derived((pane?.selected ?? 0) > 0);

  function below(e: MouseEvent, items: CtxItem[]): void {
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    menu = { x: r.left, y: r.bottom + 4, items };
  }
  const create = (e: MouseEvent): void =>
    below(e, [
      { key: 'dir', label: t('files.new.dir'), icon: 'folder', onselect: () => api?.createNew('dir') },
      { key: 'file', label: t('files.new.file'), icon: 'file-text', disabled: !server, onselect: () => api?.createNew('file') },
    ]);
  const KEYS: [SortKey, string][] = [['name', 'files.sort.name'], ['date', 'files.sort.date'], ['type', 'files.sort.type'], ['size', 'files.sort.size']];
  const sortItems = (): CtxItem[] => [
    ...KEYS.map(([k, label]): CtxItem => ({ key: k, label: t(label), selected: pane?.sortKey === k, onselect: () => api?.setSort(k, pane?.sortDir) })),
    ...([[1, 'files.sort.asc'], [-1, 'files.sort.desc']] as [SortDir, string][]).map(([d, label], i): CtxItem => ({ key: 'd' + d, label: t(label), selected: pane?.sortDir === d, separated: i === 0, onselect: () => api?.setSort(pane?.sortKey ?? 'name', d) })),
  ];
  const lookItems = (): CtxItem[] => (['details', 'list'] as ListView[]).map((v): CtxItem => ({ key: v, label: t('files.view.' + v), selected: view === v, onselect: () => onview(v) }));
  const sort = (e: MouseEvent): void => below(e, sortItems());
  const looks = (e: MouseEvent): void => below(e, lookItems());
  const more = (e: MouseEvent): void =>
    below(e, [
      ...(folded
        ? [
            { key: 'sort', icon: 'arrow-left-right', label: t('files.bar.sort'), children: sortItems() },
            { key: 'view', icon: 'rows-3', label: t('files.bar.view'), children: lookItems() },
            ...(two
              ? [
                  { key: 'copyto', icon: 'copy', label: t('files.bar.toOtherTitle'), disabled: !has || !canTransfer, onselect: oncopyto },
                  { key: 'moveto', icon: 'folder-input', label: t('files.bar.moveOther'), disabled: !has || !canTransfer || !canMove, onselect: onmoveto },
                ]
              : []),
          ]
        : []),
      { key: 'props', label: t('files.menu.props'), icon: 'info', disabled: !server, separated: folded, onselect: () => api?.showProps() },
    ]);
</script>

<div class="fcb" role="toolbar" aria-label={t('files.menu')} bind:this={bar}>
  <button type="button" class="fcb-b" class:fcb-i={!wordsB} title={t('files.bar.new')} aria-label={t('files.bar.new')} disabled={!pane?.canCreate} onclick={create}><Icon name="plus" size={15} />{#if wordsB}{t('files.bar.new')}<Icon name="chevron-down" size={12} />{/if}</button>
  <span class="fcb-sep"></span>
  <button type="button" class="fcb-b fcb-i" title={t('files.menu.cut')} aria-label={t('files.menu.cut')} disabled={!server || !has} onclick={() => api?.cutChosen()}><Icon name="scissors" size={16} /></button>
  <button type="button" class="fcb-b fcb-i" title={t('files.menu.copy')} aria-label={t('files.menu.copy')} disabled={!server || !has} onclick={() => api?.copyChosen()}><Icon name="copy" size={16} /></button>
  <button type="button" class="fcb-b fcb-i" title={t('files.menu.paste')} aria-label={t('files.menu.paste')} disabled={!server || !pane?.canPaste} onclick={() => api?.pasteHere()}><Icon name="clipboard-paste" size={16} /></button>
  <button type="button" class="fcb-b fcb-i" title={t('files.menu.rename')} aria-label={t('files.menu.rename')} disabled={!server || pane?.selected !== 1} onclick={() => api?.renameChosen()}><Icon name="pencil" size={16} /></button>
  <button type="button" class="fcb-b fcb-i fcb-danger" title={t('files.delete')} aria-label={t('files.delete')} disabled={!server || !has} onclick={() => api?.removeChosen()}><Icon name="trash-2" size={16} /></button>
  <span class="fcb-sep"></span>
  {#if two && !folded}
    <button type="button" class="fcb-b" class:fcb-i={!wordsB} title={t('files.bar.toOtherTitle')} aria-label={t('files.bar.toOtherTitle')} disabled={!has || !canTransfer} onclick={oncopyto}><Icon name="copy" size={15} />{#if wordsB}{t('files.menu.copy')}{/if}</button>
    <button type="button" class="fcb-b" class:fcb-i={!wordsB} title={t('files.bar.moveTitle')} aria-label={t('files.bar.moveTitle')} disabled={!has || !canTransfer || !canMove} onclick={onmoveto}><Icon name="folder-input" size={15} />{#if wordsB}{t('files.bar.move')}{/if}</button>
    <span class="fcb-sep"></span>
  {/if}
  <button type="button" class="fcb-b" class:fcb-i={!wordsA} title={t('files.upload')} aria-label={t('files.upload')} disabled={!server || !pane?.canCreate} onclick={() => api?.chooseFiles()}><Icon name="upload" size={15} />{#if wordsA}{t('files.upload')}{/if}</button>
  <button type="button" class="fcb-b" class:fcb-i={!wordsA} title={t('files.download')} aria-label={t('files.download')} disabled={!server || !has} onclick={() => api?.downloadChosen()}><Icon name="download" size={15} />{#if wordsA}{t('files.download')}{/if}</button>
  {#if !folded}
    <span class="fcb-sep"></span>
    <button type="button" class="fcb-b" class:fcb-i={!wordsA} title={t('files.bar.sort')} aria-label={t('files.bar.sort')} onclick={sort}><span class="fcb-turn"><Icon name="arrow-left-right" size={15} /></span>{#if wordsA}{t('files.bar.sort')}<Icon name="chevron-down" size={12} />{/if}</button>
    <button type="button" class="fcb-b" class:fcb-i={!wordsA} title={t('files.bar.view')} aria-label={t('files.bar.view')} onclick={looks}><Icon name="rows-3" size={15} />{#if wordsA}{t('files.bar.view')}<Icon name="chevron-down" size={12} />{/if}</button>
  {/if}
  <button type="button" class="fcb-b fcb-i" title={t('files.bar.more')} aria-label={t('files.bar.more')} onclick={more}><Icon name="ellipsis" size={16} /></button>
  <span class="fcb-grow"></span>
  {#if two}
    <label class="fa-srch fcb-srch"><Icon name="search" size={14} /><input value={pane?.query ?? ''} oninput={(e) => api?.setQuery(e.currentTarget.value)} placeholder={t('files.search')} aria-label={t('files.search')} /></label>
    <span class="fcb-sep"></span>
  {/if}
  <button type="button" class="fcb-b" class:fcb-i={!wordsB} class:on={two} aria-pressed={two} title={two ? t('files.dual.off') : t('files.dual.on')} aria-label={two ? t('files.dual.off') : t('files.dual.on')} onclick={ontoggle}><Icon name="columns-2" size={15} />{#if wordsB}{two ? t('files.dual.off') : t('files.dual.on')}{/if}</button>
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

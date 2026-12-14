<script lang="ts">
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
  const sort = (e: MouseEvent): void =>
    below(e, [
      ...KEYS.map(([k, label]): CtxItem => ({ key: k, label: t(label), selected: pane?.sortKey === k, onselect: () => api?.setSort(k, pane?.sortDir) })),
      ...([[1, 'files.sort.asc'], [-1, 'files.sort.desc']] as [SortDir, string][]).map(([d, label], i): CtxItem => ({ key: 'd' + d, label: t(label), selected: pane?.sortDir === d, separated: i === 0, onselect: () => api?.setSort(pane?.sortKey ?? 'name', d) })),
    ]);
  const looks = (e: MouseEvent): void =>
    below(e, (['details', 'list'] as ListView[]).map((v): CtxItem => ({ key: v, label: t('files.view.' + v), selected: view === v, onselect: () => onview(v) })));
  const more = (e: MouseEvent): void => below(e, [{ key: 'props', label: t('files.menu.props'), icon: 'info', disabled: !server, onselect: () => api?.showProps() }]);
</script>

<div class="fcb" role="toolbar" aria-label={t('files.menu')}>
  <button type="button" class="fcb-b" disabled={!pane?.canCreate} onclick={create}><Icon name="plus" size={15} />{t('files.bar.new')}<Icon name="chevron-down" size={12} /></button>
  <span class="fcb-sep"></span>
  <button type="button" class="fcb-b fcb-i" title={t('files.menu.cut')} aria-label={t('files.menu.cut')} disabled={!server || !has} onclick={() => api?.cutChosen()}><Icon name="scissors" size={16} /></button>
  <button type="button" class="fcb-b fcb-i" title={t('files.menu.copy')} aria-label={t('files.menu.copy')} disabled={!server || !has} onclick={() => api?.copyChosen()}><Icon name="copy" size={16} /></button>
  <button type="button" class="fcb-b fcb-i" title={t('files.menu.paste')} aria-label={t('files.menu.paste')} disabled={!server || !pane?.canPaste} onclick={() => api?.pasteHere()}><Icon name="clipboard-paste" size={16} /></button>
  <button type="button" class="fcb-b fcb-i" title={t('files.menu.rename')} aria-label={t('files.menu.rename')} disabled={!server || pane?.selected !== 1} onclick={() => api?.renameChosen()}><Icon name="pencil" size={16} /></button>
  <button type="button" class="fcb-b fcb-i fcb-danger" title={t('files.delete')} aria-label={t('files.delete')} disabled={!server || !has} onclick={() => api?.removeChosen()}><Icon name="trash-2" size={16} /></button>
  <span class="fcb-sep"></span>
  {#if two}
    <button type="button" class="fcb-b" title={t('files.bar.toOtherTitle')} disabled={!has || !canTransfer} onclick={oncopyto}><Icon name="copy" size={15} />{t('files.menu.copy')}</button>
    <button type="button" class="fcb-b" title={t('files.bar.moveTitle')} disabled={!has || !canTransfer || !canMove} onclick={onmoveto}><Icon name="folder-input" size={15} />{t('files.bar.move')}</button>
    <span class="fcb-sep"></span>
  {/if}
  <button type="button" class="fcb-b" class:fcb-i={two} title={t('files.upload')} aria-label={t('files.upload')} disabled={!server || !pane?.canCreate} onclick={() => api?.chooseFiles()}><Icon name="upload" size={15} />{#if !two}{t('files.upload')}{/if}</button>
  <button type="button" class="fcb-b" class:fcb-i={two} title={t('files.download')} aria-label={t('files.download')} disabled={!server || !has} onclick={() => api?.downloadChosen()}><Icon name="download" size={15} />{#if !two}{t('files.download')}{/if}</button>
  <span class="fcb-sep"></span>
  <button type="button" class="fcb-b" class:fcb-i={two} title={t('files.bar.sort')} aria-label={t('files.bar.sort')} onclick={sort}><span class="fcb-turn"><Icon name="arrow-left-right" size={15} /></span>{#if !two}{t('files.bar.sort')}<Icon name="chevron-down" size={12} />{/if}</button>
  <button type="button" class="fcb-b" class:fcb-i={two} title={t('files.bar.view')} aria-label={t('files.bar.view')} onclick={looks}><Icon name="rows-3" size={15} />{#if !two}{t('files.bar.view')}<Icon name="chevron-down" size={12} />{/if}</button>
  <button type="button" class="fcb-b fcb-i" title={t('files.bar.more')} aria-label={t('files.bar.more')} onclick={more}><Icon name="ellipsis" size={16} /></button>
  <span class="fcb-grow"></span>
  {#if two}
    <label class="fa-srch fcb-srch"><Icon name="search" size={14} /><input value={pane?.query ?? ''} oninput={(e) => api?.setQuery(e.currentTarget.value)} placeholder={t('files.search')} aria-label={t('files.search')} /></label>
    <span class="fcb-sep"></span>
  {/if}
  <button type="button" class="fcb-b" class:on={two} aria-pressed={two} onclick={ontoggle}><Icon name="columns-2" size={15} />{two ? t('files.dual.off') : t('files.dual.on')}</button>
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

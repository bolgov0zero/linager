<script lang="ts">
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';

  // The bar of the chosen devices, at the bottom of the list: the island and the flat buttons of the one bar of the
  // application (ModeBar, docs/design/pane-bar).
  let { count, note = '', onmigrate, onfolder, ondelete, onclear }: {
    count: number;
    /** Why an action is off, in words. */
    note?: string;
    /** Left out when the action cannot be offered at all. */
    onmigrate?: () => void;
    onfolder?: () => void;
    ondelete?: () => void;
    onclear: () => void;
  } = $props();
</script>

<div class="fb selbar" role="toolbar" aria-label={t('sel.count', { n: count })}>
  <div class="mbar">
    <span class="mb-l"><span class="mb-st"><b>{t('sel.count', { n: count })}</b>{#if note}<span class="dim">{note}</span>{/if}</span></span>
    <span class="mb-r">
      <span class="mb-c">
        {#if onmigrate}<button class="btn sm icon" type="button" title={t('mig.name')} aria-label={t('mig.name')} onclick={onmigrate}><Icon name="arrow-left-right" size={15} /></button>{/if}
        {#if onfolder}<button class="btn sm icon" type="button" title={t('dash.menu.folder')} aria-label={t('dash.menu.folder')} onclick={onfolder}><Icon name="folder-input" size={15} /></button>{/if}
      </span>
      {#if ondelete}<i class="mb-sep"></i><span class="mb-c"><button class="btn sm icon dng" type="button" title={t('sel.delete')} aria-label={t('sel.delete')} onclick={ondelete}><Icon name="trash-2" size={15} /></button></span>{/if}
      <i class="mb-sep"></i>
      <span class="mb-c"><button class="btn sm icon" type="button" title={t('sel.clear')} aria-label={t('sel.clear')} onclick={onclear}><Icon name="x" size={15} /></button></span>
    </span>
  </div>
</div>

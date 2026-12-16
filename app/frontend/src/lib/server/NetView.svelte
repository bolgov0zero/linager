<script lang="ts">
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import type { NetFact, NetRow } from './net-view';

  // The passport of the main connection (address, gateway, DNS, mode) and the table of the other interfaces.
  let { main, facts, rows, lastLabel, onopen, onedit, onrefresh, editDisabled = false }: {
    main: NetRow | null;
    facts: NetFact[];
    rows: NetRow[];
    lastLabel: string;
    onopen: (key: string) => void;
    /** Changes the main interface; absent when it cannot be changed. */
    onedit?: () => void;
    /** Reads the network again, for a page that does not do it by itself (Windows). */
    onrefresh?: () => void;
    editDisabled?: boolean;
  } = $props();
</script>

{#snippet stateOf(up: boolean)}
  <span class="state"><span class="dot" class:off={!up}></span>{up ? t('net.up') : t('net.down')}</span>
{/snippet}

{#if main}
  <section class="passport" aria-label={t('net.main')}>
    <div class="pp-head">
      <span class="pp-os"><Icon name="network" size={20} /></span>
      <span class="two-l"><h3>{main.address || '—'}</h3><small>{[main.name, main.desc].filter(Boolean).join(' · ')}{#if main.mark} <span class="badge b-info mini">{main.mark}</span>{/if}</small></span>
      <span class="grow"></span>
      {@render stateOf(main.up)}
      <button class="btn sm ghost" type="button" onclick={() => onopen(main.key)}><Icon name="info" size={14} />{t('net.details')}</button>
      {#if onedit}<button class="btn sm" type="button" disabled={editDisabled} onclick={onedit}><Icon name="pencil" size={14} />{t('net.edit')}</button>{/if}
      {#if onrefresh}<button class="btn flat sm icon" type="button" title={t('sp.refresh')} aria-label={t('sp.refresh')} onclick={onrefresh}><Icon name="refresh-cw" size={14} /></button>{/if}
    </div>
    <div class="pp-facts">
      {#each facts as f (f.label)}
        <div><Icon name={f.icon} size={16} /><span class="pp-f"><small>{f.label}</small><span class="pp-lines mono">{#each f.lines as l, i (i)}<span>{l}</span>{/each}</span>{#if f.sub}<small>{f.sub}</small>{/if}
          {#if f.onedit}<button class="btn sm ghost" type="button" disabled={editDisabled} onclick={f.onedit}><Icon name="pencil" size={13} />{t('net.edit')}</button>{/if}</span></div>
      {/each}
    </div>
  </section>
{/if}

{#if rows.length}
  <div class="panel flush"><table class="tbl rows tall">
    <thead><tr><th>{t('net.dev')}</th><th style="width:130px">{t('net.col.state')}</th><th style="width:220px">{t('net.row.ipv4')}</th><th style="width:120px">{t('net.row.mode')}</th><th style="width:190px">{lastLabel}</th><th style="width:40px"></th></tr></thead>
    <tbody>
      {#each rows as r (r.key)}
        <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
        <tr data-row class:off={!r.up} tabindex="0" onclick={() => onopen(r.key)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), onopen(r.key))}>
          <td><span class="two-l"><span><b class="mono">{r.name}</b>{#if r.mark}<span class="badge b-info mini">{r.mark}</span>{/if}</span><small>{r.desc}</small></span></td>
          <td>{@render stateOf(r.up)}</td>
          <td class="mono" title={r.address}>{r.address || '—'}</td>
          <td class="dim">{r.mode}</td>
          <td class="mono dim">{r.last}</td>
          <td class="end go"><Icon name="chevron-right" size={14} /></td>
        </tr>
      {/each}
    </tbody>
  </table></div>
{/if}

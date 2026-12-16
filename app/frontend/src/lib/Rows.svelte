<script lang="ts">
  import Icon from './Icon.svelte';
  import { canAssistantFor, hasModuleFor } from './me.svelte';
  import { t } from './i18n.svelte';
  import TagBadges from './TagBadges.svelte';
  import { openServer } from './route.svelte';
  import type { ServerCard } from './api';
  import type { DashSection } from './folders';
  import { assistantOffered, CHIP_ICON, chipsOf, fmtAgo, fmtUptime, levelOf, meter, rdpOffered, shortOs, type AgentFlag, type Chip } from './status';
  import OsIcon from './OsIcon.svelte';

  let { sections, now, agents = {}, picked = new Set(), moveOf, onmenu, onpick, onopen, onfold, onfoldmenu }: {
    sections: DashSection[];
    now: number;
    agents?: Record<string, AgentFlag>;
    /** The chosen devices. */
    picked?: ReadonlySet<string>;
    moveOf?: (id: string) => { tone: 'info' | 'crit'; text: string; title: string } | null;
    onmenu?: (e: MouseEvent, c: ServerCard) => void;
    onpick?: (e: MouseEvent, c: ServerCard) => void;
    onopen: (c: ServerCard, kind: 'terminal' | 'rdp' | 'asst') => void;
    onfold: (e: MouseEvent, key: string) => void;
    onfoldmenu?: (e: MouseEvent, key: string) => void;
  } = $props();
  // the column "Status" shows the same chips as the footer of the compact card (an icon and a number); the list has the room for all of them
  const chipTitle = (x: Chip): string => t(`tag.${x.id}`, { n: x.n ?? 0 });
  const units = $derived({ d: t('unit.d'), h: t('unit.h'), min: t('unit.min') });

  // no sorting: the devices stand by name inside their folder, and the folders in their own order
  const COLS: { cls: string; label: () => string }[] = [
    { cls: 'c-name', label: () => t('rows.server') }, { cls: 'c-ip', label: () => 'IP' }, { cls: 'c-os', label: () => t('rows.system') },
    { cls: 'c-m', label: () => t('card.cpu') }, { cls: 'c-m', label: () => t('card.ram') }, { cls: 'c-m', label: () => t('card.disk') },
    { cls: 'c-state', label: () => t('rows.state') }, { cls: 'c-up', label: () => 'Uptime' },
  ];
</script>

<table class="tbl dlist">
  <thead><tr>
    {#each COLS as c, i (i)}<th class={c.cls}>{c.label()}</th>{/each}
    <th class="c-acts"></th>
  </tr></thead>
  <tbody>
    {#each sections as sec (sec.key)}
      {#if sec.server}
        <tr class="dl-fold dl-srv">
          <td colspan={COLS.length + 1}>
            <button type="button" aria-expanded={!sec.server.closed} onclick={(e) => onfold(e, sec.key)}><Icon name={sec.server.closed ? 'chevron-right' : 'chevron-down'} size={13} /><Icon name="server" size={14} /><span>{sec.server.title}</span><em>{sec.server.count}</em></button>
          </td>
        </tr>
      {:else if sec.folder}
        <tr class="dl-fold">
          <td colspan={COLS.length + 1} style="--d:{sec.folder.depth}">
            <button type="button" aria-expanded={!sec.folder.closed} onclick={(e) => onfold(e, sec.key)} oncontextmenu={(e) => onfoldmenu?.(e, sec.key)}><Icon name={sec.folder.closed ? 'chevron-right' : 'chevron-down'} size={13} /><Icon name="folder" size={14} /><span>{sec.folder.name}</span><em>{sec.folder.count}</em></button>
          </td>
        </tr>
      {/if}
      {#each sec.cards as c (c.id)}
        {@const sidOf = (c as { sid?: string }).sid}
        {@const lv = levelOf(c)}
        {@const s = c.sample}
        <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
        {@const move = moveOf?.(c.id)}
        <tr class="st-{lv}" class:sel={picked.has(c.id)} aria-selected={picked.has(c.id)} oncontextmenu={(e) => onmenu?.(e, c)} onclick={(e) => !(e.target as Element).closest('button') && (onpick ? onpick(e, c) : openServer(c.id))}>
        <td class="c-name">
          <span class="dl-who" style="--d:{sec.indent}">
            <span class="dot {lv}"></span><b>{c.name}</b>
            <span class="dl-bdg">
              <OsIcon os={c.os} />
              <TagBadges tags={c.tag_items ?? []} max={4} />
            </span>
          </span>
        </td>
        <td class="c-ip mono">{c.address}</td>
        <td class="c-os" title={c.os}>{shortOs(c.os)}</td>
        {#each [s?.cpu, s?.mem_pct, s?.disk_pct] as v, i (i)}
          <td class="c-m">
            {#if c.online && v !== undefined}
              <span class="m lv-{meter(v)}"><span class="bar"><i style="width:{Math.min(100, v)}%"></i></span><b>{Math.round(v)}%</b></span>
            {:else}<span class="dim">—</span>{/if}
          </td>
        {/each}
        <td class="c-state"><span class="mchips">{#if move}<span class="mchip t-{move.tone} txt" title={move.title}><Icon name="arrow-left-right" size={11} />{move.text}</span>{/if}{#each chipsOf(c, agents[c.id] ?? null) as x (x.id)}<span class="mchip t-{x.tone}" class:txt={x.id === 'offline'} title={chipTitle(x)}>{#if CHIP_ICON[x.id]}<Icon name={CHIP_ICON[x.id]} size={11} />{/if}{#if x.id === 'offline'}{t('tag.s.offline')}{:else if x.n}{x.n}{/if}</span>{:else}<span class="mchip t-ok txt">{t('tag.clean')}</span>{/each}</span></td>
        <td class="c-up mono dim">{c.online ? (s ? fmtUptime(s.uptime, units) : '—') : fmtAgo(c.last_seen_at, now, units)}</td>
        <!-- a column of places in one order: a server without the desktop or the Assistant leaves its place empty -->
        <td class="c-acts"><span class="dl-btns">
          {#if hasModuleFor(sidOf, 'terminal')}<button class="btn icon sm" type="button" title={t('card.terminal')} disabled={!c.online} onclick={() => onopen(c, 'terminal')}><Icon name="terminal" size={14} /></button>{/if}
          {#if hasModuleFor(sidOf, 'desktop')}
            {#if rdpOffered(c)}<button class="btn icon sm" type="button" title={t('card.rdp')} disabled={!c.online} onclick={() => onopen(c, 'rdp')}><Icon name="monitor" size={14} /></button>{:else}<span></span>{/if}
          {/if}
          {#if canAssistantFor(sidOf)}
            {#if assistantOffered(c.os, c.sample)}<button class="btn icon sm" type="button" title={t('card.asst')} disabled={!c.online} onclick={() => onopen(c, 'asst')}><Icon name="life-buoy" size={14} /></button>{:else}<span></span>{/if}
          {/if}
        </span></td>
        </tr>
      {/each}
    {/each}
  </tbody>
</table>

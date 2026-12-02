<script lang="ts">
  import Icon from './Icon.svelte';
  import { canAssistant, hasModule } from './me.svelte';
  import { t } from './i18n.svelte';
  import { getPref, setPref } from './prefs';
  import TagBadges from './TagBadges.svelte';
  import EditBar from './EditBar.svelte';
  import { openServer } from './route.svelte';
  import type { ServerCard } from './api';
  import type { RowEdit } from './dash-edit';
  import { assistantOffered, CHIP_ICON, chipsOf, fmtAgo, fmtUptime, isWindows, levelOf, meter, rdpOffered, shortOs, tagsOf, type AgentFlag, type Chip } from './status';

  let { cards, now, edit = null, agents = {}, onmenu, onopen }: { cards: ServerCard[]; now: number; edit?: RowEdit | null; agents?: Record<string, AgentFlag>; onmenu?: (e: MouseEvent, c: ServerCard) => void; onopen: (c: ServerCard, kind: 'terminal' | 'rdp' | 'asst') => void } = $props();
  // the column "Status" shows the same chips as the footer of the compact card (an icon and a number); the list has the room for all of them
  const chipTitle = (x: Chip): string => t(`tag.${x.id}`, { n: x.n ?? 0 });
  const units = $derived({ d: t('unit.d'), h: t('unit.h'), min: t('unit.min') });

  // a click on a header sorts by the column, a second one reverses, a third one returns to the order of the server
  type Key = 'name' | 'ip' | 'os' | 'cpu' | 'mem' | 'disk' | 'state' | 'uptime';
  const SKEY = 'linager.rows.sort';
  let sort = $state<{ key: Key | ''; dir: 1 | -1 }>(((): { key: Key | ''; dir: 1 | -1 } => {
    try {
      const v = JSON.parse(getPref(SKEY) ?? 'null') as { key: Key; dir: 1 | -1 } | null;
      if (v && typeof v.key === 'string') return v;
    } catch {
      // no storage
    }
    return { key: '', dir: 1 };
  })());

  function setSort(k: Key): void {
    sort = sort.key !== k ? { key: k, dir: 1 } : sort.dir === 1 ? { key: k, dir: -1 } : { key: '', dir: 1 };
    setPref(SKEY, JSON.stringify(sort));
  }

  /** What the column "Status" shows decides the order: the more and the worse tags, the nearer to the top (ascending); a server that is offline goes last. */
  function stateRank(c: ServerCard): number {
    if (!c.online) return 1;
    let r = 0;
    for (const tag of tagsOf(c, agents[c.id] ?? null)) {
      r -= (tag.tone === 'crit' ? 1_000_000 : tag.tone === 'warn' ? 10_000 : tag.tone === 'mute' ? 100 : 0) + Math.min(tag.n ?? 0, 99);
    }
    return r;
  }
  const ipNum = (a: string): number => a.split('.').reduce((n, p) => n * 256 + (Number(p) || 0), 0);
  /** The value of a column; an absent number (offline) sorts as the lowest. */
  function val(c: ServerCard, k: Key): number | string {
    const s = c.sample;
    switch (k) {
      case 'name': return c.name.toLowerCase();
      case 'ip': return /^\d+\.\d+\.\d+\.\d+$/.test(c.address) ? ipNum(c.address) : c.address;
      case 'os': return c.os.toLowerCase();
      case 'cpu': return c.online && s ? s.cpu : -1;
      case 'mem': return c.online && s ? s.mem_pct : -1;
      case 'disk': return c.online && s ? s.disk_pct : -1;
      case 'state': return stateRank(c);
      case 'uptime': return c.online && s ? s.uptime : -1;
    }
  }
  const sorted = $derived.by(() => {
    const k = sort.key;
    if (!k || edit) return cards;
    return cards.slice().sort((a, b) => {
      const x = val(a, k), y = val(b, k);
      const r = typeof x === 'number' && typeof y === 'number' ? x - y : String(x).localeCompare(String(y), undefined, { numeric: true });
      return r * sort.dir || a.name.localeCompare(b.name);
    });
  });
  const COLS: { k: Key; cls: string; label: () => string }[] = [
    { k: 'name', cls: 'c-name', label: () => t('rows.server') }, { k: 'ip', cls: 'c-ip', label: () => 'IP' }, { k: 'os', cls: 'c-os', label: () => t('rows.system') },
    { k: 'cpu', cls: 'c-m', label: () => t('card.cpu') }, { k: 'mem', cls: 'c-m', label: () => t('card.ram') }, { k: 'disk', cls: 'c-m', label: () => t('card.disk') },
    { k: 'state', cls: 'c-state', label: () => t('rows.state') }, { k: 'uptime', cls: 'c-up', label: () => 'Uptime' },
  ];
</script>

<table class="tbl dlist" class:editing={!!edit}>
  <thead><tr>
    {#each COLS as c (c.k)}
      <th class="sortable {c.cls}" aria-sort={sort.key === c.k ? (sort.dir === 1 ? 'ascending' : 'descending') : 'none'}>
        <button type="button" onclick={() => setSort(c.k)}>{c.label()}{#if sort.key === c.k}<Icon name={sort.dir === 1 ? 'arrow-up' : 'arrow-down'} size={12} />{/if}</button>
      </th>
    {/each}
    <th class="c-acts"></th>{#if edit}<th></th>{/if}
  </tr></thead>
  <tbody>
    {#each sorted as c, i (c.id)}
      {@const lv = levelOf(c)}
      {@const s = c.sample}
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
      <tr class="st-{lv}" class:over={edit && edit.overId() === c.id && edit.dragId() !== c.id} class:dragging={edit && edit.dragId() === c.id} draggable={!!edit}
        ondragstart={(e) => edit?.dragStart(e, c.id)} ondragover={(e) => edit?.dragOver(e, c.id)} ondrop={(e) => edit?.drop(e, c.id)} ondragend={() => edit?.dragEnd()}
        oncontextmenu={(e) => onmenu?.(e, c)}
        onclick={(e) => !edit && !(e.target as Element).closest('button') && openServer(c.id)}>
        <td class="c-name">
          <span class="dl-who">
            <span class="dot {lv}"></span><b>{c.name}</b>
            <span class="dl-bdg">
              <span class="os" class:os-windows={isWindows(c.os)} title={isWindows(c.os) ? 'Windows' : 'Linux'}>{isWindows(c.os) ? 'W' : 'L'}</span>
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
        <td class="c-state"><span class="mchips">{#each chipsOf(c, agents[c.id] ?? null) as x (x.id)}<span class="mchip t-{x.tone}" class:txt={x.id === 'offline'} title={chipTitle(x)}>{#if CHIP_ICON[x.id]}<Icon name={CHIP_ICON[x.id]} size={11} />{/if}{#if x.id === 'offline'}{t('tag.s.offline')}{:else if x.n}{x.n}{/if}</span>{:else}<span class="mchip t-ok txt">{t('tag.clean')}</span>{/each}</span></td>
        <td class="c-up mono dim">{c.online ? (s ? fmtUptime(s.uptime, units) : '—') : fmtAgo(c.last_seen_at, now, units)}</td>
        <!-- a column of places in one order: a server without the desktop or the Assistant leaves its place empty -->
        <td class="c-acts"><span class="dl-btns">
          {#if hasModule('terminal')}<button class="btn icon sm" type="button" title={t('card.terminal')} disabled={!c.online} onclick={() => onopen(c, 'terminal')}><Icon name="terminal" size={14} /></button>{/if}
          {#if hasModule('desktop')}
            {#if rdpOffered(c)}<button class="btn icon sm" type="button" title={t('card.rdp')} disabled={!c.online} onclick={() => onopen(c, 'rdp')}><Icon name="monitor" size={14} /></button>{:else}<span></span>{/if}
          {/if}
          {#if canAssistant()}
            {#if assistantOffered(c.os, c.sample)}<button class="btn icon sm" type="button" title={t('card.asst')} disabled={!c.online} onclick={() => onopen(c, 'asst')}><Icon name="life-buoy" size={14} /></button>{:else}<span></span>{/if}
          {/if}
        </span></td>
        {#if edit}<td class="editcell"><EditBar card={c} index={i} count={sorted.length} groups={edit.groups} onmove={(d) => edit.move(c.id, d)} ongroup={(v) => edit.group(c.id, v)} onremove={() => edit.remove(c.id)} ondelete={() => edit.del(c.id)} /></td>{/if}
      </tr>
    {/each}
  </tbody>
</table>

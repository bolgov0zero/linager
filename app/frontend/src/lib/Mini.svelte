<script lang="ts">
  import Icon from './Icon.svelte';
  import { canAssistantFor, hasModuleFor } from './me.svelte';
  import { t } from './i18n.svelte';
  import { openServer } from './route.svelte';
  import type { ServerCard } from './api';
  import TagBadges from './TagBadges.svelte';
  import { assistantOffered, CHIP_ICON, chipsOf, levelOf, meter, rdpOffered, visibleChips, worstTone, type AgentFlag, type Chip } from './status';
  import OsIcon from './OsIcon.svelte';

  let { card, agent = null, move = null, onpick, onopen }: {
    card: ServerCard & { sid?: string };
    agent?: AgentFlag;
    /** The mark of a device that is moving to another server. */
    move?: { tone: 'info' | 'crit'; text: string; title: string } | null;
    /** A click on the card: it opens the device, or chooses it (the page decides). */
    onpick?: (e: MouseEvent, c: ServerCard) => void;
    onopen: (c: ServerCard, kind: 'terminal' | 'rdp' | 'asst') => void;
  } = $props();
  /** The Linager server of the device (several are open): its rights are the ones that count for the buttons. */
  // svelte-ignore state_referenced_locally
  const sidOf = card.sid;

  const level = $derived(levelOf(card));
  const s = $derived(card.sample);
  const cols = $derived(
    card.online && s
      ? [
          { l: t('card.cpu'), v: Math.round(s.cpu) },
          { l: t('card.ram'), v: Math.round(s.mem_pct) },
          { l: t('card.disk'), v: Math.round(s.disk_pct) },
        ]
      : [
          { l: t('card.cpu'), v: -1 },
          { l: t('card.ram'), v: -1 },
          { l: t('card.disk'), v: -1 },
        ],
  );
  // What needs a look as small chips (failures, a reboot, updates, Docker images, the agent), "OK" when there is nothing. Three places
  // fit next to the buttons: with more than three chips two stay and the rest fold into "+N" (the tooltip lists them).
  const chips = $derived.by(() => {
    const all = chipsOf(card, agent);
    return visibleChips(all, all.length > 3 ? 2 : 3);
  });
  // a ring of 40 px: the length of its circle, of which the load takes its share
  const RING = 2 * Math.PI * 18;
  const chipTitle = (x: Chip): string => t(`tag.${x.id}`, { n: x.n ?? 0 });
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<article class="card mini st-{level}" onclick={(e) => !(e.target as Element).closest('button') && (onpick ? onpick(e, card) : openServer(card.id))}>
  <div class="mini-id">
    <header class="mini-t">
      <span class="dot {level}"></span>
      <h3 title={card.name}>{card.name}</h3>
    </header>
    <div class="mini-l">
      <span class="mini-bdg">
        <OsIcon os={card.os} />
        <TagBadges tags={card.tag_items ?? []} max={3} />
      </span>
      <span class="mini-ip mono" title={card.address}>{card.address}</span>
    </div>
    <div class="mini-l">
      <div class="mchips">
        {#if move}<span class="mchip t-{move.tone} txt" title={move.title}><Icon name="arrow-left-right" size={11} />{move.text}</span>{/if}
        {#each chips.shown as x (x.id)}
          <span class="mchip t-{x.tone}" class:txt={x.id === 'offline'} title={chipTitle(x)}>{#if CHIP_ICON[x.id]}<Icon name={CHIP_ICON[x.id]} size={11} />{/if}{#if x.id === 'offline'}{t('tag.s.offline')}{:else if x.n}{x.n}{/if}</span>
        {:else}
          <span class="mchip t-ok txt">{t('tag.clean')}</span>
        {/each}
        {#if chips.rest.length > 0}<span class="mchip t-{worstTone(chips.rest)} more" title={chips.rest.map(chipTitle).join('; ')}>+{chips.rest.length}</span>{/if}
      </div>
      <div class="acts">
        {#if hasModuleFor(sidOf, 'terminal')}      <button class="btn icon xs" type="button" title={t('card.terminal')} disabled={!card.online} onclick={() => onopen(card, 'terminal')}><Icon name="terminal" size={14} /></button>{/if}
        {#if hasModuleFor(sidOf, 'desktop') && rdpOffered(card)}<button class="btn icon xs" type="button" title={t('card.rdp')} disabled={!card.online} onclick={() => onopen(card, 'rdp')}><Icon name="monitor" size={14} /></button>{/if}
        {#if canAssistantFor(sidOf) && assistantOffered(card.os, card.sample)}<button class="btn icon xs" type="button" title={t('card.asst')} disabled={!card.online} onclick={() => onopen(card, 'asst')}><Icon name="life-buoy" size={14} /></button>{/if}
      </div>
    </div>
  </div>
  <div class="mini-rings">
    {#each cols as c (c.l)}
      <div class="mini-ring {c.v < 0 ? '' : `lv-${meter(c.v)}`}">
        <span class="mini-rg">
          <svg width="40" height="40" viewBox="0 0 40 40" aria-hidden="true">
            <circle class="tr" cx="20" cy="20" r="18" />
            {#if c.v > 0}<circle class="fl" cx="20" cy="20" r="18" stroke-dasharray="{(RING * Math.min(100, c.v)) / 100} {RING}" />{/if}
          </svg>
          <b>{c.v < 0 ? '—' : c.v}</b>
        </span>
        <small>{c.l}</small>
      </div>
    {/each}
  </div>
</article>

<script module lang="ts">
  export interface CtxItem {
    key: string;
    label: string;
    icon?: string;
    disabled?: boolean;
    danger?: boolean;
    separated?: boolean;
    /** A choice that is in force: the row is highlighted (no tick); for a toggle or one of several modes. Leave it out for a plain action. */
    selected?: boolean;
    /** A short note at the end of the row (a shortcut), in grey. */
    hint?: string;
    /** A number at the start of the row (the number of a session), in grey. */
    lead?: string;
    /** A second line under the label, in grey. */
    sub?: string;
    /** A small badge at the end of the row. */
    badge?: { text: string; tone: 'info' | 'mute' | 'warn' };
    /** A submenu: the row opens it (by the pointer or a click) and does nothing of its own. */
    children?: CtxItem[];
    onselect?: () => void;
  }
</script>

<script lang="ts">
  import Icon from './Icon.svelte';

  // A menu at the place of a right click: the items are drawn in the `.pop` look, it closes on any click outside, Escape and scroll.
  let { x, y, items, onclose }: { x: number; y: number; items: CtxItem[]; onclose: () => void } = $props();

  let el = $state<HTMLDivElement | null>(null);
  let pos = $state({ left: 0, top: 0 });
  // svelte-ignore state_referenced_locally
  pos = { left: x, top: y };

  // the open submenu: its row, and where it stands
  let sub = $state<{ item: CtxItem; row: DOMRect } | null>(null);
  let subEl = $state<HTMLDivElement | null>(null);
  let subPos = $state({ left: 0, top: 0 });

  // the column of the icons is there only when some row of this menu has one: a list of choices or of keys stands without it
  const hasIcons = (list: CtxItem[]): boolean => list.some((it) => !!it.icon);

  const inside = (n: Node): boolean => !!el?.contains(n) || !!subEl?.contains(n);

  /** The pointer has left the menu and its submenu (a few pixels of slack): they close. */
  function away(e: MouseEvent): void {
    if (!el) return;
    const m = 24;
    const near = (r: DOMRect): boolean => e.clientX >= r.left - m && e.clientX <= r.right + m && e.clientY >= r.top - m && e.clientY <= r.bottom + m;
    if (!near(el.getBoundingClientRect()) && !(subEl && near(subEl.getBoundingClientRect()))) onclose();
  }

  function enter(it: CtxItem, row: EventTarget | null): void {
    sub = it.children && !it.disabled ? { item: it, row: (row as HTMLElement).getBoundingClientRect() } : null;
  }

  function choose(it: CtxItem, e: MouseEvent): void {
    e.stopPropagation();
    if (it.children) return enter(it, e.currentTarget);
    onclose();
    it.onselect?.();
  }

  // beside its row, on the other side when there is no room
  $effect(() => {
    if (!sub || !subEl) return;
    const w = subEl.offsetWidth;
    const right = sub.row.right + 2;
    subPos = { left: right + w > innerWidth - 6 ? Math.max(4, sub.row.left - w - 2) : right, top: Math.max(4, Math.min(sub.row.top - 5, innerHeight - subEl.offsetHeight - 6)) };
  });

  // keep it inside the window
  $effect(() => {
    if (!el) return;
    pos = { left: Math.max(4, Math.min(x, innerWidth - el.offsetWidth - 6)), top: Math.max(4, Math.min(y, innerHeight - el.offsetHeight - 6)) };
  });
</script>

<svelte:window
  onpointerdowncapture={(e) => !inside(e.target as Node) && onclose()}
  onclickcapture={(e) => !inside(e.target as Node) && onclose()}
  oncontextmenucapture={(e) => !inside(e.target as Node) && onclose()}
  onkeydown={(e) => e.key === 'Escape' && onclose()}
  onmousemove={away}
  onblur={onclose}
  onresize={onclose}
/>

{#snippet row(it: CtxItem, top: boolean, column: boolean)}
  {#if it.separated}<hr />{/if}
  <button type="button" role={it.selected === undefined ? 'menuitem' : 'menuitemradio'} aria-checked={it.selected} aria-haspopup={it.children ? 'menu' : undefined} aria-expanded={it.children ? sub?.item.key === it.key : undefined}
    class:danger={it.danger} class:on={it.selected} class:rich={!!it.sub} class:open={!!it.children && sub?.item.key === it.key} disabled={it.disabled} onmouseenter={(e) => top && enter(it, e.currentTarget)} onclick={(e) => choose(it, e)}>
    {#if column}<span class="ci">{#if it.icon}<Icon name={it.icon} size={14} />{/if}</span>{/if}{#if it.lead}<span class="clead">{it.lead}</span>{/if}<span class="lbl">{it.label}{#if it.sub}<span class="sub">{it.sub}</span>{/if}</span>{#if it.hint}<span class="hint">{it.hint}</span>{/if}{#if it.badge}<span class="cbadge t-{it.badge.tone}">{it.badge.text}</span>{/if}{#if it.children}<span class="cmore"><Icon name="chevron-right" size={13} /></span>{/if}
  </button>
{/snippet}

<div bind:this={el} class="pop ctx" class:bare={!hasIcons(items)} role="menu" style="left:{pos.left}px;top:{pos.top}px">
  {#each items as it (it.key)}{@render row(it, true, hasIcons(items))}{/each}
</div>
{#if sub}
  <div bind:this={subEl} class="pop ctx ctx-sub" class:bare={!hasIcons(sub.item.children ?? [])} role="menu" style="left:{subPos.left}px;top:{subPos.top}px">
    {#each sub.item.children ?? [] as it (it.key)}{@render row(it, false, hasIcons(sub?.item.children ?? []))}{/each}
  </div>
{/if}

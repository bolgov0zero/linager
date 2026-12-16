<script lang="ts">
  import type { Snippet } from 'svelte';
  import { t } from './i18n.svelte';
  import Icon from './Icon.svelte';
  import { keepInside, type Spot } from './floating-pos';

  // The panel of buttons over a full screen picture: an island that can be dragged and folded into a small square with an
  // arrow, around its own middle. Where it stands and whether it is folded is remembered until the application is closed.
  let { children }: { children: Snippet } = $props();

  const saved = remembered;
  let el = $state<HTMLDivElement | null>(null);
  let collapsed = $state(saved.collapsed);
  // where it was dragged to (the middle of the panel); until then it stands in the middle of the top edge by CSS
  let pos = $state<Spot | null>(saved.pos);
  // the sizes of the panel and of what holds it
  let size = $state({ w: 0, h: 0, areaW: 0, areaH: 0 });
  // shown where it was put, moved only as far as it takes to stay inside: folding it brings it back to the same middle
  const shown = $derived(pos && size.areaW ? keepInside(pos, size.w, size.h, size.areaW, size.areaH) : pos);

  // the panel changes its size (folded, unfolded, buttons appear) and so does the window
  $effect(() => {
    const node = el;
    const area = node?.offsetParent as HTMLElement | null;
    if (!node || !area) return;
    const measure = (): void => {
      size = { w: node.offsetWidth, h: node.offsetHeight, areaW: area.clientWidth, areaH: area.clientHeight };
    };
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(node);
    ro.observe(area);
    return () => ro.disconnect();
  });
  $effect(() => {
    saved.collapsed = collapsed;
    saved.pos = pos;
  });

  let drag: { sx: number; sy: number; from: Spot } | null = null;
  // the click that ends a drag comes after the pointer is up, so the drag is remembered until the next press
  let dragged = false;
  function down(e: PointerEvent): void {
    if (e.button !== 0 || !el) return;
    dragged = false;
    // where the panel stands now; a mere press does not pin it there
    const r = el.getBoundingClientRect();
    const p = (el.offsetParent as HTMLElement | null)?.getBoundingClientRect();
    drag = { sx: e.clientX, sy: e.clientY, from: { x: r.left + r.width / 2 - (p?.left ?? 0), y: r.top - (p?.top ?? 0) } };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  }
  function move(e: PointerEvent): void {
    if (!drag || !el) return;
    const dx = e.clientX - drag.sx;
    const dy = e.clientY - drag.sy;
    if (!dragged && Math.hypot(dx, dy) < 4) return;
    dragged = true;
    const area = el.offsetParent as HTMLElement | null;
    pos = keepInside({ x: drag.from.x + dx, y: drag.from.y + dy }, el.offsetWidth, el.offsetHeight, area?.clientWidth ?? window.innerWidth, area?.clientHeight ?? window.innerHeight);
  }
  function up(): void {
    drag = null;
  }
  function unfold(): void {
    // a drag of the square is not a click
    if (!dragged) collapsed = false;
    dragged = false;
  }
</script>

<div class="fb" class:sq={collapsed} bind:this={el} style:left={shown ? `${shown.x}px` : null} style:top="{shown?.y ?? 12}px">
  {#if collapsed}
    <button class="fb-sq" type="button" title={t('fs.show')} aria-label={t('fs.show')} onpointerdown={down} onpointermove={move} onpointerup={up} onpointercancel={up} onclick={unfold}><Icon name="chevron-down" size={16} /></button>
  {:else}
    <span class="fb-grip" role="presentation" title={t('fs.drag')} onpointerdown={down} onpointermove={move} onpointerup={up} onpointercancel={up}><Icon name="grip-horizontal" size={16} /></span>
    {@render children()}
    <button class="btn flat sm icon" type="button" title={t('fs.hide')} aria-label={t('fs.hide')} onclick={() => (collapsed = true)}><Icon name="chevron-up" size={14} /></button>
  {/if}
</div>

<script lang="ts" module>
  // kept while the application runs: the next full screen finds the panel where it was left
  const remembered: { collapsed: boolean; pos: { x: number; y: number } | null } = { collapsed: false, pos: null };
</script>

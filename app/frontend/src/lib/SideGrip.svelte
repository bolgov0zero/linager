<script lang="ts">
  import { t } from './i18n.svelte';
  import { SIDE_MAX, SIDE_MIN } from './side-clamp';
  import { resetSideWidth, setSideWidth, side } from './side-width.svelte';

  // The edge of a sidebar that the mouse takes to change its width. What is right of the sidebar follows on the fly (it is a flexible
  // box next to a fixed one); the pointer is captured, so the drag goes on over a page in a frame too. Arrows change the width by
  // 16 pixels (Shift: 48), a double click puts it back.
  let drag = $state(false);
  let grip: HTMLDivElement | undefined;
  let startX = 0;
  let startW = 0;

  /** The width of the box the sidebar stands in: the sidebar may not take more than leaves room for the rest. */
  const room = (): number => grip?.closest('.con, .web, .dash')?.clientWidth ?? Infinity;

  function down(e: PointerEvent): void {
    if (e.button !== 0) return;
    e.preventDefault();
    grip?.setPointerCapture(e.pointerId);
    startX = e.clientX;
    startW = side.w;
    drag = true;
    document.body.classList.add('side-dragging');
  }
  function move(e: PointerEvent): void {
    if (drag) setSideWidth(startW + e.clientX - startX, room());
  }
  function up(e: PointerEvent): void {
    if (!drag) return;
    drag = false;
    document.body.classList.remove('side-dragging');
    if (grip?.hasPointerCapture(e.pointerId)) grip.releasePointerCapture(e.pointerId);
    setSideWidth(side.w, room(), true);
  }
  function key(e: KeyboardEvent): void {
    const step = e.shiftKey ? 48 : 16;
    if (e.key === 'ArrowLeft') setSideWidth(side.w - step, room(), true);
    else if (e.key === 'ArrowRight') setSideWidth(side.w + step, room(), true);
    else if (e.key === 'Home') resetSideWidth();
    else return;
    e.preventDefault();
  }
</script>

<!-- a separator that can be focused and moved is a window splitter (ARIA): it is the control of the width -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
<div
  class="side-grip"
  class:drag
  bind:this={grip}
  role="separator"
  aria-orientation="vertical"
  aria-label={t('side.resize')}
  aria-valuemin={SIDE_MIN}
  aria-valuemax={SIDE_MAX}
  aria-valuenow={side.w}
  tabindex="0"
  title={t('side.resize.hint')}
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={up}
  ondblclick={resetSideWidth}
  onkeydown={key}
></div>

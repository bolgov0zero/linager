<script lang="ts">
  import Icon from './Icon.svelte';

  // An option may carry a depth `d` (the list indents it, for a tree), a longer label `b` for the button (the path of a folder) and an icon `i`.
  // The chosen option is shown by the highlight of its row, not by a tick.
  let {
    value,
    options,
    icon = '',
    small = false,
    iconOnly = false,
    title = '',
    marked = false,
    dd = false,
    valueText = '',
    onchange,
  }: { value: string; options: { v: string; t: string; d?: number; b?: string; i?: string }[]; icon?: string; small?: boolean; /** A button with the icon alone (a toolbar): title names it, marked draws it as one with a choice of its own. */ iconOnly?: boolean; title?: string; marked?: boolean; /** An icon button that opens a list carries a small chevron. */ dd?: boolean; /** An icon button whose choice is not the usual one shows it as a word (a value on a frame). */ valueText?: string; onchange: (v: string) => void } = $props();

  let open = $state(false);
  let btn = $state<HTMLButtonElement | null>(null);
  let pop = $state<HTMLDivElement | null>(null);
  let pos = $state({ left: 0, top: 0, minWidth: 0, maxH: 0 });

  const current = $derived(options.find((o) => o.v === value) ?? options[0]);

  function toggle(): void {
    if (open) {
      open = false;
      return;
    }
    const r = btn!.getBoundingClientRect();
    pos = { left: r.left, top: r.bottom + 4, minWidth: r.width, maxH: 0 };
    open = true;
    // measured after the list is in the page: it opens upwards when there is no room below
    queueMicrotask(() => {
      if (!pop) return;
      const h = pop.offsetHeight;
      const below = innerHeight - r.bottom - 12;
      const above = r.top - 12;
      // below when it fits, else above when it fits, else on the side with more room, and the list scrolls there
      const down = h <= below || (h > above && below >= above);
      const room = down ? below : above;
      const shown = Math.min(h, Math.max(80, room));
      pos = { left: Math.max(8, Math.min(r.left, innerWidth - pop.offsetWidth - 8)), top: down ? r.bottom + 4 : Math.max(8, r.top - shown - 4), minWidth: r.width, maxH: h > room ? Math.max(80, room) : 0 };
    });
  }

  function pick(v: string): void {
    open = false;
    if (v !== value) onchange(v);
  }

  function outside(e: MouseEvent): void {
    if (open && !pop?.contains(e.target as Node) && !btn?.contains(e.target as Node)) open = false;
  }
</script>

<svelte:window onclick={outside} onkeydown={(e) => e.key === 'Escape' && (open = false)} />

{#if iconOnly && valueText}
  <button bind:this={btn} type="button" class="btn sm val" {title} aria-label={title} aria-haspopup="listbox" aria-expanded={open} onclick={toggle}><Icon name={icon} size={14} /><span>{valueText}</span><Icon name="chevron-down" size={11} /></button>
{:else if iconOnly}
  <button bind:this={btn} type="button" class="btn sm icon" class:dd class:who-other={marked} {title} aria-label={title} aria-haspopup="listbox" aria-expanded={open} onclick={toggle}><Icon name={icon} size={14} />{#if dd}<Icon name="chevron-down" size={10} />{/if}</button>
{:else}
  <button bind:this={btn} type="button" class="csel" class:sm={small} aria-haspopup="listbox" aria-expanded={open} onclick={toggle}>
    {#if icon}<Icon name={icon} size={14} />{/if}
    <span>{current?.b ?? current?.t}</span>
    <Icon name="chevron-down" size={13} />
  </button>
{/if}

{#if open}
  <div bind:this={pop} class="pop" role="listbox" style="left:{pos.left}px;top:{pos.top}px;min-width:{pos.minWidth}px{pos.maxH ? `;max-height:${pos.maxH}px;overflow-y:auto` : ''}">
    {#each options as o (o.v)}
      <button type="button" role="option" aria-selected={o.v === value} style={o.d ? `padding-left:${9 + o.d * 14}px` : undefined} onclick={() => pick(o.v)}>
        <span class="opt">{#if o.i}<Icon name={o.i} size={14} />{/if}{o.t}</span>
      </button>
    {/each}
  </div>
{/if}

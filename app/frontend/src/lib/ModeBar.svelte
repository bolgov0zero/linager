<script lang="ts">
  import type { Snippet } from 'svelte';

  // The one bar of every mode of a connection (the terminal, the remote desktop, the Assistant, a web resource, a TCP tunnel) and of
  // the windows of the manager and of the editor (docs/design/pane-bar). On the left: the state of the session and what the session is
  // (the context); on the right three groups, in this order: the session (the actions of the mode, then how the picture is shown),
  // the server, the window. A group that has nothing to show is not given, and the line between groups goes with it.
  // Buttons are icons with a hint; a label stays only where it shows a value or is the one way out of a dead session.
  // On the full screen the bar stands in the island (FloatingBar), which has neither a tab nor a title: there the name is shown.
  let { dot = '', name = '', text = '', again, ctx, session, server, win, island = false, narrow = $bindable(false) }: {
    /** The state of the session: a dot (ok, warn, off). Left out by a mode that shows its state itself (the route of a web resource). */
    dot?: '' | 'ok' | 'warn' | 'off';
    /** The name of the computer: shown in the island only. */
    name?: string;
    /** The state in words, only when the session is not open. */
    text?: string;
    /** The way out of a dead session (a button with a label). */
    again?: { label: string; run: () => void };
    /** What the session is: the choice of a session, badges, the route, the tabs, the path of a file. */
    ctx?: Snippet;
    /** The actions of the mode and the display of the picture; give it only when the session is open. */
    session?: Snippet;
    /** The other tools of this computer (files, manager). */
    server?: Snippet;
    /** The window (full screen, a window of its own) and the menu "more". */
    win?: Snippet;
    island?: boolean;
    /** The bar is too narrow for all: the server group goes into the menu "more". */
    narrow?: boolean;
  } = $props();

  let el = $state<HTMLDivElement | null>(null);
  // below ~780 px the words of the badges go; below ~560 px the server group goes into the menu "more"
  let compact = $state(false);
  $effect(() => {
    if (!el || island) return;
    const node = el;
    const measure = (): void => {
      narrow = node.clientWidth < 560;
      compact = node.clientWidth < 780;
    };
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(node);
    return () => ro.disconnect();
  });
</script>

<div class="mbar" class:island class:n1={compact} bind:this={el}>
  {#if dot || ctx || (island && name)}
    <span class="mb-l">
      {#if dot || (island && name)}
        <span class="mb-st">
          {#if dot}<span class="dot {dot === 'ok' ? '' : dot}"></span>{/if}
          {#if island && name}<b>{name}</b>{/if}
          {#if text}<span class="dim">{text}</span>{/if}
          {#if again}<button class="btn sm primary" type="button" onclick={again.run}>{again.label}</button>{/if}
        </span>
      {/if}
      {@render ctx?.()}
    </span>
  {/if}
  <span class="mb-r">
    {#if session}<span class="mb-c">{@render session()}</span>{/if}
    {#if server}{#if session}<i class="mb-sep"></i>{/if}<span class="mb-c">{@render server()}</span>{/if}
    {#if win}{#if session || server}<i class="mb-sep"></i>{/if}<span class="mb-c">{@render win()}</span>{/if}
  </span>
</div>

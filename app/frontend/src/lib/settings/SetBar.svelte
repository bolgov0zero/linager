<script lang="ts">
  import type { Snippet } from 'svelte';

  // The bar at the foot of a page with changes not applied yet: what will happen (and what to mind), and the buttons.
  // It stays at the bottom of the window while the page scrolls.
  let { children, actions }: { children: Snippet; actions: Snippet } = $props();
</script>

<div class="set-bar" role="region">
  <div class="set-bar-t">{@render children()}</div>
  <div class="set-bar-a">{@render actions()}</div>
</div>

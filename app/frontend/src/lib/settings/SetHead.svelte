<script lang="ts">
  import type { Snippet } from 'svelte';

  // The head of a page of the Settings window: the title, a line under it and, at the right, the main actions of the page.
  // It stays at the top while the page scrolls.
  let { title, lead = '', children }: { title: string; lead?: string; children?: Snippet } = $props();
</script>

<header class="set-head">
  <div><h3>{title}</h3>{#if lead}<p>{lead}</p>{/if}</div>
  {#if children}<div class="set-acts">{@render children()}</div>{/if}
</header>

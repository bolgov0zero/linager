<script lang="ts">
  import type { Snippet } from 'svelte';

  // A group of a page: a small caption (with a note and buttons at its right) and a card under it. The card is a list of rows
  // (`pfr`), a table or a form. With `bare` the card is left to the caller (a list of cards of its own).
  let { title = '', note = '', bare = false, act, children }: { title?: string; note?: string; bare?: boolean; act?: Snippet; children: Snippet } = $props();
</script>

<section class="set-grp">
  {#if title || act}
    <div class="set-gh"><h4 class="gr-t">{title}</h4>{#if note}<span class="set-gnote">{note}</span>{/if}<span class="grow"></span>{#if act}<span class="set-gact">{@render act()}</span>{/if}</div>
  {/if}
  {#if bare}{@render children()}{:else}<div class="pf-list">{@render children()}</div>{/if}
</section>

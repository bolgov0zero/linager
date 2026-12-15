<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from '../Icon.svelte';

  // A card whose header opens and closes the body: a coloured icon, the title with a short status under it, a chevron.
  let { title, meta = '', tone = 'muted', icon = 'chevron-right', open = $bindable(false), children }: { title: string; meta?: string; tone?: 'ok' | 'warn' | 'crit' | 'muted'; icon?: string; open?: boolean; children: Snippet } = $props();
</script>

<section class="panel fold" class:open>
  <button class="fold-h" type="button" aria-expanded={open} onclick={() => (open = !open)}>
    <span class="ico {tone}"><Icon name={icon} size={16} /></span>
    <span class="fold-t"><b>{title}</b>{#if meta}<small>{meta}</small>{/if}</span>
    <Icon name="chevron-right" size={16} />
  </button>
  {#if open}<div class="fold-b">{@render children()}</div>{/if}
</section>

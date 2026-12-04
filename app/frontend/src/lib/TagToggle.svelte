<script lang="ts">
  import Icon from './Icon.svelte';
  import { tagColor } from './tag-colors';

  // A tag that is chosen with a click: the label of the tag, pale until it is chosen, then in its colour with a tick.
  // note is a small number or word after the name (how many servers carry the tag).
  let { name, color, on, onflip, note = '', title = '' }: { name: string; color?: string; on: boolean; onflip: () => void; note?: string; title?: string } = $props();
</script>

<button type="button" class="tlab tag-toggle tc-{tagColor(color)}" class:on aria-pressed={on} title={title || undefined} onclick={onflip}>
  <span>{name}</span>{#if note}<em>{note}</em>{/if}<Icon name="check" size={12} />
</button>

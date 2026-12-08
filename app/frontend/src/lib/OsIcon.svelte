<script lang="ts">
  import { look } from './look.svelte';
  import { OS_GLYPHS } from './os-glyphs';
  import { osMark } from './status';

  // The mark of the system of a device beside its name; nothing when the person switched the marks off.
  let { os, size = 16 }: { os: string; size?: number } = $props();

  const mark = $derived(osMark(os));
</script>

{#if look.osIcons}
  <span class="os-ic" title={mark.name}>
    <!-- the markup is a constant of the application -->
    <svg viewBox="0 0 24 24" width={size} height={size} role="img" aria-label={mark.name}>{@html OS_GLYPHS[mark.kind]}</svg>
  </span>
{/if}

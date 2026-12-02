<script lang="ts">
  // The "?" with a longer explanation on hover. `side`: where the text opens so that it stays inside its column.
  let { text, side = 'right', up = false }: { text: string; side?: 'right' | 'left' | 'narrow'; up?: boolean } = $props();
</script>

<button class="q {side}" class:up type="button" aria-label={text} data-tip={text}>?</button>

<script lang="ts">
  // The confirmation key XXXX-XXXX in eight boxes: one real input lies over them, so typing and pasting work as in a field.
  let { value, label, oninput, onenter }: { value: string; label: string; oninput: (e: Event) => void; onenter: () => void } = $props();

  const chars = $derived(value.replace('-', ''));
</script>

<div class="asv-key">
  {#each { length: 8 } as _, i (i)}
    {#if i === 4}<s></s>{/if}
    <i class:cur={i === Math.min(chars.length, 7)}>{chars[i] ?? ''}</i>
  {/each}
  <input {value} {oninput} maxlength={9} autocomplete="off" autocapitalize="characters" spellcheck="false" aria-label={label} onkeydown={(e) => e.key === 'Enter' && onenter()} />
</div>

<script lang="ts">
  import { osMark } from '../status';

  // "L", "W" or "M", as beside the name of a server everywhere.
  let { os }: { os: string } = $props();

  const mark = $derived(osMark(os));
</script>

<span class="asv-os" class:win={mark.letter === 'W'} class:mac={mark.letter === 'M'} title={mark.name}>{mark.letter}</span>

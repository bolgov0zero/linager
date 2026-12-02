<script lang="ts">
  import { isWindows } from '../status';

  // "L" or "W", as beside the name of a server everywhere.
  let { os }: { os: string } = $props();

  const win = $derived(isWindows(os));
</script>

<span class="asv-os" class:win title={win ? 'Windows' : 'Linux'}>{win ? 'W' : 'L'}</span>

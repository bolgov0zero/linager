<script lang="ts">
  import OsIcon from '../OsIcon.svelte';

  // the mark of a system in the lists of "Add device", as beside the name of a device everywhere
  let { os }: { os: string } = $props();
</script>

<span class="asv-os"><OsIcon {os} /></span>

<script lang="ts">
  import type { QSComputer } from '../api';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import OsIcon from '../OsIcon.svelte';
  import TagBadges from '../TagBadges.svelte';

  // A computer of Quick Support in the list of the Console: the dot, the name, the mark of a phone and the tags.
  let { computer, on, open = false, onopen, mark = false }: { computer: QSComputer; on: boolean; /** A session of it is open (a bar at the left edge, as of any open record of the list). */ open?: boolean; onopen: () => void; /** In the favourites the way to connect (the Assistant) is at the right edge. */ mark?: boolean } = $props();

  const user = $derived(computer.user.slice(computer.user.lastIndexOf('\\') + 1));
  const hint = $derived([user, computer.address, computer.label, computer.busy ? t('qs.busy', { login: computer.busy }) : ''].filter(Boolean).join(' · '));
</script>

<button class="con-srv" data-mode="asst" data-om={open ? 'asst' : undefined} style="--d:1" class:on class:mo={open} type="button" title={hint} onclick={onopen}>
  <span class="dot {computer.busy ? 'warn' : 'ok'}"></span><span class="nm sn">{computer.name}</span>{#if computer.os.startsWith('Android')}<OsIcon os={computer.os} size={15} />{/if}<TagBadges tags={computer.tags} max={3} /><span class="sp"></span>{#if mark}<span class="mk"><Icon name="life-buoy" size={14} /></span>{/if}
</button>

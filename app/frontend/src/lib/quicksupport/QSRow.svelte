<script lang="ts">
  import type { QSComputer } from '../api';
  import { t } from '../i18n.svelte';
  import TagBadges from '../TagBadges.svelte';
  import ElevatedBadge from './ElevatedBadge.svelte';

  // A computer of Quick Support in the list of the Console: the dot, the name, the badge of an administrator and the tags.
  let { computer, on, onopen }: { computer: QSComputer; on: boolean; onopen: () => void } = $props();

  const user = $derived(computer.user.slice(computer.user.lastIndexOf('\\') + 1));
  const hint = $derived([user, computer.address, computer.label, computer.busy ? t('qs.busy', { login: computer.busy }) : ''].filter(Boolean).join(' · '));
</script>

<button class="con-srv" data-mode="asst" style="--d:1" class:on type="button" title={hint} onclick={onopen}>
  <span class="dot {computer.busy || computer.switching ? 'warn' : 'ok'}"></span><span class="nm sn">{computer.name}</span>{#if computer.elevated}<ElevatedBadge />{/if}<TagBadges tags={computer.tags} max={3} /><span class="sp"></span>
</button>

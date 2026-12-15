<script lang="ts">
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';
  import { native } from './native';

  // The group "server" of a bar of a mode: the other tools of this computer, each in a window of its own. Which of them the person has
  // is decided by the caller (the rights); a bar too narrow for them takes them into the menu "more" (see `serverMenu`).
  let { serverId, name, nativeWindows, files = true, manager = true }: { serverId: string; name: string; nativeWindows: boolean; files?: boolean; manager?: boolean } = $props();
</script>

{#if files}<button class="btn sm icon" type="button" title={t('term.files')} aria-label={t('term.files')} onclick={() => native.openWindow('files', serverId, name, nativeWindows)}><Icon name="folder" size={14} /></button>{/if}
{#if manager}<button class="btn sm icon" type="button" title={t('term.manager')} aria-label={t('term.manager')} onclick={() => native.openWindow('manager', serverId, name, nativeWindows)}><Icon name="activity" size={14} /></button>{/if}

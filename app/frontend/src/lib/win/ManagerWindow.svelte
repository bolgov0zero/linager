<script lang="ts">
  import { onMount } from 'svelte';
  import { serverApi, type ServerDetail } from '../api';
  import ModeBar from '../ModeBar.svelte';
  import { t } from '../i18n.svelte';
  import { hasModule } from '../me.svelte';
  import ProcessesTab from '../server/ProcessesTab.svelte';
  import ServicesTab from '../server/ServicesTab.svelte';
  import SessionsTab from '../server/SessionsTab.svelte';
  import WinSessionsTab from '../server/win/WinSessionsTab.svelte';
  import { isMacOs, isWindows } from '../status';

  let { id, title }: { id: string; title: string } = $props();
  let s = $state<ServerDetail | null>(null);
  let tab = $state<'processes' | 'services' | 'users'>('processes');
  // the tools of the open tab are drawn into the bar, its count into the status line under the window
  let bar = $state<HTMLElement | null>(null);
  let status = $state<HTMLElement | null>(null);
  const TABS = [['processes', 'sp.processes'], ['services', 'sp.services'], ['users', 'mgr.users']] as const;

  /** The tabs this person has. A computer of Quick Support has its two for whoever may reach it. */
  const shows = (key: 'processes' | 'services' | 'users'): boolean =>
    key === 'users' ? !!s && !s.quick_support && !isMacOs(s.os) && (hasModule('users') || (!isWindows(s.os) && hasModule('security'))) : !!s?.quick_support || hasModule(key);

  onMount(async () => {
    document.title = `${t('term.manager')} · ${title}`;
    s = await serverApi.detail(id).catch(() => null);
  });
  // the tab on the screen is one the person has, also after the rights were changed
  $effect(() => {
    if (s && !shows(tab)) tab = (['processes', 'services', 'users'] as const).find(shows) ?? 'processes';
  });
</script>

{#snippet tabsCtx()}
  <span class="mb-tabs" role="tablist">
    {#each TABS as [k, label] (k)}
      {#if (!s && k !== 'users') || (s && shows(k))}<button class="mb-tab" class:on={tab === k} type="button" role="tab" aria-selected={tab === k} onclick={() => (tab = k)}>{t(label)}</button>{/if}
    {/each}
  </span>
{/snippet}
{#snippet toolsSlot()}<span class="mb-slot" bind:this={bar}></span>{/snippet}

<div class="win-full mgr">
  <ModeBar ctx={tabsCtx} session={toolsSlot} />
  <div class="mgr-body">
    {#if s && shows(tab)}{#key tab}{#if tab === 'processes'}<ProcessesTab {s} {bar} {status} />{:else if tab === 'services'}<ServicesTab {s} {bar} {status} />{:else if isWindows(s.os)}<WinSessionsTab {s} {bar} {status} />{:else}<SessionsTab {s} {bar} {status} />{/if}{/key}{/if}
  </div>
  <div class="mb-status" bind:this={status}></div>
</div>

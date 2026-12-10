<script lang="ts">
  import { onMount } from 'svelte';
  import { serverApi, type ServerDetail } from '../api';
  import Icon from '../Icon.svelte';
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

<div class="win-full mgr">
  <div class="tbar">
    {#if !s || shows('processes')}<button class="btn sm" type="button" aria-pressed={tab === 'processes'} onclick={() => (tab = 'processes')}><Icon name="cpu" size={14} />{t('sp.processes')}</button>{/if}
    {#if !s || shows('services')}<button class="btn sm" type="button" aria-pressed={tab === 'services'} onclick={() => (tab = 'services')}><Icon name="list-checks" size={14} />{t('sp.services')}</button>{/if}
    {#if shows('users')}<button class="btn sm" type="button" aria-pressed={tab === 'users'} onclick={() => (tab = 'users')}><Icon name="users" size={14} />{t('mgr.users')}</button>{/if}
  </div>
  <div class="mgr-body">
    {#if s && shows(tab)}{#key tab}{#if tab === 'processes'}<ProcessesTab {s} />{:else if tab === 'services'}<ServicesTab {s} />{:else if isWindows(s.os)}<WinSessionsTab {s} />{:else}<SessionsTab {s} />{/if}{/key}{/if}
  </div>
</div>

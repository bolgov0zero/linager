<script lang="ts">
  import { visibleInterval } from '../live';
  import { onMount } from 'svelte';
  import { serverApi2, type SecState, type ServerDetail } from '../api';
  import { errorText } from '../errors';
  import Icon from '../Icon.svelte';
  import { into } from '../into';
  import { t } from '../i18n.svelte';
  import { hasModule } from '../me.svelte';
  import SessionsList from './SessionsList.svelte';

  // Who is logged in over SSH now (the manager window): the list refreshes every few seconds.
  let { s, bar = null, status = null }: { s: ServerDetail; /** The bar of the manager window: the tools of the tab are drawn there, and the count into its status line. */ bar?: HTMLElement | null; status?: HTMLElement | null } = $props();
  let sessions = $state<SecState['sessions']>([]);
  let loaded = $state(false);
  let error = $state('');
  const sid = $derived(s.id);
  const online = $derived(s.online);

  async function load(): Promise<void> {
    try {
      sessions = (await (hasModule('security') ? serverApi2.security(sid) : serverApi2.sessions(sid))).sessions;
      error = '';
    } catch (e) {
      error = errorText(e);
    } finally {
      loaded = true;
    }
  }
  onMount(() => {
    void load();
    const i = visibleInterval(() => void load(), 5000);
    return () => clearInterval(i);
  });
</script>

{#if !loaded}<p class="dim">{t('dash.loading')}</p>{:else}
  <div class="sp-fill">
    <div class="sp-tools" use:into={bar}>{#if !bar}<span class="dim">{t('sec.sessions')}: {sessions.length}</span><span class="grow"></span>{/if}
      <button class="btn flat sm icon" type="button" title={t('sp.refresh')} aria-label={t('sp.refresh')} onclick={load}><Icon name="refresh-cw" size={14} /></button></div>
    {#if bar}<span class="dim" use:into={status}>{t('sec.sessions')}: {sessions.length}</span>{/if}
    {#if error}<div class="err">{error}</div>{/if}
    <SessionsList serverId={sid} {sessions} {online} onchanged={load} flush />
    <p class="dim">{t('sec.end.hint')}</p>
  </div>
{/if}

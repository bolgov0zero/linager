<script lang="ts">
  import Icon from '../Icon.svelte';
  import { onMount } from 'svelte';
  import { api, type Group } from '../api';
  import { isUnauthorized } from '../errors';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import ConfirmTab from './ConfirmTab.svelte';
  import LinkTab from './LinkTab.svelte';
  import SshTab from './SshTab.svelte';

  // Add a server: approve the agents that ask to join, make an install link, or install over SSH. The ways are at the left,
  // each has two columns: what is chosen or entered, and what comes of it. The three tabs stay mounted, so a link that
  // was just made and a running install survive a switch of tabs.
  let { host, onclose, onadded, onopen, onauthlost }: {
    /** The address of the Linager server the application is connected to (without the port). */
    host: string;
    onclose: () => void;
    /** A server was approved, put on the dashboard or installed: the dashboard reloads. */
    onadded: () => void;
    /** Open the page of a server (by its name). */
    onopen: (name: string) => void;
    onauthlost: () => void;
  } = $props();

  type Tab = 'confirm' | 'link' | 'ssh';
  const TABS: Tab[] = ['confirm', 'link', 'ssh'];
  const TAB_ICON: Record<Tab, string> = { confirm: 'circle-check', link: 'link', ssh: 'terminal' };
  let tab = $state<Tab>('confirm');
  let pending = $state(0);
  let groups = $state<Group[]>([]);

  onMount(() => {
    void api.groups().then((g) => (groups = g)).catch((e) => {
      if (isUnauthorized(e)) onauthlost();
    });
  });
</script>

<Modal title={t('asv.title')} wide {onclose}>
  {#snippet head()}<span class="mdl-ht"><h3>{t('asv.title')}</h3><small class="mdl-sub">{t('asv.server', { host })}</small></span>{/snippet}
  <div class="asv">
    <nav class="asv-nav" aria-label={t('asv.nav')}>
      <h2 class="asv-nh">{t('asv.nav.title')}</h2>
      {#each TABS as id (id)}
        <button type="button" title={t(`asv.tab.${id}`)} aria-current={tab === id} onclick={() => (tab = id)}><Icon name={TAB_ICON[id]} size={15} /><span class="t">{t(`asv.tab.${id}`)}</span>{#if id === 'confirm' && pending > 0}<em class="cnt">{pending}</em>{/if}</button>
      {/each}
      <div class="asv-how">{#each TABS as id (id)}<span><b>{t(`asv.tab.${id}`)}:</b> {t(`asv.how.${id}`)}</span>{/each}</div>
    </nav>
    <div class="asv-main">
      <header class="asv-hd"><h3>{t(`asv.tab.${tab}`)}</h3><p>{t(`asv.lead.${tab}`)}</p></header>
      <div class="asv-body">
        <div class="asv-tab" hidden={tab !== 'confirm'}><ConfirmTab {host} bind:count={pending} {onadded} {onauthlost} /></div>
        <div class="asv-tab" hidden={tab !== 'link'}><LinkTab active={tab === 'link'} {groups} {onauthlost} /></div>
        <div class="asv-tab" hidden={tab !== 'ssh'}><SshTab {groups} {onadded} {onauthlost} onopen={(name) => { onclose(); onopen(name); }} /></div>
      </div>
    </div>
  </div>
</Modal>

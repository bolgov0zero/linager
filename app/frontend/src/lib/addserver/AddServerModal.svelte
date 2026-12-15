<script lang="ts">
  import Icon from '../Icon.svelte';
  import { api as rawApi, forServer, getActiveServer, type Group } from '../api';
  import { isUnauthorized } from '../errors';
  import { isAdminOn } from '../me.svelte';
  import { servers, type ServerState } from '../servers.svelte';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import ConfirmTab from './ConfirmTab.svelte';
  import LinkTab from './LinkTab.svelte';
  import SshTab from './SshTab.svelte';

  // Add a server: approve the agents that ask to join, make an install link, or install over SSH. The ways are at the left,
  // each has two columns: what is chosen or entered, and what comes of it. The three tabs stay mounted, so a link that
  // was just made and a running install survive a switch of tabs.
  let { host, linager = getActiveServer(), onclose, onadded, onopen, onauthlost }: {
    /** The Linager server the device is added to (the profile): every call of the dialog goes to it. */
    linager?: string;
    /** The address of the Linager server the application is connected to (without the port). */
    host: string;
    onclose: () => void;
    /** A device was approved, put on the dashboard or installed on a Linager server (the profile): the dashboard reloads it. */
    onadded: (sid: string) => void;
    /** Open the page of a device (by its name) of a Linager server. */
    onopen: (name: string, sid: string) => void;
    onauthlost: () => void;
  } = $props();

  // The Linager server the device is added to. With several servers the window names it and lets the person change it: the servers where the
  // person is not an administrator are not offered at all, one that is not signed in now is offered dimmed, with the reason.
  // svelte-ignore state_referenced_locally
  let target = $state(linager);
  const cands = $derived(servers.list.filter((s) => isAdminOn(s.id) || s.id === target));
  const choice = $derived(cands.length > 1);
  const current = $derived(servers.list.find((s) => s.id === target));
  const hostNow = $derived(((current?.address ?? '').replace(/:\d+$/, '').replace(/^\[(.*)\]$/, '$1')) || host);
  const api = $derived(forServer(target, rawApi));
  let pickOpen = $state(false);
  const dot: Record<ServerState, string> = { ok: '', login: 'warn', wait: 'warn', down: 'off', pin: 'crit' };
  const pick = (id: string): void => {
    pickOpen = false;
    if (id === target) return;
    target = id;
    tab = 'confirm';
    pending = 0;
  };

  type Tab = 'confirm' | 'link' | 'ssh';
  const TABS: Tab[] = ['confirm', 'link', 'ssh'];
  const TAB_ICON: Record<Tab, string> = { confirm: 'circle-check', link: 'link', ssh: 'terminal' };
  let tab = $state<Tab>('confirm');
  let pending = $state(0);
  let groups = $state<Group[]>([]);

  // the folders of the server the device is added to
  $effect(() => {
    const a = api;
    groups = [];
    void a.groups().then((g) => (groups = g)).catch((e) => {
      if (isUnauthorized(e)) onauthlost();
    });
  });
</script>

<Modal title={t('asv.title')} wide {onclose}>
  {#snippet head()}<span class="mdl-ht"><h3>{t('asv.title')}</h3>{#if choice}
      <span class="sv-w" style="margin-left:10px"><span class="mdl-sub">{t('asv.onServer')}</span>
        <button class="sv-pill" type="button" aria-expanded={pickOpen} aria-haspopup="menu" onclick={() => (pickOpen = !pickOpen)}><Icon name="server" size={14} /><span class="nm">{current?.title ?? ''}</span><Icon name="chevron-down" size={13} /></button>
        {#if pickOpen}
          <div class="sv-menu" role="menu" style="left:0;right:auto;top:30px">
            {#each cands as s (s.id)}
              <div class="sv-row" class:cur={s.id === target}>
                <button class="sv-main" type="button" disabled={s.state !== 'ok'} onclick={() => pick(s.id)} style={s.state === 'ok' ? '' : 'opacity:.55'}>
                  <i class="dot {dot[s.state]}"></i>
                  <span class="t1"><b>{s.title}</b><small>{s.state === 'ok' ? s.address : t(`srv.state.${s.state}`)}</small></span>
                  {#if s.id === target}<Icon name="check" size={15} />{/if}
                </button>
              </div>
            {/each}
          </div>
        {/if}
      </span>{:else}<small class="mdl-sub">{t('asv.server', { host: hostNow })}</small>{/if}</span>{/snippet}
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
        <!-- another server is another set of requests, links and folders: the tabs start over -->
        {#key target}
          <div class="asv-tab" hidden={tab !== 'confirm'}><ConfirmTab host={hostNow} linager={target} bind:count={pending} onadded={() => onadded(target)} {onauthlost} /></div>
          <div class="asv-tab" hidden={tab !== 'link'}><LinkTab active={tab === 'link'} linager={target} {groups} {onauthlost} /></div>
          <div class="asv-tab" hidden={tab !== 'ssh'}><SshTab {groups} linager={target} onadded={() => onadded(target)} {onauthlost} onopen={(name) => { onclose(); onopen(name, target); }} /></div>
        {/key}
      </div>
    </div>
  </div>
</Modal>

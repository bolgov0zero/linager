<script lang="ts">
  import { flagValue, parseFlag, SIDEBAR_KEY } from '../display-pref';
  import { getPref, setPref } from '../prefs';
  import { onMount } from 'svelte';
  import { ApiError, serverApi, subscribeLive, type ServerDetail } from '../api';
  import { visibleInterval } from '../live';
  import DeleteServerModal from '../DeleteServerModal.svelte';
  import RebootServerModal from '../RebootServerModal.svelte';
  import ServerSettingsModal from './ServerSettingsModal.svelte';
  import AgentUpdateBanner from './AgentUpdateBanner.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { hasModule, isAdmin, tabVisible } from '../me.svelte';
  import { native } from '../native';
  import { leftServerGone, openDashboard, openServer } from '../route.svelte';
  import { assistantOffered, isMacOs, isWindows, levelOf } from '../status';
  import OsIcon from '../OsIcon.svelte';
  import DiskTab from './DiskTab.svelte';
  import DockerTab from './DockerTab.svelte';
  import VirtTab from './VirtTab.svelte';
  import FirewallTab from './FirewallTab.svelte';
  import NetworkTab from './NetworkTab.svelte';
  import UsersTab from './UsersTab.svelte';
  import ManageTab from './win/ManageTab.svelte';
  import WinNetworkTab from './win/WinNetworkTab.svelte';
  import WinProgramsTab from './win/WinProgramsTab.svelte';
  import WinUpdatesTab from './win/WinUpdatesTab.svelte';
  import MacUpdatesTab from './mac/MacUpdatesTab.svelte';
  import WinUsersTab from './win/WinUsersTab.svelte';
  import SecurityTab from './SecurityTab.svelte';
  import FilesTab from './FilesTab.svelte';
  import LogsTab from './LogsTab.svelte';
  import MetricsTab from './MetricsTab.svelte';
  import OverviewTab from './OverviewTab.svelte';
  import ProcessesTab from './ProcessesTab.svelte';
  import ServicesTab from './ServicesTab.svelte';
  import TerminalTab from './TerminalTab.svelte';
  import UpdatesTab from './UpdatesTab.svelte';
  import AssistantPane from '../assistant/AssistantPane.svelte';
  import DesktopPane from '../desktop/DesktopPane.svelte';

  // id: the device on its server, for the calls; address: the id of the page (with several servers it names the server too), for every
  // change of the page. A change of page with the plain id would open it on the current server, where the device is not.
  let { id, address, tab, nativeWindows }: { id: string; address: string; tab: string; nativeWindows: boolean } = $props();

  let s = $state<ServerDetail | null>(null);
  let missing = $state(false);
  // the sidebar is folded or open the same on every server: the choice is kept by the application
  let collapsed = $state(parseFlag(getPref(SIDEBAR_KEY), false));
  function toggleSidebar(): void {
    collapsed = !collapsed;
    setPref(SIDEBAR_KEY, flagValue(collapsed));
  }
  let closedGroups = $state<Record<string, boolean>>({});

  interface Item {
    key: string;
    icon: string;
    label: string;
    ready: boolean;
    window?: 'terminal' | 'rdp' | 'asst';
  }
  const win = $derived(s ? isWindows(s.os) : false);
  const mac = $derived(s ? isMacOs(s.os) : false);
  const allGroups = $derived<{ key: string; items: Item[] }[]>([
    { key: 'general', items: [
      { key: 'overview', icon: 'activity', label: t('sp.overview'), ready: true },
      { key: 'metrics', icon: 'chart-line', label: t('sp.metrics'), ready: true },
      { key: 'terminal', icon: 'terminal', label: win ? 'PowerShell' : t('sp.terminal'), ready: true, window: 'terminal' },
      ...(win && s?.sample?.desktop_off !== true ? [{ key: 'desktop', icon: 'monitor', label: 'RDP', ready: true, window: 'rdp' as const }] : []),
      ...(assistantOffered(s?.os ?? '', s?.sample) ? [{ key: 'assistant', icon: 'life-buoy', label: t('sp.assistant'), ready: true, window: 'asst' as const }] : []),
    ] },
    { key: 'system', items: [
      { key: 'services', icon: 'settings-2', label: t('sp.services'), ready: true },
      { key: 'processes', icon: 'cpu', label: t('sp.processes'), ready: true },
      { key: 'logs', icon: 'align-left', label: t('sp.logs'), ready: !win },
      { key: 'updates', icon: 'download', label: t('sp.updates'), ready: true },
    ] },
    { key: 'fs', items: [
      { key: 'files', icon: 'file', label: t('sp.files'), ready: true },
      { key: 'disk', icon: 'hard-drive', label: t('sp.disk'), ready: true },
      ...(win ? [{ key: 'programs', icon: 'layout-grid', label: t('sp.programs'), ready: true }] : []),
    ] },
    { key: 'net', items: win
      ? [{ key: 'network', icon: 'network', label: t('sp.network'), ready: true }, { key: 'manage', icon: 'sliders-horizontal', label: t('srv.tab.manage'), ready: true }, { key: 'users', icon: 'users', label: t('sp.users'), ready: true }]
      : [{ key: 'network', icon: 'network', label: t('sp.network'), ready: true }, { key: 'firewall', icon: 'shield-check', label: t('sp.firewall'), ready: true },
         { key: 'security', icon: 'lock', label: t('sp.security'), ready: true }, { key: 'users', icon: 'users', label: t('sp.users'), ready: true }] },
    // a tab whose module the agent does not report is hidden, so a server that is no hypervisor has no "Virtual machines"
    { key: 'apps', items: [...(win ? [] : [{ key: 'docker', icon: 'box', label: 'Docker', ready: true }]), { key: 'virt', icon: 'boxes', label: t('sp.virt'), ready: true }] },
  ]);
  // what the agent has (its modules) and what the person may use (an operator: the modules given, an auditor: none)
  const groups = $derived(allGroups.map((g) => ({ ...g, items: g.items.filter((it) => tabVisible(it.key, s?.modules ?? [])) })).filter((g) => g.items.length > 0));
  /** A session of the remote desktop or the Assistant can be open in one place only: when its tab is on the screen it makes way for the window. */
  function inWindow(it: Item): void {
    if (!it.window || !s) return;
    if (it.window !== 'terminal' && current.key === it.key) openServer(address, 'overview');
    void native.openWindow(it.window, id, s.name, nativeWindows);
  }
  const flat = $derived(groups.flatMap((g) => g.items));
  const current = $derived(flat.find((i) => i.key === tab && i.ready) ?? flat[0]);
  const group = $derived(groups.find((g) => g.items.includes(current))!);
  const level = $derived(s ? levelOf({ ...s, spark: s.spark, group_id: null }) : 'off');
  const reboot = $derived(!!s?.sample?.reboot_required);

  async function load(): Promise<void> {
    try {
      const d = await serverApi.detail(id);
      // the record is updated in place: replacing it would restart everything that reads it (the terminal, the files)
      if (s) {
        for (const k of Object.keys(s)) if (!(k in d)) delete (s as unknown as Record<string, unknown>)[k];
        Object.assign(s, d);
      } else s = d;
      missing = false;
    } catch (e) {
      if (e instanceof ApiError && e.status === 404 && !(!s && leftServerGone(address))) missing = true;
    }
  }

  onMount(() => {
    void load();
    let timer: ReturnType<typeof setTimeout> | undefined;
    // the measurements and the states of the other servers do not concern this page
    const stop = subscribeLive((data) => {
      if (typeof data?.server_id === 'string' && data.server_id !== id) return;
      timer ??= setTimeout(() => {
        timer = undefined;
        void load();
      }, 1500);
    }, ['metrics', 'status', 'dashboard', 'reconnect']);
    const poll = visibleInterval(() => void load(), 15_000);
    return () => {
      stop();
      clearInterval(poll);
    };
  });

  let rebooting = $state(false);
  let settingsOpen = $state(false);
  // what the server can open from the tray: the windows of its navigation
  const offered = $derived(groups.flatMap((g) => g.items.map((it) => it.window).filter((w): w is 'terminal' | 'rdp' | 'asst' => !!w)));
  let deleting = $state(false);
  function pick(it: Item): void {
    if (!it.ready) return;
    openServer(address, it.key);
  }
</script>

{#if missing}
  <div class="center"><div class="panel-card"><h1>{t('sp.missing')}</h1><button class="btn" type="button" onclick={openDashboard}>{t('sp.back')}</button></div></div>
{:else if !s}
  <div class="center"><span class="muted">{t('dash.loading')}</span></div>
{:else}
  <div class="sp" class:collapsed>
    <aside class="sp-nav">
      <div class="sp-id">
        <button class="btn ghost sm back" type="button" onclick={openDashboard} title={t('sp.back')}><Icon name="arrow-left" size={14} /><span>{t('sp.back')}</span></button>
        <div class="sp-name"><span class="dot {level}"></span><b>{s.name}</b><OsIcon os={s.os} /></div>
        <div class="sp-ip mono">{s.address}</div>
      </div>
      <div class="sp-groups">
        {#each groups as g (g.key)}
          <div class="sg">
            <button class="sg-h" type="button" onclick={() => (closedGroups[g.key] = !closedGroups[g.key])}><span>{t(`sp.group.${g.key}`)}</span><Icon name={closedGroups[g.key] ? 'chevron-right' : 'chevron-down'} size={13} /></button>
            {#if !closedGroups[g.key]}
              {#each g.items as it (it.key)}
                <div class="si-row">
                  <button class="si" type="button" aria-current={current.key === it.key} disabled={!it.ready} title={it.ready ? it.label : `${it.label} · ${t('nav.soon')}`} onclick={() => pick(it)}>
                    <Icon name={it.icon} size={15} /><span>{it.label}</span>
                    {#if it.key === 'updates' && s.sample && s.sample.updates > 0}<em class="cnt" title={t('srv.nav.badgeUpdates', { n: s.sample.updates })}>{s.sample.updates}</em>{/if}
                    {#if it.key === 'services' && s.sample && s.sample.failed_services > 0}<em class="cnt crit" title={t('srv.nav.badgeFailed', { n: s.sample.failed_services })}>{s.sample.failed_services}</em>{/if}
                    {#if it.key === 'docker' && s.sample && (s.sample.image_updates ?? 0) > 0}<em class="cnt" title={t('srv.nav.badgeImages', { n: s.sample.image_updates ?? 0 })}>{s.sample.image_updates}</em>{/if}
                  </button>
                  {#if it.window}
                    <button class="si-w" type="button" title={t('sp.inWindow')} disabled={!s.online} onclick={() => inWindow(it)}><Icon name="app-window" size={13} /></button>
                  {/if}
                </div>
              {/each}
            {/if}
          </div>
        {/each}
      </div>
      <div class="sp-foot"><span class="mono">agent {s.agent_version}</span>
        <button class="btn xs" type="button" onclick={toggleSidebar} title={collapsed ? t('sp.expand') : t('sp.collapse')}><Icon name={collapsed ? 'panel-left-open' : 'panel-left-close'} size={15} /></button>
      </div>
    </aside>

    <section class="sp-content">
      <div class="sp-ph">
        <div><small>{t(`sp.group.${group.key}`)}</small><h1>{current.label}</h1></div>
        <span class="grow"></span>
        <button class="btn flat sm icon" type="button" title={t('sp.note')} aria-label={t('sp.note')} onclick={() => native.openWindow('note', id, s!.name, nativeWindows)}><Icon name="sticky-note" size={14} />{#if s.note}<i class="nd"></i>{/if}</button>
        <button class="btn flat sm icon" type="button" title={t('ssm.open')} aria-label={t('ssm.open')} onclick={() => (settingsOpen = true)}><Icon name="settings" size={14} /></button>
        {#if isAdmin()}
          <button class="btn flat sm icon" type="button" title={t('sp.reboot')} aria-label={t('sp.reboot')} disabled={!s.online} onclick={() => (rebooting = true)}><Icon name="power" size={14} /></button>
          <button class="btn flat sm icon dng" type="button" onclick={() => (deleting = true)} title={t('sp.delete')} aria-label={t('sp.delete')}><Icon name="trash-2" size={14} /></button>
        {/if}
      </div>
      <AgentUpdateBanner server={s} onchanged={() => void load()} />
      {#if reboot}<div class="banner"><Icon name="triangle-alert" size={14} />{t('sp.reboot.needed')}</div>{/if}
      <div class="sp-body">
        {#key current.key}
          {#if current.key === 'overview'}<OverviewTab {s} />
          {:else if current.key === 'metrics'}<MetricsTab {s} />
          {:else if current.key === 'terminal'}<TerminalTab {s} {nativeWindows} />
          {:else if current.key === 'desktop'}<div class="sp-asst"><DesktopPane serverId={s.id} name={s.name} address={s.address} online={s.online} {nativeWindows} /></div>
          {:else if current.key === 'assistant'}<div class="sp-asst"><AssistantPane serverId={s.id} name={s.name} online={s.online} {nativeWindows} /></div>
          {:else if current.key === 'services'}<ServicesTab {s} />
          {:else if current.key === 'processes'}<ProcessesTab {s} />
          {:else if current.key === 'logs'}<LogsTab {s} />
          {:else if current.key === 'updates'}{#if win}<WinUpdatesTab {s} />{:else if mac}<MacUpdatesTab {s} />{:else}<UpdatesTab {s} />{/if}
          {:else if current.key === 'programs'}<WinProgramsTab {s} />
          {:else if current.key === 'disk'}<DiskTab {s} />
          {:else if current.key === 'files'}<FilesTab {s} {nativeWindows} />
          {:else if current.key === 'security'}<SecurityTab {s} />
          {:else if current.key === 'users'}{#if win}<WinUsersTab {s} />{:else}<UsersTab {s} {nativeWindows} />{/if}
          {:else if current.key === 'network'}{#if win}<WinNetworkTab {s} />{:else}<NetworkTab {s} />{/if}
          {:else if current.key === 'firewall'}<FirewallTab {s} />
          {:else if current.key === 'manage'}<ManageTab {s} canDesktop={hasModule('desktop') && (s.modules ?? []).includes('desktop')} {nativeWindows} onchanged={() => void load()} />
          {:else if current.key === 'docker'}<DockerTab {s} />
          {:else if current.key === 'virt'}<VirtTab {s} />
          {/if}
        {/key}
      </div>
    </section>
  </div>
{/if}

{#if deleting && s}
  <DeleteServerModal server={s} onclose={() => (deleting = false)} ondeleted={() => { deleting = false; openDashboard(); }} />
{/if}

{#if settingsOpen && s}
  <ServerSettingsModal server={{ id: s.id, name: s.name, hostname: s.hostname, tags: s.tag_items ?? [], autorun: s.terminal_autorun ?? '', autorunOn: s.terminal_autorun_enabled ?? false, proxy: { enabled: s.proxy_enabled ?? false, allow: s.proxy_allow ?? '', supported: s.modules.length === 0 || s.modules.includes('proxy') } }} {offered} nativeApp={nativeWindows} onclose={() => (settingsOpen = false)} onrenamed={(n) => { if (s) s.name = n; }} onsaved={(items) => { if (s) { s.tag_items = items; s.tags = items.map((x) => x.name); } }} onautorun={(c, on) => { if (s) { s.terminal_autorun = c; s.terminal_autorun_enabled = on; } }} onproxy={(on, list) => { if (s) { s.proxy_enabled = on; s.proxy_allow = list; } }} />
{/if}
{#if rebooting && s}
  <RebootServerModal server={s} onclose={() => (rebooting = false)} />
{/if}

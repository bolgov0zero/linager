<script lang="ts">
  import Icon from '../Icon.svelte';
  import { onMount } from 'svelte';
  import { api, forServer, getActiveServer, setActiveServer, type Session } from '../api';
  import { checkServer, servers, setServerState, stateOfError, type ServerState } from '../servers.svelte';
  import { focusMe, rightsOn, setMe } from '../me.svelte';
  import { t } from '../i18n.svelte';
  import AboutSection from '../settings/AboutSection.svelte';
  import AppSection from '../settings/AppSection.svelte';
  import FoldersSection from '../settings/FoldersSection.svelte';
  import TagsSection from '../settings/TagsSection.svelte';
  import QuickSupportSection from '../settings/QuickSupportSection.svelte';
  import ProfileSection from '../settings/ProfileSection.svelte';
  import { grouped, isSection, SETTINGS_INDEX, SETTINGS_SECTIONS, type SettingsSection } from '../settings/sections';
  import CertificatesSection from '../settings/CertificatesSection.svelte';
  import SnippetsSection from '../settings/SnippetsSection.svelte';
  import AccessSection from '../settings/AccessSection.svelte';
  import AuditSection from '../settings/AuditSection.svelte';
  import DevicesSection from '../settings/DevicesSection.svelte';
  import ConnectionSection from '../settings/ConnectionSection.svelte';
  import MetricsSection from '../settings/MetricsSection.svelte';
  import WarningsSection from '../settings/WarningsSection.svelte';
  import ServerSection from '../settings/ServerSection.svelte';
  import UpdatesSection from '../settings/UpdatesSection.svelte';
  import UsersSection from '../settings/UsersSection.svelte';

  // Settings in a window of their own: the sections of the list on the left, the chosen one on the right.
  let { session: first, start = '' }: { session: Session; start?: string } = $props();

  // follows the application (a change of the role or the access), and `refresh` below puts a newer one in its place
  let session = $derived<Session>(first);
  // svelte-ignore state_referenced_locally
  let section = $state<SettingsSection>(isSection(start) ? start : 'app');
  let lost = $state(false);

  // The Linager server the server sections are of (the profile). "Application" is this computer's and does not depend on it. With several
  // servers it is chosen with the button at the top of the list, and the sections are the ones the person has on it.
  // svelte-ignore state_referenced_locally
  let srv = $state(getActiveServer() || servers.current);
  const many = $derived(servers.list.length > 1);
  const entry = $derived(servers.list.find((x) => x.id === srv));
  const srvState = $derived<ServerState>(entry?.state ?? 'ok');
  let pickOpen = $state(false);
  let pickEl = $state<HTMLElement | null>(null);
  /** The menu of the servers closes on a press outside it and on Escape. */
  function away(e: MouseEvent): void {
    if (pickOpen && pickEl && !pickEl.contains(e.target as Node)) pickOpen = false;
  }
  function escape(e: KeyboardEvent): void {
    if (pickOpen && e.key === 'Escape') pickOpen = false;
  }
  const dot: Record<ServerState, string> = { ok: '', login: 'warn', wait: 'warn', down: 'off', pin: 'crit' };
  const isAdmin = $derived((rightsOn(srv)?.role ?? session.role ?? 'admin') === 'admin');
  // with several servers "Application" stands on its own above them
  const sections = $derived(SETTINGS_SECTIONS.filter((s) => (isAdmin || !s.admin) && !(many && s.id === 'app')));
  const current = $derived(section === 'about' || section === 'app' || sections.some((s) => s.id === section) ? section : many ? 'profile' : 'app');
  /** The page is one of the server (not of this computer). */
  const ofServer = $derived(current !== 'app' && current !== 'about');

  // the search of the list: by the name of a section; a group with nothing left is hidden
  let q = $state('');
  const matches = (id: SettingsSection, needle: string): boolean =>
    [t(`st.settings.section.${id}`), ...(SETTINGS_INDEX[id] ?? []).map((k) => t(k)).filter((x, i) => x !== (SETTINGS_INDEX[id] ?? [])[i])].some((x) => x.toLowerCase().includes(needle));
  const found = $derived(q.trim() ? sections.filter((s) => matches(s.id, q.trim().toLowerCase())) : sections);
  const groups = $derived(grouped(found));
  const groupsAll = $derived(grouped(sections));

  // the counters at the names of the sections: clients that wait for an approval, an update of the server
  let counts = $state<Record<string, number>>({});
  async function loadCounts(): Promise<void> {
    if (!isAdmin) return;
    try {
      const [d, u] = await Promise.all([api.devices(), api.updates()]);
      const next: Record<string, number> = {};
      if (d.pending > 0) next.devices = d.pending;
      if (u.server.available && u.server.available !== u.server.current) next.updates = 1;
      counts = next;
    } catch {
      // optional
    }
  }

  async function refresh(): Promise<void> {
    try {
      session = await api.me();
    } catch {
      // the session may have ended: the next call says so
    }
  }
  /** Another server becomes the one the sections are of: the calls of the window go to it, and the sections start over. */
  async function selectServer(id: string): Promise<void> {
    pickOpen = false;
    if (id === srv) return;
    srv = id;
    setActiveServer(id);
    focusMe(id);
    counts = {};
    lost = false;
    if (servers.list.find((x) => x.id === id)?.state !== 'ok') return;
    try {
      session = await api.me();
      setMe(session, id);
      setServerState(id, 'ok');
    } catch (e) {
      setServerState(id, stateOfError(e));
      return;
    }
    void loadCounts();
  }
  onMount(() => {
    // the other servers that are open: their state and the rights on them, for the button and for the sections
    for (const x of servers.list) if (x.id !== srv && x.open) void checkServer(x.id, (me) => setMe(me, x.id));
    document.title = `${t('st.settings.window')} · Linager`;
    void loadCounts();
    const timer = setInterval(() => void loadCounts(), 30000);
    return () => clearInterval(timer);
  });
</script>

<svelte:window onmousedown={away} onkeydown={escape} />

<div class="set">
  <nav class="set-nav" aria-label={t('st.settings.nav')}>
    <!-- above the search and outside the list: the server stays in sight while the sections scroll -->
    {#if many}
      <div class="set-srv" bind:this={pickEl}>
        <button class="sv-pill" type="button" aria-expanded={pickOpen} aria-haspopup="menu" title={entry ? `${t('srv.menu.one')}: ${entry.title}` : t('srv.menu.title')} onclick={() => (pickOpen = !pickOpen)}><i class="dot {dot[srvState]}"></i><span class="nm">{entry?.title ?? ''}</span><Icon name="chevrons-up-down" size={13} /></button>
        {#if pickOpen}
          <div class="sv-menu" role="menu">
            {#each servers.list as s (s.id)}
              <div class="sv-row" class:cur={s.id === srv}>
                <button class="sv-main" type="button" onclick={() => void selectServer(s.id)}>
                  <i class="dot {dot[s.state]}"></i>
                  <span class="t1"><b>{s.title}</b><small>{t(`srv.state.${s.state}`)}{#if rightsOn(s.id)} · {t(`st.users.role.${rightsOn(s.id)?.role}`)}{/if}</small></span>
                  {#if s.id === srv}<Icon name="check" size={15} />{/if}
                </button>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {/if}
    <span class="field set-q"><Icon name="search" size={14} /><input type="search" autocomplete="off" spellcheck="false" placeholder={t('st.settings.search')} aria-label={t('st.settings.search')} bind:value={q} /></span>
    <!-- only the list scrolls: the copyright and "About" stay at the foot -->
    <div class="set-menu">
      {#if many}
        <h2>{t('st.settings.thisComputer')}</h2>
        <button class="sn" type="button" title={t('st.settings.section.app')} aria-current={current === 'app'} onclick={() => (section = 'app')}><Icon name="sliders-horizontal" size={15} /><span class="t">{t('st.settings.section.app')}</span></button>
        <h2 class="set-srvh">{t('srv.menu.one')}{#if entry}<span class="dim">: {entry.title}</span>{/if}</h2>
      {/if}
      {#each groups as g, gi (g.group)}
        {#if !many || gi > 0}<h2>{t(groupsAll.length > 1 ? `st.settings.group.${g.group}` : 'st.settings.title')}</h2>{/if}
        {#each g.sections as s (s.id)}
          <button class="sn" type="button" title={t(`st.settings.section.${s.id}`)} aria-current={current === s.id} onclick={() => (section = s.id)}><Icon name={s.icon} size={15} /><span class="t">{t(`st.settings.section.${s.id}`)}</span>{#if counts[s.id]}<i class="cnt {s.id === 'updates' ? 'info' : ''}">{counts[s.id]}</i>{/if}</button>
        {/each}
      {:else}
        <p class="set-none">{t('st.settings.none')}</p>
      {/each}
    </div>
    <div class="set-foot"><span class="t">w/ ❤️ by bolgov0zero</span></div>
    <button class="sn set-about" type="button" title={t('about.title')} aria-current={current === 'about'} onclick={() => (section = 'about')}><Icon name="info" size={15} /><span class="t">{t('about.title')}</span></button>
  </nav>
  <div class="set-body">
    {#if lost}<div class="err" role="alert" style="margin-bottom:12px">{t('st.settings.lost')}</div>{/if}
    {#if many && ofServer && srvState !== 'ok'}
      <div class="empty big"><Icon name={srvState === 'down' || srvState === 'pin' ? 'wifi-off' : 'lock'} size={28} /><h3>{entry?.title}: {t(`srv.state.${srvState}`)}</h3><p>{t('st.settings.offline')}</p></div>
    {:else}
    {#key `${current}/${srv}`}
      {#if current === 'app'}<AppSection />
      {:else if current === 'about'}<AboutSection />
      {:else if current === 'profile'}<ProfileSection {session} onrefresh={refresh} onauthlost={() => (lost = true)} />
      {:else if current === 'users'}<UsersSection onauthlost={() => (lost = true)} />
      {:else if current === 'access'}<AccessSection onauthlost={() => (lost = true)} />
      {:else if current === 'devices'}<DevicesSection onauthlost={() => (lost = true)} />
      {:else if current === 'connection'}<ConnectionSection onauthlost={() => (lost = true)} />
      {:else if current === 'certificates'}<CertificatesSection onauthlost={() => (lost = true)} />
      {:else if current === 'server'}<ServerSection onauthlost={() => (lost = true)} />
      {:else if current === 'metrics'}<MetricsSection onauthlost={() => (lost = true)} />
      {:else if current === 'warnings'}<WarningsSection onauthlost={() => (lost = true)} />
      {:else if current === 'updates'}<UpdatesSection />
      {:else if current === 'audit'}<AuditSection />
      {:else if current === 'snippets'}<SnippetsSection onauthlost={() => (lost = true)} />
      {:else if current === 'folders'}<FoldersSection onauthlost={() => (lost = true)} />
      {:else if current === 'tags'}<TagsSection onauthlost={() => (lost = true)} />
      {:else if current === 'quicksupport'}<QuickSupportSection onauthlost={() => (lost = true)} />{/if}
    {/key}
    {/if}
  </div>
</div>

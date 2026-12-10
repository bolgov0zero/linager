<script lang="ts">
  import Icon from '../Icon.svelte';
  import { onMount } from 'svelte';
  import { api, type Session } from '../api';
  import { t } from '../i18n.svelte';
  import AboutSection from '../settings/AboutSection.svelte';
  import AppSection from '../settings/AppSection.svelte';
  import FoldersSection from '../settings/FoldersSection.svelte';
  import TagsSection from '../settings/TagsSection.svelte';
  import QuickSupportSection from '../settings/QuickSupportSection.svelte';
  import ProfileSection from '../settings/ProfileSection.svelte';
  import { grouped, isSection, SETTINGS_SECTIONS, type SettingsSection } from '../settings/sections';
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

  const isAdmin = $derived((session.role ?? 'admin') === 'admin');
  const sections = $derived(SETTINGS_SECTIONS.filter((s) => isAdmin || !s.admin));
  const current = $derived(section === 'about' || sections.some((s) => s.id === section) ? section : 'app');

  const groups = $derived(grouped(sections));

  async function refresh(): Promise<void> {
    try {
      session = await api.me();
    } catch {
      // the session may have ended: the next call says so
    }
  }
  onMount(() => {
    document.title = `${t('st.settings.window')} · Linager`;
  });
</script>

<div class="set">
  <nav class="set-nav" aria-label={t('st.settings.nav')}>
    <!-- only the list scrolls: the copyright and "About" stay at the foot -->
    <div class="set-menu">
      {#each groups as g (g.group)}
        <h2>{t(groups.length > 1 ? `st.settings.group.${g.group}` : 'st.settings.title')}</h2>
        {#each g.sections as s (s.id)}
          <button class="sn" type="button" aria-current={current === s.id} onclick={() => (section = s.id)}><Icon name={s.icon} size={15} /><span>{t(`st.settings.section.${s.id}`)}</span></button>
        {/each}
      {/each}
    </div>
    <div class="set-foot">w/ ❤️ by bolgov0zero</div>
    <button class="sn set-about" type="button" aria-current={current === 'about'} onclick={() => (section = 'about')}><Icon name="info" size={15} /><span>{t('about.title')}</span></button>
  </nav>
  <div class="set-body">
    {#if lost}<div class="err" role="alert" style="margin-bottom:12px">{t('st.settings.lost')}</div>{/if}
    {#key current}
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
  </div>
</div>

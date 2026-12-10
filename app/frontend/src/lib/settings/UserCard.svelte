<script lang="ts">
  import { onMount } from 'svelte';
  import { api, qsApi, type Group, type QSTagRow, type Role, type ServerCard, type TagRow, type UserRow, type WebResource } from '../api';
  import { subtreeIds } from '../folders';
  import Icon from '../Icon.svelte';
  import { i18n, t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import Switch from '../Switch.svelte';
  import { tagColor } from '../tag-colors';
  import { CONNECT_MODULES, draftOf, needsConnection, visibleDevices, type StepId } from './access-model';

  // The card of a user: who it is, what they may reach (a row for each step of the window "Role and access", which opens at that
  // step), how they sign in and what can be done with the account.
  let { user, busy, onclose, onedit, onpassword, onreset2fa, ontoggle, ondelete, onnotify }: { user: UserRow; busy: boolean; onclose: () => void; onedit: (step: StepId) => void; onpassword: () => void; onreset2fa: () => void; ontoggle: () => void; ondelete: () => void; onnotify: () => void } = $props();

  let servers = $state<ServerCard[]>([]);
  let groups = $state<Group[]>([]);
  let tags = $state<TagRow[]>([]);
  let web = $state<WebResource[]>([]);
  let qsTags = $state<QSTagRow[]>([]);
  let loaded = $state(false);

  // the names behind the ids of the access lists; one that cannot be read leaves its number
  onMount(() => {
    void Promise.all([
      api.dashboard().then((x) => (servers = x.items)),
      api.groups().then((x) => (groups = x)),
      api.tags().then((x) => (tags = x.tags)),
      api.webList().then((x) => (web = x)),
      qsApi.tags().then((x) => (qsTags = x.tags)),
    ].map((p) => p.catch(() => undefined))).then(() => (loaded = true));
  });

  const role = $derived(user.role as Role);
  const draft = $derived(draftOf(role, user.access));
  const seen = $derived(visibleDevices(draft, groups, servers).length);
  const initials = $derived((user.name || user.login).split(/\s+/).map((p) => [...p][0] ?? '').slice(0, 2).join('').toUpperCase());
  const day = $derived(new Date(user.created_at).toLocaleDateString(i18n.locale));

  const MODULE_ICON: Record<string, string> = { terminal: 'terminal', desktop: 'monitor', assistant: 'life-buoy', assistant_view: 'eye', files: 'folder', processes: 'cpu', services: 'list-checks', users: 'users', logs: 'scroll-text', apt: 'circle-arrow-up', disk: 'hard-drive', network: 'network', firewall: 'shield', security: 'shield-check', docker: 'container', virt: 'boxes', programs: 'package' };
  const modName = (m: string): string => (m === 'virt' ? t('sp.virt') : m === 'assistant_view' ? t('st.acc.modname.assistant_view') : t(`st.users.mod.${m}`));
  // the ways to connect first, in the order of the choice, then the rest
  const connect = $derived(CONNECT_MODULES.filter((m) => draft.modules.includes(m)));
  const rest = $derived(draft.modules.filter((m) => !CONNECT_MODULES.includes(m)));

  const under = (id: number): number => { const ids = subtreeIds(groups, id); return servers.filter((s) => s.group_id != null && ids.has(s.group_id)).length; };
  const tagged = (id: number): number => servers.filter((s) => s.tag_items?.some((x) => x.id === id)).length;
  /** A long list of single devices is cut: the window "Role and access" has them all. */
  const SINGLES = 10;
  const nothing = $derived(draft.groups.length + draft.tags.length + draft.servers.length === 0);

  const stats = $derived.by((): { step: StepId; value: string | number; label: string }[] => {
    const out: { step: StepId; value: string | number; label: string }[] = [{ step: 'devices', value: loaded ? seen : '…', label: t('st.ax.step.devices') }];
    if (role === 'operator') {
      out.push({ step: 'modules', value: draft.modules.length, label: t('st.ax.step.modules') });
      out.push({ step: 'web', value: draft.web.length, label: t('st.ax.step.web') });
      out.push({ step: 'qs', value: t(draft.qs ? 'st.uc.on' : 'st.uc.off'), label: t('st.ax.step.qs') });
    }
    return out;
  });
  const quiet = (v: string | number): boolean => v === 0 || v === t('st.uc.off');
</script>

{#snippet row(step: StepId, icon: string, aside: string, warn: boolean, body: import('svelte').Snippet)}
  <button class="uc-row" type="button" onclick={() => onedit(step)}>
    <span class="uc-ico" class:warn><Icon name={icon} size={16} /></span>
    <span class="uc-tx"><b>{t(`st.ax.step.${step}`)}{#if aside}<em>{aside}</em>{/if}</b>{@render body()}</span>
    <Icon name="chevron-right" size={14} />
  </button>
{/snippet}
{#snippet sectionsBody()}
  <span class="uc-chips">
    {#if role === 'operator'}<span class="uc-chip main"><Icon name="terminal" size={12} />{t('nav.console')}</span>{/if}
    {#if role === 'auditor' || draft.devices}<span class="uc-chip main"><Icon name="computer" size={12} />{t('nav.dashboard')}</span>{/if}
  </span>
{/snippet}
{#snippet devicesBody()}
  {#if nothing}<small class="warn">{t('st.ax.sum.none')}</small>
  {:else}
    <span class="uc-chips">
      {#each draft.groups as id (id)}<span class="uc-chip"><Icon name="folder" size={12} />{groups.find((g) => g.id === id)?.name ?? `#${id}`}{loaded ? ` · ${under(id)}` : ''}</span>{/each}
      {#each draft.tags as id (id)}{@const tag = tags.find((x) => x.id === id)}<span class="uc-chip tc-{tagColor(tag?.color)}"><s></s>{tag?.name ?? `#${id}`}{loaded ? ` · ${tagged(id)}` : ''}</span>{/each}
      {#each draft.servers.slice(0, SINGLES) as id (id)}<span class="uc-chip"><Icon name="monitor" size={12} />{servers.find((x) => x.id === id)?.name ?? '…'}</span>{/each}
      {#if draft.servers.length > SINGLES}<span class="uc-chip">{t('st.uc.more', { n: draft.servers.length - SINGLES })}</span>{/if}
    </span>
  {/if}
{/snippet}
{#snippet modulesBody()}
  {#if draft.modules.length === 0}<small class="warn">{t('st.ax.sum.needConnect')}</small>
  {:else}
    <span class="uc-chips">
      {#each connect as m (m)}<span class="uc-chip main"><Icon name={MODULE_ICON[m] ?? 'blocks'} size={12} />{modName(m)}</span>{/each}
      {#each rest as m (m)}<span class="uc-chip"><Icon name={MODULE_ICON[m] ?? 'blocks'} size={12} />{modName(m)}</span>{/each}
    </span>
    {#if needsConnection(draft)}<small class="warn">{t('st.ax.sum.needConnect')}</small>{/if}
  {/if}
{/snippet}
{#snippet webBody()}
  {#if draft.web.length === 0}<small>{t('st.ax.sum.noWeb')}</small>
  {:else}
    <span class="uc-chips">
      {#each draft.web as id (id)}{@const r = web.find((x) => x.id === id)}<span class="uc-chip"><Icon name={r?.icon ?? 'globe'} size={12} />{r?.name ?? `#${id}`}</span>{/each}
    </span>
  {/if}
{/snippet}
{#snippet qsBody()}
  {#if !draft.qs}<small>{t('qs.access.off')}</small>
  {:else if draft.qsTags.length === 0}<small class="warn">{t('st.uc.qsNoTags')}</small>
  {:else}
    <span class="uc-chips">
      {#each draft.qsTags as id (id)}{@const tag = qsTags.find((x) => x.id === id)}<span class="uc-chip tc-{tagColor(tag?.color)}"><s></s>{tag?.name ?? `#${id}`}</span>{/each}
    </span>
  {/if}
{/snippet}

<Modal title={user.name || user.login} {onclose} cls="uc">
  {#snippet head()}
    <span class="uc-who">
      <span class="who-av uc-av" class:mute={user.disabled}>{initials}</span>
      <span>
        <b>{user.name || user.login}<span class="badge {role === 'admin' ? 'b-info' : 'b-mute'}">{t(`st.users.role.${role}`)}</span>{#if user.current}<span class="badge b-info">{t('st.users.you')}</span>{/if}{#if user.disabled}<span class="badge b-warn">{t('st.users.disabled')}</span>{/if}</b>
        <small><span class="mono">{user.login}</span> · {t('st.users.created', { date: day })}</small>
      </span>
    </span>
  {/snippet}

  <div class="uc-body">
    <div class="uc-col">
      {#if user.disabled}<div class="warnbox warn">{t('st.uc.disabledNote')}</div>{/if}
      <div class="uc-h"><span>{t('st.users.col.access')}</span><span class="grow"></span>{#if !user.current}<button class="btn sm primary" type="button" onclick={() => onedit('review')}><Icon name="pencil" size={13} />{t('st.users.change')}</button>{/if}</div>
      {#if role === 'admin'}
        <div class="uc-full"><Icon name="shield-check" size={30} /><b>{t('st.uc.full')}</b><small>{t('st.uc.fullText')}</small></div>
      {:else}
        <div class="uc-stats" style="grid-template-columns:repeat({stats.length},minmax(0,1fr))">
          {#each stats as s (s.step)}<button type="button" class="uc-stat" onclick={() => onedit(s.step)}><b class:dim={quiet(s.value)}>{s.value}</b><span>{s.label}</span></button>{/each}
        </div>
        <div class="uc-rows">
          {@render row('sections', 'layout-grid', '', false, sectionsBody)}
          {@render row('devices', 'computer', loaded ? t('st.uc.visible', { n: seen }) : '', nothing, devicesBody)}
          {#if role === 'operator'}
            {@render row('modules', 'blocks', '', needsConnection(draft), modulesBody)}
            {@render row('web', 'waypoints', '', false, webBody)}
            {@render row('qs', 'life-buoy', '', draft.qs && draft.qsTags.length === 0, qsBody)}
          {/if}
        </div>
      {/if}
    </div>

    <div class="uc-col uc-side">
      <div class="uc-h"><span>{t('st.users.security')}</span></div>
      {#if user.current}
        <p class="uc-note">{t('st.users.selfHint')}</p>
      {:else}
        <div>
          <div class="uc-set"><div class="l"><span>{t('st.users.passwordName')}</span><button class="btn sm" type="button" onclick={onpassword}><Icon name="key-round" size={13} />{t('st.users.reset')}</button></div><small>{t('st.uc.passwordNote')}</small></div>
          <div class="uc-set">
            <div class="l"><span>{t('st.users.totpName')}</span>{#if user.totp_enabled}<button class="btn sm" type="button" disabled={busy} onclick={onreset2fa}>{t('st.users.reset2fa')}</button>{:else}<span class="badge b-warn">{t('st.uc.totpOffBadge')}</span>{/if}</div>
            <small>{user.totp_enabled ? t('st.uc.totpCodes', { n: user.recovery_left }) : t('st.users.totpOff')}</small>
          </div>
          {#if role !== 'auditor'}
            <div class="uc-set"><div class="l"><span>{t('st.users.notify')}</span><Switch checked={user.notify ?? false} label={t('st.users.notify')} disabled={busy} onflip={onnotify} /></div><small>{t('st.uc.notifyNote')}</small></div>
          {/if}
        </div>
        <div class="uc-account">
          <button class="btn" type="button" disabled={busy} onclick={ontoggle}><Icon name={user.disabled ? 'lock-open' : 'lock'} size={14} />{user.disabled ? t('st.users.enable') : t('st.users.disable')}</button>
          <button class="btn danger" type="button" disabled={busy} onclick={ondelete}><Icon name="trash-2" size={14} />{t('st.uc.delete')}</button>
        </div>
      {/if}
    </div>
  </div>
</Modal>

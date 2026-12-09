<script lang="ts">
  import { api, qsApi, type Group, type QSTagRow, type Role, type ServerCard, type TagRow, type UserAccess, type WebResource } from '../api';
  import { subtreesOf } from '../folders';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import AccessModulesModal from './AccessModulesModal.svelte';
  import AccessQSModal from './AccessQSModal.svelte';
  import AccessServersModal from './AccessServersModal.svelte';
  import AccessTagsModal from './AccessTagsModal.svelte';
  import AccessWebModal from './AccessWebModal.svelte';

  let { role = $bindable(), access = $bindable() }: { role: Role; access: UserAccess } = $props();

  let serversOpen = $state(false);
  let modulesOpen = $state(false);
  let tagsOpen = $state(false);
  let webOpen = $state(false);
  let webList = $state<WebResource[]>([]);
  let tags = $state<TagRow[]>([]);
  let servers = $state<ServerCard[]>([]);
  let groups = $state<Group[]>([]);
  let loadError = $state(false);

  const ROLES: Role[] = ['admin', 'operator', 'auditor'];
  let qsOpen = $state(false);
  let qsTags = $state<QSTagRow[]>([]);
  const qsOn = $derived(access.modules.includes('quicksupport'));
  const moduleCount = $derived(access.modules.filter((m) => m !== 'quicksupport').length);
  async function openQS(): Promise<void> {
    loadError = false;
    try {
      qsTags = (await qsApi.tags()).tags;
      qsOpen = true;
    } catch {
      loadError = true;
    }
  }
  async function openTags(): Promise<void> {
    loadError = false;
    try {
      tags = (await api.tags()).tags;
      tagsOpen = true;
    } catch {
      loadError = true;
    }
  }
  async function openWeb(): Promise<void> {
    loadError = false;
    try {
      webList = await api.webList(); // the administrator who edits sees every resource
      webOpen = true;
    } catch {
      loadError = true;
    }
  }
  const covered = $derived(subtreesOf(groups, access.groups));
  const serverCount = $derived(new Set([...access.servers, ...servers.filter((s) => s.group_id != null && covered.has(s.group_id)).map((s) => s.id)]).size || access.servers.length);

  async function openServers(): Promise<void> {
    loadError = false;
    try {
      const [d, g] = await Promise.all([api.dashboard(), api.groups()]);
      servers = d.items;
      groups = g;
      serversOpen = true;
    } catch {
      loadError = true;
    }
  }
</script>

<div class="mdl-stack">
  <div class="d-sec">
    <h5>{t('st.users.role')}</h5>
    <div class="role-cards">
      {#each ROLES as r (r)}
        <button class="optc" type="button" aria-pressed={role === r} onclick={() => (role = r)}><b>{t(`st.users.role.${r}`)}</b><small>{t(`st.users.roleShort.${r}`)}</small></button>
      {/each}
    </div>
  </div>
  <p class="dim">{t(`st.users.roleHint.${role}`)}</p>
  {#if role !== 'admin'}
    <div class="pick-rows">
      {@render pick('server', t('st.acc.servers.button'), serverCount, () => void openServers())}
      {@render pick('tag', t('st.acc.tags.button'), access.tags.length, () => void openTags())}
      {#if role === 'operator'}
        {@render pick('waypoints', t('st.acc.web.button'), access.web.length, () => void openWeb())}
        {@render pick('blocks', t('st.acc.modules.button'), moduleCount, () => (modulesOpen = true))}
        <div class="pick-row">
          <Icon name="life-buoy" size={16} />
          <span class="two-l"><b>Quick Support</b><small>{!qsOn ? t('qs.access.off') : access.qs_tags.length > 0 ? t('qs.access.onTags', { n: access.qs_tags.length }) : t('qs.access.onNone')}</small></span>
          <button class="btn sm" type="button" onclick={() => void openQS()}>{t('st.users.pick')}</button>
        </div>
      {/if}
    </div>
    {#if loadError}<div class="err" role="alert">{t('common.genericError')}</div>{/if}
  {/if}
</div>

{#snippet pick(icon: string, title: string, n: number, open: () => void)}
  <div class="pick-row">
    <Icon name={icon} size={16} />
    <span class="two-l"><b>{title}</b><small>{n > 0 ? t('st.users.picked', { n }) : t('st.users.pickedNone')}</small></span>
    <button class="btn sm" type="button" onclick={open}>{t('st.users.pick')}</button>
  </div>
{/snippet}

{#if serversOpen}
  <AccessServersModal {servers} {groups} selectedServers={access.servers} selectedGroups={access.groups} onsave={(s, g) => { access = { ...access, servers: s, groups: g }; serversOpen = false; }} onclose={() => (serversOpen = false)} />
{/if}
{#if tagsOpen}
  <AccessTagsModal {tags} selected={access.tags} onsave={(v) => { access = { ...access, tags: v }; tagsOpen = false; }} onclose={() => (tagsOpen = false)} />
{/if}
{#if webOpen}
  <AccessWebModal resources={webList} selected={access.web} onsave={(w) => { access = { ...access, web: w }; webOpen = false; }} onclose={() => (webOpen = false)} />
{/if}
{#if qsOpen}
  <AccessQSModal tags={qsTags} on={qsOn} selected={access.qs_tags} onsave={(on, v) => { access = { ...access, qs_tags: v, modules: [...access.modules.filter((m) => m !== 'quicksupport'), ...(on ? ['quicksupport'] : [])] }; qsOpen = false; }} onclose={() => (qsOpen = false)} />
{/if}
{#if modulesOpen}
  <AccessModulesModal selected={access.modules} onsave={(m) => { access = { ...access, modules: m }; modulesOpen = false; }} onclose={() => (modulesOpen = false)} />
{/if}

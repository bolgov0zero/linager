<script lang="ts">
  import { api, type Group, type Role, type ServerCard, type TagRow, type UserAccess, type WebResource } from '../api';
  import CustomSelect from '../CustomSelect.svelte';
  import { subtreesOf } from '../folders';
  import { t } from '../i18n.svelte';
  import AccessModulesModal from './AccessModulesModal.svelte';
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

  const roles = $derived((['admin', 'operator', 'auditor'] as Role[]).map((r) => ({ v: r, t: t(`st.users.role.${r}`) })));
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
  <div class="fl"><span>{t('st.users.role')}</span><CustomSelect value={role} options={roles} onchange={(v) => (role = v as Role)} /></div>
  <p class="dim">{t(`st.users.roleHint.${role}`)}</p>
  {#if role !== 'admin'}
    <div class="row">
      <button class="btn" type="button" onclick={() => void openServers()}>{t('st.acc.servers.button')} <span class="dim">{serverCount}</span></button>
      <button class="btn" type="button" onclick={() => void openTags()}>{t('st.acc.tags.button')} <span class="dim">{access.tags.length}</span></button>
      {#if role === 'operator'}<button class="btn" type="button" onclick={() => void openWeb()}>{t('st.acc.web.button')} <span class="dim">{access.web.length}</span></button>{/if}
      {#if role === 'operator'}<button class="btn" type="button" onclick={() => (modulesOpen = true)}>{t('st.acc.modules.button')} <span class="dim">{access.modules.length}</span></button>{/if}
    </div>
    {#if loadError}<div class="err" role="alert">{t('common.genericError')}</div>{/if}
  {/if}
</div>

{#if serversOpen}
  <AccessServersModal {servers} {groups} selectedServers={access.servers} selectedGroups={access.groups} onsave={(s, g) => { access = { ...access, servers: s, groups: g }; serversOpen = false; }} onclose={() => (serversOpen = false)} />
{/if}
{#if tagsOpen}
  <AccessTagsModal {tags} selected={access.tags} onsave={(v) => { access = { ...access, tags: v }; tagsOpen = false; }} onclose={() => (tagsOpen = false)} />
{/if}
{#if webOpen}
  <AccessWebModal resources={webList} selected={access.web} onsave={(w) => { access = { ...access, web: w }; webOpen = false; }} onclose={() => (webOpen = false)} />
{/if}
{#if modulesOpen}
  <AccessModulesModal selected={access.modules} onsave={(m) => { access = { ...access, modules: m }; modulesOpen = false; }} onclose={() => (modulesOpen = false)} />
{/if}

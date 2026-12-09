<script lang="ts">
  import { onMount } from 'svelte';
  import { api, ApiError, qsApi, type Role, type UserAccess, type UserRow } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import { isUnauthorized } from '../errors';
  import Icon from '../Icon.svelte';
  import { i18n, t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import SearchField from '../SearchField.svelte';
  import Switch from '../Switch.svelte';
  import { showToast } from '../toast';
  import AccessEditor from './AccessEditor.svelte';

  let { onauthlost }: { onauthlost: () => void } = $props();

  const empty = (): UserAccess => ({ servers: [], groups: [], tags: [], modules: [], web: [], qs_tags: [] });
  type RoleFilter = 'all' | Role;
  const FILTERS: RoleFilter[] = ['all', 'admin', 'operator', 'auditor'];

  let users = $state<UserRow[]>([]);
  let loaded = $state(false);
  let failed = $state(false);
  let q = $state('');
  let roleFilter = $state<RoleFilter>('all');

  let adding = $state(false);
  let newLogin = $state('');
  let newName = $state('');
  let newNotify = $state(false);
  let newPassword = $state('');
  let newRole = $state<Role>('admin');
  let newAccess = $state<UserAccess>(empty());
  let addError = $state('');

  /** The user whose dialog is open; the record itself is read from the list, so a change shows at once. */
  let openId = $state<number | null>(null);
  const opened = $derived(users.find((u) => u.id === openId) ?? null);
  /** Changing the name, the role and the access of an existing user. */
  let editing = $state<{ user: UserRow; name: string; role: Role; access: UserAccess } | null>(null);
  let pwFor = $state<UserRow | null>(null);
  let resetPw = $state('');
  let actionError = $state('');
  let busy = $state(false);

  /** The names behind the ids of the access lists, read when the first user is opened. */
  let names = $state<{ servers: Map<string, string>; groups: Map<number, string>; tags: Map<number, string>; web: Map<number, string>; qs: Map<number, string> } | null>(null);
  async function loadNames(): Promise<void> {
    const [d, g, tags, web, qsTags] = await Promise.all([
      api.dashboard().then((x) => x.items).catch(() => []),
      api.groups().catch(() => []),
      api.tags().then((x) => x.tags).catch(() => []),
      api.webList().catch(() => []),
      qsApi.tags().then((x) => x.tags).catch(() => []),
    ]);
    names = {
      servers: new Map(d.map((x) => [x.id, x.name])),
      groups: new Map(g.map((x) => [x.id, x.name])),
      tags: new Map(tags.map((x) => [x.id, x.name])),
      web: new Map(web.map((x) => [x.id, x.name])),
      qs: new Map(qsTags.map((x) => [x.id, x.name])),
    };
  }

  async function load(): Promise<void> {
    try {
      users = (await api.users()).users;
      failed = false;
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
      else failed = true;
    } finally {
      loaded = true;
    }
  }
  onMount(() => void load());

  const shown = $derived(users.filter((u) => (roleFilter === 'all' || u.role === roleFilter) && (!q.trim() || `${u.name ?? ''} ${u.login}`.toLowerCase().includes(q.trim().toLowerCase()))));

  function errText(e: unknown): string {
    if (e instanceof ApiError) {
      if (e.status === 0) return t('st.common.networkError');
      if (e.status === 409) return e.code === 'this login is taken' ? t('st.users.loginTaken') : (e.code ?? t('common.genericError'));
      if (e.status === 422) return e.code ?? t('common.genericError');
    }
    return t('common.genericError');
  }
  const day = (iso: string): string => new Date(iso).toLocaleDateString(i18n.locale);
  const initials = (u: UserRow): string => (u.name || u.login).split(/\s+/).map((p) => p[0] ?? '').slice(0, 2).join('').toUpperCase();

  /** "1 server" or what an operator or an auditor sees, in one line. */
  function scope(u: UserRow): string {
    if (!u.access) return t('st.users.scopeAll');
    const parts = [
      u.access.servers.length ? t('st.users.nServers', { n: u.access.servers.length }) : '',
      u.access.groups.length ? t('st.users.nFolders', { n: u.access.groups.length }) : '',
      u.access.tags?.length ? t('st.users.nTags', { n: u.access.tags.length }) : '',
      u.access.modules.includes('quicksupport') ? 'Quick Support' : '',
    ].filter(Boolean);
    return parts.join(' · ') || t('st.users.scopeNone');
  }
  function rights(u: UserRow): string {
    if (u.role === 'admin') return t('st.users.allModules');
    if (u.role === 'auditor') return t('st.users.viewOnly');
    const n = u.access?.modules.filter((m) => m !== 'quicksupport').length ?? 0;
    return n ? t('st.users.nModules', { n }) : t('st.users.noModules');
  }

  async function create(): Promise<void> {
    if (busy) return;
    busy = true;
    addError = '';
    try {
      await api.userCreate(newLogin.trim(), newName.trim(), newPassword, newRole, newAccess, newNotify && newRole !== 'auditor');
      adding = false;
      showToast(t('st.users.createdToast'));
      await load();
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
      else addError = errText(e);
    } finally {
      busy = false;
    }
  }
  function startAdd(): void {
    newLogin = newName = newPassword = addError = '';
    newNotify = false;
    newRole = 'admin';
    newAccess = empty();
    adding = true;
  }
  function open(u: UserRow): void {
    openId = u.id;
    void loadNames();
  }

  function startEdit(user: UserRow): void {
    editing = { user, name: user.name ?? '', role: (user.role as Role) ?? 'admin', access: user.access ? { servers: [...user.access.servers], groups: [...user.access.groups], tags: [...(user.access.tags ?? [])], modules: [...user.access.modules], web: [...(user.access.web ?? [])], qs_tags: [...(user.access.qs_tags ?? [])] } : empty() };
    actionError = '';
  }
  async function saveEdit(): Promise<void> {
    const e = editing;
    if (!e || busy) return;
    busy = true;
    actionError = '';
    try {
      if (e.name.trim() !== (e.user.name ?? '')) await api.userRename(e.user.id, e.name.trim());
      // an auditor has no notice on the computer
      if (e.role === 'auditor' && e.user.notify) await api.userNotify(e.user.id, false);
      await api.userAccess(e.user.id, e.role, e.access);
      showToast(t('st.users.accessSaved'));
      editing = null;
      await load();
    } catch (err) {
      if (isUnauthorized(err)) onauthlost();
      else actionError = errText(err);
    } finally {
      busy = false;
    }
  }

  async function run(action: () => Promise<unknown>, done: string): Promise<boolean> {
    busy = true;
    try {
      await action();
      showToast(done);
      await load();
      return true;
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
      else showToast(errText(e));
      return false;
    } finally {
      busy = false;
    }
  }
  async function remove(u: UserRow): Promise<void> {
    if (!(await confirmAsk({ title: t('st.users.delete'), text: t('st.users.confirmDelete', { login: u.login }), ok: t('st.users.delete'), danger: true }))) return;
    if (await run(() => api.userDelete(u.id), t('st.users.deleted', { login: u.login }))) openId = null;
  }
  /** Turns an account off or on. Turning off ends its sessions and connections at once, so it is confirmed; the account itself stays. */
  async function toggleDisabled(u: UserRow): Promise<void> {
    if (u.disabled) return void (await run(() => api.userDisable(u.id, false), t('st.users.enabledDone', { login: u.login })));
    if (!(await confirmAsk({ title: t('st.users.disable'), text: t('st.users.confirmDisable', { login: u.login }), ok: t('st.users.disable'), danger: true }))) return;
    await run(() => api.userDisable(u.id, true), t('st.users.disabledDone', { login: u.login }));
  }
  const toggleNotify = (u: UserRow): Promise<boolean> => run(() => api.userNotify(u.id, !u.notify), t('st.users.accessSaved'));
  async function reset2fa(u: UserRow): Promise<void> {
    if (!(await confirmAsk({ title: t('st.users.reset2fa'), text: t('st.users.confirmReset2fa', { login: u.login }), ok: t('st.users.reset2fa'), danger: true }))) return;
    await run(() => api.userReset2fa(u.id), t('st.users.reset2faDone'));
  }
  async function setPassword(): Promise<void> {
    const u = pwFor;
    if (!u || !resetPw || busy) return;
    busy = true;
    actionError = '';
    try {
      await api.userSetPassword(u.id, resetPw);
      showToast(t('st.users.passwordSet'));
      pwFor = null;
      resetPw = '';
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
      else actionError = errText(e);
    } finally {
      busy = false;
    }
  }
</script>

<div class="set-sec users">
  <h3>{t('st.users.title')}</h3>
  <p class="dim">{t('st.users.hint')}</p>
  <div class="row wrapr">
    <SearchField placeholder={t('st.users.search')} bind:value={q} />
    <div class="seg sm">{#each FILTERS as f (f)}<button type="button" aria-pressed={roleFilter === f} onclick={() => (roleFilter = f)}>{t(`st.users.filter.${f}`)}</button>{/each}</div>
    <span class="grow"></span>
    <button class="btn primary" type="button" onclick={startAdd}><Icon name="user-plus" size={14} />{t('st.users.add')}</button>
  </div>

  {#if failed}<div class="err" role="alert">{t('st.users.loadFailed')}</div>
  {:else if !loaded}<p class="dim">{t('dash.loading')}</p>
  {:else}
    <div class="panel flush"><table class="tbl rows tall">
      <thead><tr><th>{t('st.users.col.user')}</th><th style="width:128px">{t('st.users.role')}</th><th style="width:26%">{t('st.users.col.access')}</th><th style="width:92px">{t('st.users.col.security')}</th><th class="col-date" style="width:100px">{t('st.users.col.created')}</th><th style="width:40px"></th></tr></thead>
      <tbody>
        {#each shown as u (u.id)}
          <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
          <tr data-row class:off={u.disabled} tabindex="0" onclick={() => open(u)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), open(u))}>
            <td><span class="who"><span class="who-av" class:mute={u.disabled}>{initials(u)}</span><span class="two-l"><span><b>{u.name || u.login}</b>{#if u.current}<span class="badge b-info mini">{t('st.users.you')}</span>{/if}{#if u.disabled}<span class="badge b-warn mini">{t('st.users.disabled')}</span>{/if}</span><small class="mono">{u.login}</small></span></span></td>
            <td><span class="badge {u.role === 'admin' ? 'b-info' : 'b-mute'}">{t(`st.users.role.${u.role}`)}</span></td>
            <td><span class="two-l"><span>{scope(u)}</span><small>{rights(u)}</small></span></td>
            <td><span class="badge {u.totp_enabled ? 'b-ok' : 'b-mute'}">{u.totp_enabled ? t('st.users.2fa.on') : t('st.users.2fa.off')}</span></td>
            <td class="col-date dim">{day(u.created_at)}</td>
            <td class="end go"><Icon name="chevron-right" size={14} /></td>
          </tr>
        {:else}<tr><td colspan="6" class="dim">{t('st.users.empty')}</td></tr>{/each}
      </tbody>
    </table></div>
  {/if}
</div>

{#snippet chips(label: string, icon: string, list: string[])}
  {#if list.length}<dt>{label}</dt><dd class="chips-s">{#each list as name, i (i)}<span class="tag-s"><Icon name={icon} size={12} />{name}</span>{/each}</dd>{/if}
{/snippet}

{#if opened}
  {@const u = opened}
  <Modal title={u.name || u.login} onclose={() => (openId = null)}>
    <div class="chips-s"><span class="mono dim">{u.login}</span><span class="dim">· {t('st.users.created', { date: day(u.created_at) })}</span></div>
    <div class="chips-s">
      <span class="badge {u.role === 'admin' ? 'b-info' : 'b-mute'}">{t(`st.users.role.${u.role}`)}</span>
      <span class="badge {u.totp_enabled ? 'b-ok' : 'b-mute'}">{u.totp_enabled ? t('st.users.2fa.on') : t('st.users.2fa.off')}</span>
      {#if u.current}<span class="badge b-info">{t('st.users.you')}</span>{/if}
      {#if u.disabled}<span class="badge b-warn">{t('st.users.disabled')}</span>{/if}
    </div>
    <div class="d-sec">
      <div class="d-line"><h5>{t('st.users.col.access')}</h5>{#if !u.current}<button class="btn sm" type="button" onclick={() => startEdit(u)}><Icon name="pencil" size={13} />{t('st.users.change')}</button>{/if}</div>
      {#if !u.access}<p class="dim">{t('st.users.accessAll')}</p>
      {:else if !names}<p class="dim">{t('dash.loading')}</p>
      {:else if u.access.servers.length + u.access.groups.length + (u.access.tags?.length ?? 0) + u.access.modules.length + (u.access.web?.length ?? 0) === 0}<p class="dim">{t('st.users.scopeNone')}</p>
      {:else}
        <dl class="d-kv">
          {@render chips(t('st.acc.servers.button'), 'server', u.access.servers.map((id) => names!.servers.get(id) ?? id))}
          {@render chips(t('st.users.folders'), 'folder', u.access.groups.map((id) => names!.groups.get(id) ?? `#${id}`))}
          {@render chips(t('st.acc.tags.button'), 'tag', (u.access.tags ?? []).map((id) => names!.tags.get(id) ?? `#${id}`))}
          {@render chips(t('st.acc.web.button'), 'waypoints', (u.access.web ?? []).map((id) => names!.web.get(id) ?? `#${id}`))}
          {@render chips(t('st.acc.modules.button'), 'blocks', u.access.modules.filter((m) => m !== 'quicksupport').map((m) => t(`st.users.mod.${m}`)))}
          {#if u.access.modules.includes('quicksupport')}{@render chips('Quick Support', 'life-buoy', (u.access.qs_tags ?? []).length ? (u.access.qs_tags ?? []).map((id) => names!.qs.get(id) ?? `#${id}`) : [t('qs.access.onNone')])}{/if}
        </dl>
      {/if}
    </div>
    {#if u.current}
      <p class="dim">{t('st.users.selfHint')}</p>
    {:else}
      <div class="d-sec">
        <h5>{t('st.users.security')}</h5>
        <div class="d-line"><span class="two-l"><span>{t('st.users.passwordName')}</span><small>{t('st.users.passwordHint')}</small></span><button class="btn sm" type="button" onclick={() => { pwFor = u; resetPw = ''; actionError = ''; }}><Icon name="key-round" size={13} />{t('st.users.reset')}</button></div>
        <div class="d-line"><span class="two-l"><span>{t('st.users.totpName')}</span><small>{u.totp_enabled ? t('st.users.totpOn') : t('st.users.totpOff')}</small></span><button class="btn sm" type="button" disabled={busy || !u.totp_enabled} onclick={() => void reset2fa(u)}>{t('st.users.reset2fa')}</button></div>
        {#if u.role !== 'auditor'}
          <div class="d-line"><span class="two-l"><span>{t('st.users.notify')}</span><small>{t('st.users.notifyHint')}</small></span><Switch checked={u.notify ?? false} label={t('st.users.notify')} disabled={busy} onflip={() => void toggleNotify(u)} /></div>
        {/if}
      </div>
    {/if}
    {#snippet foot()}
      {#if !u.current}
        <button class="btn" type="button" disabled={busy} onclick={() => void toggleDisabled(u)}><Icon name={u.disabled ? 'lock-open' : 'lock'} size={14} />{u.disabled ? t('st.users.enable') : t('st.users.disable')}</button>
        <span class="spacer"></span>
        <button class="btn danger" type="button" disabled={busy} onclick={() => void remove(u)}><Icon name="trash-2" size={14} />{t('st.users.delete')}</button>
      {:else}<span class="spacer"></span><button class="btn" type="button" onclick={() => (openId = null)}>{t('common.close')}</button>{/if}
    {/snippet}
  </Modal>
{/if}

{#if adding}
  <Modal title={t('st.users.add')} onclose={() => (adding = false)}>
    <div class="two">
      <label class="fl"><span>{t('st.users.name')}</span><span class="field"><input autocomplete="off" maxlength="64" bind:value={newName} /></span></label>
      <label class="fl"><span>{t('st.users.login')}</span><span class="field"><input autocomplete="off" autocapitalize="none" spellcheck="false" bind:value={newLogin} /></span></label>
    </div>
    <label class="fl"><span>{t('st.users.password')}</span><span class="field"><input type="password" autocomplete="new-password" bind:value={newPassword} /></span></label>
    <AccessEditor bind:role={newRole} bind:access={newAccess} />
    {#if newRole !== 'auditor'}<label class="ck"><input type="checkbox" bind:checked={newNotify} /><span>{t('st.users.notify')}<br /><span class="dim">{t('st.users.notifyHint')}</span></span></label>{/if}
    {#if addError}<div class="err" role="alert">{addError}</div>{/if}
    {#snippet foot()}
      <span class="spacer"></span>
      <button class="btn" type="button" onclick={() => (adding = false)}>{t('common.cancel')}</button>
      <button class="btn primary" type="button" disabled={busy || !newName.trim() || !newLogin.trim() || !newPassword} onclick={() => void create()}>{t('st.users.create')}</button>
    {/snippet}
  </Modal>
{/if}

{#if editing}
  <Modal title={t('st.users.access')} onclose={() => (editing = null)}>
    <label class="fl"><span>{t('st.users.name')}</span><span class="field"><input autocomplete="off" maxlength="64" bind:value={editing.name} /></span></label>
    <AccessEditor bind:role={editing.role} bind:access={editing.access} />
    {#if actionError}<div class="err" role="alert">{actionError}</div>{/if}
    {#snippet foot()}
      <span class="spacer"></span>
      <button class="btn" type="button" onclick={() => (editing = null)}>{t('common.cancel')}</button>
      <button class="btn primary" type="button" disabled={busy} onclick={() => void saveEdit()}>{t('st.acc.apply')}</button>
    {/snippet}
  </Modal>
{/if}

{#if pwFor}
  <Modal title={t('st.users.newPassword', { login: pwFor.login })} onclose={() => (pwFor = null)}>
    <form class="mdl-stack" onsubmit={(e) => { e.preventDefault(); void setPassword(); }}>
      <label class="fl"><span>{t('st.users.password')}</span><span class="field"><input type="password" autocomplete="new-password" bind:value={resetPw} /></span></label>
      <p class="dim">{t('st.users.confirmPassword')}</p>
      {#if actionError}<div class="err" role="alert">{actionError}</div>{/if}
    </form>
    {#snippet foot()}
      <span class="spacer"></span>
      <button class="btn" type="button" onclick={() => (pwFor = null)}>{t('common.cancel')}</button>
      <button class="btn primary" type="button" disabled={busy || !resetPw} onclick={() => void setPassword()}>{t('st.users.reset')}</button>
    {/snippet}
  </Modal>
{/if}

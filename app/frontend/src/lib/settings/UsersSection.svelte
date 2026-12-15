<script lang="ts">
  import SetHead from './SetHead.svelte';
  import { onMount } from 'svelte';
  import { api, ApiError, type Role, type UserRow } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import { isUnauthorized } from '../errors';
  import Icon from '../Icon.svelte';
  import { i18n, t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import SearchField from '../SearchField.svelte';
  import { showToast } from '../toast';
  import AccessWizard from './AccessWizard.svelte';
  import UserCard from './UserCard.svelte';
  import type { StepId } from './access-model';

  let { onauthlost }: { onauthlost: () => void } = $props();

  type RoleFilter = 'all' | Role;
  const FILTERS: RoleFilter[] = ['all', 'admin', 'operator', 'auditor'];

  let users = $state<UserRow[]>([]);
  let loaded = $state(false);
  let failed = $state(false);
  let q = $state('');
  let roleFilter = $state<RoleFilter>('all');

  let adding = $state(false);

  /** The user whose dialog is open; the record itself is read from the list, so a change shows at once. */
  let openId = $state<number | null>(null);
  const opened = $derived(users.find((u) => u.id === openId) ?? null);
  /** The user whose role and access are being changed. */
  let editing = $state<UserRow | null>(null);
  let pwFor = $state<UserRow | null>(null);
  let resetPw = $state('');
  let actionError = $state('');
  let busy = $state(false);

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
    const modules = n ? t('st.users.nModules', { n }) : t('st.users.noModules');
    return u.access?.devices === false ? `${t('st.ax.sum.console')} · ${modules}` : modules;
  }

  /** The step of the window "Role and access" the card asked for. */
  let editStep = $state<StepId>('review');
  function edit(user: UserRow, step: StepId): void {
    editStep = step;
    editing = user;
  }
  async function saved(): Promise<void> {
    adding = false;
    editing = null;
    await load();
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
  <SetHead title={t('st.settings.section.users')} lead={t('st.settings.lead.users')}>
    <button class="btn primary" type="button" onclick={() => (adding = true)}><Icon name="user-plus" size={14} />{t('st.users.add')}</button>
  </SetHead>
  <div class="row wrapr">
    <SearchField placeholder={t('st.users.search')} bind:value={q} />
    <div class="seg sm">{#each FILTERS as f (f)}<button type="button" aria-pressed={roleFilter === f} onclick={() => (roleFilter = f)}>{t(`st.users.filter.${f}`)}</button>{/each}</div>
  </div>

  {#if failed}<div class="err" role="alert">{t('st.users.loadFailed')}</div>
  {:else if !loaded}<p class="dim">{t('dash.loading')}</p>
  {:else}
    <div class="panel flush"><table class="tbl rows tall">
      <thead><tr><th>{t('st.users.col.user')}</th><th style="width:150px">{t('st.users.role')}</th><th style="width:26%">{t('st.users.col.access')}</th><th style="width:130px">{t('st.users.col.security')}</th><th class="col-date" style="width:100px">{t('st.users.col.created')}</th><th style="width:40px"></th></tr></thead>
      <tbody>
        {#each shown as u (u.id)}
          <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
          <tr data-row class:off={u.disabled} tabindex="0" onclick={() => (openId = u.id)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), (openId = u.id))}>
            <td><span class="who"><span class="who-av r-{u.role}" class:mute={u.disabled}>{initials(u)}</span><span class="two-l"><span><b>{u.name || u.login}</b>{#if u.current}<span class="badge b-info mini">{t('st.users.you')}</span>{/if}{#if u.disabled}<span class="badge b-warn mini">{t('st.users.disabled')}</span>{/if}</span><small class="mono">{u.login}</small></span></span></td>
            <td><span class="badge {u.role === 'admin' ? 'b-info' : u.role === 'operator' ? 'b-teal' : 'b-vio'}">{t(`st.users.role.${u.role}`)}</span></td>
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

{#if opened}
  {@const u = opened}
  <UserCard user={u} {busy} onclose={() => (openId = null)} onedit={(step) => !u.current && edit(u, step)}
    onpassword={() => { pwFor = u; resetPw = ''; actionError = ''; }} onreset2fa={() => void reset2fa(u)} ontoggle={() => void toggleDisabled(u)} ondelete={() => void remove(u)} onnotify={() => void toggleNotify(u)} />
{/if}

{#if adding}
  <AccessWizard user={null} logins={users.map((u) => u.login.toLowerCase())} onclose={() => (adding = false)} onsaved={() => void saved()} {onauthlost} />
{/if}

{#if editing}
  <AccessWizard user={editing} logins={[]} start={editStep} onclose={() => (editing = null)} onsaved={() => void saved()} {onauthlost} />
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

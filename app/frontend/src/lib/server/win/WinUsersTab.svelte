<script lang="ts">
  import { visibleInterval } from '../../live';
  import { onMount } from 'svelte';
  import { winCall, type ServerDetail, type WinUser, type WinUsersState } from '../../api';
  import type { CtxItem } from '../../ContextMenu.svelte';
  import { confirmAsk } from '../../dialogs.svelte';
  import { errorText } from '../../errors';
  import { t } from '../../i18n.svelte';
  import Modal from '../../Modal.svelte';
  import { windowsSystemAccount, type AccountRow, type AccountSession } from '../users-view';
  import UsersView from '../UsersView.svelte';

  let { s }: { s: ServerDetail } = $props();
  const sid = $derived(s.id);

  let data = $state<WinUsersState | null>(null);
  let error = $state('');
  let busy = $state(false);
  let note = $state<{ text: string; bad: boolean } | null>(null);
  let noteTimer: ReturnType<typeof setTimeout> | undefined;
  type Dialog = { kind: 'add' } | { kind: 'password'; user: WinUser } | { kind: 'groups'; user: WinUser };
  let dialog = $state<Dialog | null>(null);
  let fName = $state('');
  let fFull = $state('');
  let fPass = $state('');
  let fGroups = $state<string[]>([]);
  const HOT = ['Administrators', 'Администраторы'];

  function say(text: string, bad = false): void {
    note = { text, bad };
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => (note = null), bad ? 8000 : 4000);
  }
  async function load(): Promise<void> {
    try {
      data = await winCall<WinUsersState>(sid, 'users', 'state');
      error = '';
    } catch (e) {
      error = errorText(e);
    }
  }
  onMount(() => {
    void load();
    const i = visibleInterval(() => void load(), 30_000);
    return () => clearInterval(i);
  });

  /** Runs an action (the confirmation the person gave goes with it). */
  async function act(action: string, params: Record<string, unknown>): Promise<void> {
    busy = true;
    try {
      await winCall(sid, 'users', action, params, true);
      dialog = null;
      await load();
    } catch (e) {
      say(errorText(e), true);
    } finally {
      busy = false;
    }
  }
  async function ask(text: string, danger: boolean, run: () => Promise<void>): Promise<void> {
    if (await confirmAsk({ title: t('win.confirm'), text, ok: t('win.confirm'), danger })) await run();
  }
  function openAdd(): void {
    fName = fFull = fPass = '';
    fGroups = data?.groups.includes('Users') ? ['Users'] : [];
    dialog = { kind: 'add' };
  }
  const toggleGroup = (g: string): void => {
    fGroups = fGroups.includes(g) ? fGroups.filter((x) => x !== g) : [...fGroups, g];
  };
  const sessionsOf = (name: string): number => (data?.sessions ?? []).filter((x) => x.user.toLowerCase() === name.toLowerCase()).length;
  const when = (n: number): string => (n > 0 ? new Date(n * 1000).toLocaleString(undefined, { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' }) : '');

  const rows = $derived((data?.users ?? []).map((u): AccountRow => ({
    name: u.name,
    desc: u.full_name || u.description,
    rights: u.groups.some((g) => HOT.includes(g)) ? { text: t('acc.admin'), tone: 'warn' } : null,
    groups: u.groups,
    lastLogin: when(u.last_logon),
    lastFrom: '',
    sessions: sessionsOf(u.name),
    off: u.enabled ? '' : t('wu.disabled'),
    mark: u.builtin ? t('wu.builtin') : '',
    system: windowsSystemAccount(u.sid, u.enabled),
    info: [
      ...(u.full_name && u.description ? [{ label: t('acc.description'), value: u.description }] : []),
      { label: t('acc.pwChanged'), value: when(u.pw_last_set) || '—' },
      { label: t('acc.pwExpires'), value: when(u.pw_expires) || t('wu.never') },
      { label: 'SID', value: u.sid, mono: true },
    ],
  })));

  const stateText = (state: string): string => {
    const key = `manage.state.${state.toLowerCase()}`;
    const text = t(key);
    return text === key ? state : text;
  };
  const sessions = $derived((data?.sessions ?? []).map((x): AccountSession => ({
    key: String(x.id),
    user: x.user,
    sub: `${t(`wu.type.${x.type}`)} · ${stateText(x.state)} · #${x.id}`,
    end: s.online && !busy ? () => void ask(t('wu.confirm.logoff', { name: x.user }), true, () => act('logoff', { id: x.id })) : undefined,
  })));

  function itemsFor(u: WinUser): CtxItem[] {
    return [
      u.enabled
        ? { key: 'off', label: t('wu.disable'), icon: 'lock', disabled: busy || u.builtin, onselect: () => void ask(t('wu.confirm.disable', { name: u.name }), false, () => act('update', { name: u.name, enabled: false })) }
        : { key: 'on', label: t('wu.enable'), icon: 'lock-open', disabled: busy, onselect: () => void act('update', { name: u.name, enabled: true }) },
      { key: 'pw', label: t('wu.setPassword'), icon: 'key-round', disabled: busy, onselect: () => { fPass = ''; dialog = { kind: 'password', user: u }; } },
      { key: 'props', label: t('wu.editGroups'), icon: 'users', disabled: busy, onselect: () => { fGroups = [...u.groups]; dialog = { kind: 'groups', user: u }; } },
      { key: 'del', label: t('wu.delete'), icon: 'trash-2', danger: true, separated: true, disabled: busy || u.builtin, onselect: () => void ask(t('wu.confirm.delete', { name: u.name }), true, () => act('delete', { name: u.name })) },
    ];
  }
  const byName = (name: string): WinUser | undefined => data?.users.find((u) => u.name === name);
  const actions = (name: string): CtxItem[] => {
    const u = byName(name);
    return u ? itemsFor(u) : [];
  };
  const edit = (name: string): (() => void) | undefined => {
    const u = byName(name);
    return u
      ? () => {
          fGroups = [...u.groups];
          dialog = { kind: 'groups', user: u };
        }
      : undefined;
  };
</script>

{#if error && !data}<div class="err">{error}</div>{:else if !data}<p class="dim">{t('win.loading')}</p>{:else}
  <UsersView {rows} {sessions} hot={HOT} {actions} onedit={edit} onadd={openAdd} onrefresh={() => void load()} canAdd={s.online} {note} />
{/if}

{#if dialog?.kind === 'add'}
  <Modal title={t('wu.addTitle')} onclose={() => (dialog = null)}>
    <label class="fl"><span>{t('wu.name')}</span><span class="field"><input bind:value={fName} maxlength="20" autocomplete="off" spellcheck="false" /></span></label>
    <label class="fl"><span>{t('wu.fullName')}</span><span class="field"><input bind:value={fFull} autocomplete="off" /></span></label>
    <label class="fl"><span>{t('wu.password')}</span><span class="field"><input type="password" bind:value={fPass} autocomplete="new-password" /></span></label>
    <p class="dim">{t('wu.pwHint')}</p>
    <div class="fl"><span>{t('wu.groups')}</span><div class="chk-grid">{#each data?.groups ?? [] as g (g)}<label class="ck"><input type="checkbox" checked={fGroups.includes(g)} onchange={() => toggleGroup(g)} />{g}</label>{/each}</div></div>
    {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (dialog = null)}>{t('win.cancel')}</button>
      <button class="btn primary" type="button" disabled={busy || !fName.trim() || !fPass} onclick={() => act('add', { name: fName.trim(), full_name: fFull, password: fPass, groups: fGroups })}>{t('wu.add')}</button>{/snippet}
  </Modal>
{:else if dialog?.kind === 'password'}
  {@const user = dialog.user}
  <Modal title={user.name} onclose={() => (dialog = null)}>
    <label class="fl"><span>{t('wu.newPassword')}</span><span class="field"><input type="password" bind:value={fPass} autocomplete="new-password" /></span></label>
    {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (dialog = null)}>{t('win.cancel')}</button>
      <button class="btn primary" type="button" disabled={busy || !fPass} onclick={() => act('passwd', { name: user.name, password: fPass })}>{t('win.save')}</button>{/snippet}
  </Modal>
{:else if dialog?.kind === 'groups'}
  {@const user = dialog.user}
  <Modal title={t('wu.groupsTitle', { name: user.name })} onclose={() => (dialog = null)}>
    <div class="chk-grid">{#each data?.groups ?? [] as g (g)}<label class="ck"><input type="checkbox" checked={fGroups.includes(g)} onchange={() => toggleGroup(g)} />{g}</label>{/each}</div>
    {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (dialog = null)}>{t('win.cancel')}</button>
      <button class="btn primary" type="button" disabled={busy} onclick={() => act('update', { name: user.name, groups: fGroups })}>{t('win.save')}</button>{/snippet}
  </Modal>
{/if}

<script lang="ts">
  import { visibleInterval } from '../live';
  import { onMount } from 'svelte';
  import { serverApi2, type HostUser, type HostUsersState, type SecState, type ServerDetail } from '../api';
  import type { CtxItem } from '../ContextMenu.svelte';
  import { confirmAsk } from '../dialogs.svelte';
  import { errorText } from '../errors';
  import { t } from '../i18n.svelte';
  import { tabVisible } from '../me.svelte';
  import { native } from '../native';
  import { HOT_GROUPS, lastAdmin, sudoTone } from '../users-util';
  import UserAddModal from './UserAddModal.svelte';
  import UserDeleteModal from './UserDeleteModal.svelte';
  import UserModal from './UserModal.svelte';
  import UserPasswordModal from './UserPasswordModal.svelte';
  import type { AccountRow, AccountSession } from './users-view';
  import UsersView from './UsersView.svelte';

  let { s, nativeWindows = false }: { s: ServerDetail; nativeWindows?: boolean } = $props();

  let data = $state<HostUsersState | null>(null);
  let error = $state('');
  let note = $state<{ text: string; bad: boolean } | null>(null);
  let noteTimer: ReturnType<typeof setTimeout> | undefined;

  const sid = $derived(s.id);
  const online = $derived(s.online);

  /** The SSH sessions come from the security module of the agent; null while there is no such list. */
  let ssh = $state<SecState['sessions'] | null>(null);
  const hasSsh = $derived(tabVisible('security', s.modules ?? []));

  async function load(): Promise<void> {
    // asked apart: the security overview reads the journal and may take long, the accounts do not wait for it
    if (hasSsh && online) void serverApi2.security(sid).then((r) => (ssh = r.sessions)).catch(() => (ssh = null));
    try {
      data = await serverApi2.hostUsers(sid);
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

  function say(text: string, bad = false): void {
    note = { text, bad };
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => (note = null), bad ? 8000 : 4000);
  }

  let editing = $state<HostUser | null>(null);
  let adding = $state(false);
  let deleting = $state<HostUser | null>(null);
  let password = $state<HostUser | null>(null);

  const done = (msg: string): void => {
    editing = null;
    adding = false;
    deleting = null;
    password = null;
    say(msg);
    void load();
  };

  async function lockOrKill(kind: 'lock' | 'unlock' | 'kill', u: HostUser): Promise<void> {
    const ok = await confirmAsk({ title: t(`usr.confirm.${kind}.title`, { user: u.name }), text: `${t(`usr.confirm.${kind}.text`, { user: u.name, n: u.sessions })} ${t(`usr.confirm.${kind}.hint`)}`, ok: t(`usr.confirm.${kind}.do`), danger: kind !== 'unlock' });
    if (!ok) return;
    try {
      if (kind === 'kill') await serverApi2.hostUserKill(sid, u.name);
      else await serverApi2.hostUserUpdate(sid, u.name, { locked: kind === 'lock' });
      say(t(`usr.confirm.${kind}.done`, { user: u.name }));
      void load();
    } catch (e) {
      say(errorText(e), true);
    }
  }

  function itemsFor(u: HostUser): CtxItem[] {
    const system = !u.human;
    const only = data ? lastAdmin(data, u.name) && u.sudo !== 'none' : false;
    return [
      { key: 'props', label: t('usr.menu.props'), icon: 'info', onselect: () => (editing = u) },
      { key: 'term', label: t('usr.terminal'), icon: 'terminal', disabled: u.no_shell || !online, onselect: () => terminal(u) },
      { key: 'lock', label: u.locked ? t('usr.menu.unlock') : t('usr.menu.lock'), icon: u.locked ? 'lock-open' : 'lock', disabled: system || (!u.locked && only), onselect: () => void lockOrKill(u.locked ? 'unlock' : 'lock', u) },
      { key: 'pw', label: t('usr.menu.password'), icon: 'key-round', disabled: system, onselect: () => (password = u) },
      { key: 'kill', label: t('usr.menu.kill'), icon: 'x', disabled: system || u.sessions === 0, onselect: () => void lockOrKill('kill', u) },
      { key: 'del', label: t('usr.menu.delete'), icon: 'trash-2', danger: true, separated: true, disabled: !u.human || u.protected, onselect: () => (deleting = u) },
    ];
  }
  const terminal = (u: HostUser): void => void native.openWindow('terminal', sid, s.name, nativeWindows, u.name);
  const when = (n: number): string => new Date(n * 1000).toLocaleString(undefined, { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' });

  const rows = $derived((data?.users ?? []).map((u): AccountRow => ({
    name: u.name,
    desc: u.gecos || (u.human ? '' : t('usr.system')),
    rights: u.sudo === 'none' ? null : { text: t(`usr.sudo.badge.${u.sudo}`), tone: sudoTone(u.sudo) === 'warn' ? 'warn' : 'crit' },
    groups: u.groups,
    lastLogin: u.last_login > 0 ? when(u.last_login) : '',
    lastFrom: u.last_login > 0 && u.last_from ? t('usr.from', { ip: u.last_from }) : '',
    sessions: u.sessions,
    off: u.locked && u.human ? t('usr.badge.locked') : '',
    mark: u.protected ? t('usr.badge.protected') : '',
    system: !u.human,
    info: [
      { label: 'UID / GID', value: `${u.uid} / ${u.gid}`, mono: true },
      { label: t('usr.props.shell'), value: u.shell, mono: true },
      { label: t('usr.props.home'), value: u.home, mono: true },
      { label: t('usr.props.password'), value: (u.has_password ? t('usr.props.pwSet') : t('usr.props.pwNone')) + (u.has_password && u.pw_changed > 0 ? ` · ${t('usr.props.pwChanged', { date: when(u.pw_changed) })}` : '') },
      { label: t('usr.props.keys'), value: String(u.keys) },
    ],
  })));

  async function endSsh(x: SecState['sessions'][number]): Promise<void> {
    if (!(await confirmAsk({ title: t('sec.end'), text: `${t('sec.end.confirm', { user: x.user, ip: x.ip || '—' })} ${t('sec.end.hint')}`, ok: t('sec.end'), danger: true }))) return;
    try {
      await serverApi2.securityTerminate(sid, { session: x.id });
      say(t('sec.end.done'));
    } catch (e) {
      say(errorText(e), true);
    }
    void load();
  }
  /** The SSH sessions one by one, then the accounts that are signed in some other way (or all of them without that list). */
  const sessions = $derived.by((): AccountSession[] => {
    const listed = ssh ?? [];
    const byOne = listed.map((x): AccountSession => ({
      key: x.id,
      user: x.user,
      sub: ['SSH', x.ip, x.since ? when(x.since) : ''].filter(Boolean).join(' · '),
      end: online ? () => void endSsh(x) : undefined,
    }));
    const rest = (data?.users ?? []).filter((u) => u.sessions > 0 && !listed.some((x) => x.user === u.name)).map((u): AccountSession => ({
      key: `user:${u.name}`,
      user: u.name,
      sub: t('acc.sessionsN', { n: u.sessions }),
      end: online && u.human ? () => void lockOrKill('kill', u) : undefined,
    }));
    return [...byOne, ...rest];
  });

  const byName = (name: string): HostUser | undefined => data?.users.find((u) => u.name === name);
  const actions = (name: string): CtxItem[] => {
    const u = byName(name);
    return u ? itemsFor(u) : [];
  };
  const edit = (name: string): (() => void) | undefined => {
    const u = byName(name);
    return u?.human ? () => (editing = u) : undefined;
  };
</script>

{#if error && !data}<div class="err">{error}</div>{:else if !data}<p class="dim">{t('dash.loading')}</p>{:else}
  <UsersView {rows} {sessions} hot={HOT_GROUPS} {actions} onedit={edit} onadd={() => (adding = true)} onrefresh={() => void load()} canAdd={online} {note} />
  {#if editing}<UserModal serverId={sid} user={editing} info={data} onclose={() => (editing = null)} ondone={done} ondelete={(u) => { editing = null; deleting = u; }} />{/if}
  {#if adding}<UserAddModal serverId={sid} info={data} onclose={() => (adding = false)} ondone={done} />{/if}
  {#if deleting}<UserDeleteModal serverId={sid} user={deleting} onclose={() => (deleting = null)} ondone={done} />{/if}
  {#if password}<UserPasswordModal serverId={sid} user={password} onclose={() => (password = null)} ondone={done} />{/if}
{/if}

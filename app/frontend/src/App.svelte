<script lang="ts">
  import { onMount } from 'svelte';
  import { api, ApiError, forServer, getActiveServer, onAuthLost, setActiveServer, subscribeLive, type Session } from './lib/api';
  import AddServerModal from './lib/AddServerModal.svelte';
  import { confirmAsk } from './lib/dialogs.svelte';
  import { checkServer, serverById, servers, setServers, setServerState, stateOfError, watchServers, type ServerEntry, type ServerState } from './lib/servers.svelte';
  import Connect from './lib/Connect.svelte';
  import Dashboard from './lib/Dashboard.svelte';
  import { t } from './lib/i18n.svelte';
  import Login from './lib/Login.svelte';
  import Waiting from './lib/Waiting.svelte';
  import { native, NativeError, type AppState } from './lib/native';
  import { showToast } from './lib/toast';
  import Confirm from './lib/Confirm.svelte';
  import Icon from './lib/Icon.svelte';
  import Console from './lib/console/Console.svelte';
  import { con, openWebTab, setMode } from './lib/console/store.svelte';
  import { focusMe, hasDevices, sections, setMe, watchMe } from './lib/me.svelte';
  import { nav, openDashboard, route as page, setSection } from './lib/route.svelte';
  import { untrack } from 'svelte';
  import ServerPageHost from './lib/server/ServerPageHost.svelte';
  import Shell from './lib/Shell.svelte';
  import WebSection from './lib/web/WebSection.svelte';
  import type { WebRes } from './lib/web/store.svelte';
  import Terminal from './lib/Terminal.svelte';
  import AssistantWindow from './lib/win/AssistantWindow.svelte';
  import DesktopWindow from './lib/win/DesktopWindow.svelte';
  import EditorWindow from './lib/win/EditorWindow.svelte';
  import FilesWindow from './lib/win/FilesWindow.svelte';
  import ManagerWindow from './lib/win/ManagerWindow.svelte';
  import SettingsWindow from './lib/win/SettingsWindow.svelte';
  import NoteWindow from './lib/win/NoteWindow.svelte';

  // A window of the application is a hash route: #/w/terminal/<machine id>?title=<name>&srv=<profile of the Linager server>. Everything else is
  // the main window. A window is tied to its Linager server for good.
  function route(): { kind: string; id: string; title: string; arg: string; srv: string } | null {
    const m = /^#\/w\/(\w+)\/([^?]+)(?:\?(.*))?$/.exec(location.hash);
    if (!m) return null;
    const q = new URLSearchParams(m[3] ?? '');
    return { kind: m[1], id: decodeURIComponent(m[2]), title: q.get('title') ?? m[2], arg: q.get('arg') ?? '', srv: q.get('srv') ?? '' };
  }
  const win = route();

  type Stage = 'loading' | 'connect' | 'login' | 'waiting' | 'main' | 'window' | 'error';
  let stage = $state<Stage>('loading');
  let st = $state<AppState | null>(null);
  let session = $state<Session | null>(null);
  /** Why the sign-in screen is shown instead of the application (a device that was refused or removed). */
  let notice = $state('');

  /** The device signed in but an administrator has not approved it yet. */
  const waiting = (s: Session): boolean => !!s.device?.confirm && s.device.status === 'pending';

  /** Takes the state of the application as it is now (the servers it knows and which are open). */
  function adopt(s: AppState): AppState {
    st = s;
    setServers(s);
    return s;
  }

  async function enter(s: AppState): Promise<void> {
    adopt(s);
    // a window shows the server it was opened for, the main window the current one
    const id = win?.srv || s.profile?.id || '';
    const open = win?.srv ? s.profiles.some((p) => p.id === win.srv && p.open) : s.connected;
    if (!open) {
      stage = 'connect';
      return;
    }
    setActiveServer(id);
    focusMe(id);
    try {
      session = await api.me(); // the cookie of an earlier sign-in may still be alive
      setMe(session);
      setServerState(id, 'ok');
      void rememberIdentity(session);
      stage = waiting(session) ? (win ? 'error' : 'waiting') : win ? 'window' : 'main';
    } catch (e) {
      if (win && e instanceof ApiError && e.status === 401) {
        stage = 'error';
        return;
      }
      if (e instanceof ApiError && e.status === 403 && e.code === 'device_denied') notice = t('login.err.deviceDenied');
      setServerState(id, stateOfError(e));
      stage = 'login';
    }
  }

  /** What the server says about itself is kept in the profile; a server that is known already under another address is offered the new one. */
  async function rememberIdentity(s: Session): Promise<void> {
    if (win || !s.server?.id) return;
    const id = getActiveServer();
    try {
      const r = await native.identity(s.server.id, s.server.name, id);
      adopt(r.state);
      if (r.duplicate_of) await offerMerge(r.duplicate_of, id);
    } catch {
      // the name is only shown; nothing depends on it
    }
  }
  async function offerMerge(keepId: string, dropId: string): Promise<void> {
    const keep = serverById(keepId);
    const drop = serverById(dropId);
    if (!keep || !drop) return;
    const ok = await confirmAsk({ title: t('srv.dup.title'), text: t('srv.dup.text', { name: keep.title, old: keep.address, new: drop.address }), ok: t('srv.dup.merge') });
    if (!ok) return;
    stage = 'loading';
    try {
      await enter(await native.merge(keepId, dropId));
    } catch {
      stage = 'error';
    }
  }

  onMount(async () => {
    try {
      let s = await native.state();
      // sessions of an earlier run are still kept: open the last server at once, no sign-in screen; the others open behind it
      if (!win) {
        const kept = s.profiles.filter((p) => p.session && !p.open).sort((a, b) => Number(b.id === s.last) - Number(a.id === s.last));
        if (!s.connected && kept.length > 0) s = await native.use(kept[0].id).catch(() => s);
      }
      await enter(s);
    } catch {
      stage = 'error';
    }
  });

  // The Settings are a window of their own: a server forgotten or signed out there is learned here from the state of the application.
  // When the server this window shows is gone, the window starts over (another open server, or the connection screen).
  async function resync(): Promise<void> {
    if (win || stage !== 'main') return;
    try {
      const s = await native.state();
      if (servers.current && !s.profiles.some((p) => p.id === servers.current)) await enter(s);
      else adopt(s);
    } catch {
      // the application does not answer: the list stays as it was
    }
  }
  onMount(() => (win ? undefined : watchServers(() => void resync())));

  // the other servers are looked at once the main window is up: their state and the rights on them are known before they are needed
  let looked = false;
  $effect(() => {
    if (stage !== 'main' || win || looked) return;
    looked = true;
    void lookAtOthers();
  });
  async function lookAtOthers(): Promise<void> {
    const rest = servers.list.filter((p) => p.id !== servers.current && (p.open || p.session));
    await Promise.allSettled(rest.map((p) => checkServer(p.id, (x) => setMe(x, p.id))));
  }

  /** The person signed in on the sign-in screen. */
  function signedIn(s: Session): void {
    notice = '';
    session = s;
    setMe(s);
    setServerState(servers.current, 'ok');
    void rememberIdentity(s);
    stage = waiting(s) ? 'waiting' : 'main';
  }

  /** Another server becomes the one the window shows. */
  async function switchTo(id: string): Promise<void> {
    if (id === servers.current && stage === 'main') return;
    const was = stage;
    stage = 'loading';
    try {
      await enter(await native.use(id));
    } catch (e) {
      setServerState(id, stateOfError(e));
      showToast(t('srv.err.use', { why: e instanceof NativeError ? t(`conn.err.${e.code}`) : String(e) }));
      stage = was;
    }
  }
  /**
   * Another server that is open and signed in becomes the current one (the one that windows, Settings and "Add device" start with), with no
   * change of the screen: the lists show every server anyway.
   */
  async function makeCurrent(id: string): Promise<void> {
    if (id === servers.current) return;
    try {
      adopt(await native.use(id));
      setActiveServer(id);
      focusMe(id);
      session = await api.me();
      setMe(session);
    } catch (e) {
      setServerState(id, stateOfError(e));
    }
  }
  async function retry(id: string): Promise<void> {
    await checkServer(id, (x) => setMe(x, id));
  }
  /** What the person asked for on a server that is not signed in (in the tree or above the list): sign in, retry, look at the certificate. */
  function serverAction(sid: string, state: ServerState): void {
    if (state === 'login') void switchTo(sid);
    else if (state === 'down') void retry(sid);
    else if (state === 'pin') addOpen = { address: serverById(sid)?.address ?? '' };
  }

  /** The server that "Back" of the sign-in screen returns to: another one that is open and signed in. */
  const otherServer = $derived(servers.list.find((p) => p.id !== servers.current && p.open && p.state === 'ok'));

  $effect(() => {
    if (nav.section === 'console') con.seen = true;
  });
  // the rights follow the server while a window is open: no restart after an administrator changed them
  $effect(() => {
    if (stage !== 'main' && stage !== 'window') return;
    return watchMe(api.me, (s) => (session = s));
  });
  // a section or a page of a device that the account does not have (a remembered one, the menu of the tray) is left at once
  $effect(() => {
    if (stage !== 'main') return;
    const allowed = sections();
    const lost = page.page === 'server' && !hasDevices();
    if (!lost && allowed.includes(nav.section)) return;
    untrack(() => {
      if (lost) openDashboard();
      setSection(allowed.includes(nav.section) && nav.section !== 'dash' ? nav.section : allowed[0]);
    });
  });

  /** A resource of the section "Web" is opened in a tab of the Console. */
  function openWeb(r: WebRes): void {
    openWebTab(r.id, r.name, r.server_id, r.icon);
    setMode('web');
    setSection('console');
  }

  /** The server does not know this client any more (the device was removed or refused, the session ended): the sign-in screen, with the reason. */
  function signedOut(text: string): void {
    if (stage !== 'main' && stage !== 'waiting') return;
    notice = text;
    session = null;
    setServerState(servers.current, 'login');
    stage = 'login';
    void api.me().catch(() => undefined); // the application forgets the kept session when the server says 401
  }
  $effect(() => {
    if (stage !== 'main' || win) return;
    onAuthLost((code, server) => {
      // a server that is not on the screen lost the sign-in: the menu says so, the page goes on
      if (server && server !== getActiveServer()) return setServerState(server, 'login');
      signedOut(code === 'device_denied' ? t('login.err.deviceDenied') : t('login.err.sessionEnded'));
    });
    // an administrator removed or refused this device: the server says so on the live stream, and the answer is at once
    const stop = subscribeLive(() => signedOut(t('login.err.deviceGone')), ['signedout']);
    return () => {
      onAuthLost(null);
      stop();
    };
  });

  /** Signs out of one server and closes its connection. Another open server takes its place on the screen; with none left, the start screen. */
  async function signOut(id: string): Promise<void> {
    const wasCurrent = id === servers.current;
    try {
      await forServer(id, api).logout();
    } catch {
      // the server did not answer: the connection is closed anyway
    }
    const s = adopt(await native.disconnect(id));
    setServerState(id, 'login');
    if (!wasCurrent) return;
    const next = servers.list.find((p) => p.id !== id && p.open && p.state === 'ok');
    if (next) return switchTo(next.id);
    session = null;
    st = s;
    stage = 'connect';
  }
  async function signOutAll(): Promise<void> {
    for (const p of servers.list.filter((x) => x.open)) {
      try {
        await forServer(p.id, api).logout();
      } catch {
        // closed anyway
      }
      setServerState(p.id, 'login');
    }
    for (const p of servers.list.filter((x) => x.open)) st = adopt(await native.disconnect(p.id));
    session = null;
    stage = 'connect';
  }
  const logout = (): Promise<void> => signOut(servers.current);

  let addOpen = $state<{ address: string } | null>(null);
  const menu = {
    onswitch: (id: string) => void makeCurrent(id),
    onsignin: (id: string) => void switchTo(id),
    onsignout: (id: string) => void signOut(id),
    onsignoutall: () => void signOutAll(),
    onadd: () => (addOpen = { address: '' }),
    onretry: (id: string) => void retry(id),
    oncheck: (e: ServerEntry) => (addOpen = { address: e.address }),
  };
</script>

{#if stage === 'loading'}
  <div class="center"><span class="muted">{t('dash.loading')}</span></div>
{:else if stage === 'error'}
  <div class="center"><span class="muted">{t('conn.err.generic')}</span></div>
{:else if stage === 'connect' && st}
  <Connect app={st} onconnected={(s) => void enter(s)} />
{:else if stage === 'login' && st?.profile}
  <Login profile={st.profile} {notice} elsewhere={otherServer ? { name: otherServer.title, onback: () => void switchTo(otherServer.id) } : null} onsignedin={(s) => signedIn(s)} onchange={(s) => void enter(s)} />
{:else if stage === 'waiting' && st}
  <Waiting
    name={st.profile?.name ?? ''}
    onapproved={(s) => { session = s; setMe(s); setServerState(servers.current, 'ok'); stage = 'main'; }}
    onlogout={logout}
    onlost={(why) => { notice = why === 'denied' ? t('login.err.deviceDenied') : t('wait.ended'); session = null; stage = 'login'; }}
  />
{:else if stage === 'window' && win && win.kind === 'terminal'}
  <Terminal id={win.id} title={win.title} nativeWindows={st?.native ?? false} initialUser={win.arg} />
{:else if stage === 'window' && win && win.kind === 'note'}
  <NoteWindow id={win.id} title={win.title} />
{:else if stage === 'window' && win && win.kind === 'files'}
  <FilesWindow id={win.id} title={win.title} nativeWindows={st?.native ?? false} start={win.arg} />
{:else if stage === 'window' && win && win.kind === 'manager'}
  <ManagerWindow id={win.id} title={win.title} />
{:else if stage === 'window' && win && win.kind === 'settings' && session}
  <SettingsWindow {session} start={win.arg} />
{:else if stage === 'window' && win && win.kind === 'rdp'}
  <DesktopWindow id={win.id} title={win.title} nativeWindows={st?.native ?? false} />
{:else if stage === 'window' && win && win.kind === 'asst'}
  <AssistantWindow id={win.id} title={win.title} nativeWindows={st?.native ?? false} arg={win.arg} />
{:else if stage === 'window' && win && win.kind === 'editor'}
  <EditorWindow id={win.id} path={win.arg} />
{:else if stage === 'main' && st && session}
  <Shell {menu} flush={page.page === 'server'} nativeWindows={st.native}>
    {#if page.page === 'server' && hasDevices()}{#key page.id}<ServerPageHost id={page.id} tab={page.tab} nativeWindows={st.native} />{/key}{:else if nav.section === 'dash' && hasDevices()}<Dashboard nativeWindows={st.native} onserver={serverAction} host={st.profile?.address.replace(/:\d+$/, '').replace(/^\[(.*)\]$/, '$1') ?? ''} />{:else if nav.section === 'web' && sections().includes('web')}<WebSection onopen={openWeb} onserver={serverAction} />{/if}
    {#if (nav.section === 'console' || con.seen) && sections().includes('console')}<div class="con-host" hidden={nav.section !== 'console' || page.page === 'server'}><Console nativeWindows={st.native} onserver={serverAction} /></div>{/if}
  </Shell>
{/if}

{#if addOpen && st}
  <AddServerModal app={st} address={addOpen.address} onclose={() => (addOpen = null)} onconnected={(s) => { addOpen = null; stage = 'loading'; void enter(s); }} />
{/if}

<Confirm />

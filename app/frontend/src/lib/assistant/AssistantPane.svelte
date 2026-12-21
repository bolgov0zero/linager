<script lang="ts">
  import { callAt } from '../fleet';
  import { untrack } from 'svelte';
  import { ApiError, assistantApi, qsApi, type AssistSession } from '../api';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { t } from '../i18n.svelte';
  import FloatingBar from '../FloatingBar.svelte';
  import ModeBar from '../ModeBar.svelte';
  import { narrowServerItems, withServerItems } from '../mode-bar';
  import { createFullscreen } from '../fullscreen.svelte';
  import Icon from '../Icon.svelte';
  import { asstDisplayKey, asstMonitorKey, parseAsstDisplay, parseMonitor, type AsstDisplay } from '../display-pref';
  import { canControlAssistant, canManage, hasModule } from '../me.svelte';
  import { qsComputer, watchQS } from '../quicksupport/store.svelte';
  import { native } from '../native';
  import { getPref, setPref } from '../prefs';
  import AssistantBadge from './AssistantBadge.svelte';
  import { peersLabel } from './protocol';
  import AssistantQualityMenu from './AssistantQualityMenu.svelte';
  import AssistantSessionView, { type AssistInfo, type AssistPhase } from './AssistantSession.svelte';
  import KeyPanel from '../keys/KeyPanel.svelte';
  import { accountOf, type Entry } from '../keys/vault';
  import { showToast } from '../toast';
  import { confirmAsk } from '../dialogs.svelte';
  import AssistantStats from './AssistantStats.svelte';
  import AssistantMessage from './AssistantMessage.svelte';
  import type { MessageKind, Reply } from './protocol';
  import { isSignInDesktop } from './protocol';
  import { assistInfoShown, toggleAssistInfo } from './settings';

  // The Assistant of a computer: the bar (the session, the display, Ctrl+Alt+Del, the menu), the screen and the line under it.
  // Used in a Console tab and on the server page. A hidden pane stops the pictures (paused).
  let { serverId, name, online, paused = false, nativeWindows = false, onwindow, watch = false, quickSupport = false }: { serverId: string; name: string; online: boolean; paused?: boolean; nativeWindows?: boolean; onwindow?: () => void; /** Opened to watch only (the window of the menu item for watching). */ watch?: boolean; /** A computer of Quick Support: the task manager opens once its person allowed the connection; the terminal and the files are there only if the person switched them on, and are asked for once more. */ quickSupport?: boolean } = $props();

  /** Only the picture: asked for, or the person was not given the control. */
  // the right "Quick Support" gives the control of its computers, whatever the modules of the person
  const watching = $derived(watch || (!quickSupport && !canControlAssistant()));
  let phase = $state<AssistPhase>('connecting');
  let info = $state<AssistInfo | null>(null);
  let peers = $state<string[]>([]);
  /** The sound of the computer is on (off at every connection). */
  let sound = $state(false);
  /** The keyboard and the mouse of the computer are blocked (by this name); null: free. */
  let blocked = $state<string | null>(null);
  let screen = $state<AssistantSessionView | null>(null);
  /** The tab came to the screen: the keys go to the remote screen. */
  export function focus(): void {
    screen?.focus();
  }
  let session = $state('console');
  // the mode of the picture is remembered for each server (by the application)
  // svelte-ignore state_referenced_locally
  let display = $state<AsstDisplay>(parseAsstDisplay(getPref(asstDisplayKey(serverId))));
  $effect(() => {
    display = parseAsstDisplay(getPref(asstDisplayKey(serverId)));
  });
  function setDisplay(v: AsstDisplay): void {
    display = v;
    setPref(asstDisplayKey(serverId), v);
  }
  // the monitor is remembered for each computer too: it is put back once per connection, when the computer has told its monitors
  let monitorPut = false;
  $effect(() => {
    if (phase !== 'open') {
      monitorPut = false;
      return;
    }
    const mons = info?.monitors ?? [];
    if (monitorPut || mons.length < 2) return;
    monitorPut = true;
    const want = parseMonitor(getPref(asstMonitorKey(serverId)));
    if (want !== null && want < mons.length && want !== info?.monitor) untrack(() => screen?.selectMonitor(want));
  });
  function pickMonitor(index: number): void {
    setPref(asstMonitorKey(serverId), String(index));
    screen?.selectMonitor(index);
  }
  let list = $state<AssistSession[]>([]);
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  /** The menu of the picture: the button of the bar it hangs under, or null while it is closed. */
  let quality = $state<DOMRect | null>(null);
  function toggleQuality(e: MouseEvent): void {
    quality = quality ? null : (e.currentTarget as HTMLElement).getBoundingClientRect();
  }
  // the message to the person at the computer: its window, the text being written and what became of what was sent
  let msgOpen = $state(false);
  let msgDraft = $state('');
  let msgKind = $state<MessageKind>('info');
  let msgSent = $state<{ kind: MessageKind; text: string; at: Date } | null>(null);
  let msgReply = $state<(Reply & { at: Date }) | null>(null);
  function sendMessage(): void {
    if (!screen?.sendMessage(msgKind, msgDraft)) {
      showToast(t('assist.msg.failed'));
      return;
    }
    msgSent = { kind: msgKind, text: msgDraft.trim(), at: new Date() };
    msgReply = null;
  }
  function onReply(r: Reply): void {
    msgReply = { ...r, at: new Date() };
    if (r.state === 'answered' && !msgOpen) showToast(r.answer === 'ok' ? t('assist.msg.read') : t('assist.msg.answer', { answer: t(r.answer === 'yes' ? 'assist.msg.yes' : 'assist.msg.no') }));
  }
  let root = $state<HTMLDivElement | null>(null);
  const full = createFullscreen({ native: () => nativeWindows, root: () => root });

  // a computer of Quick Support: whether its person switched the terminal and the files on
  $effect(() => (quickSupport ? watchQS() : undefined));
  const pc = $derived(quickSupport ? qsComputer(serverId) : undefined);
  let askingFiles = $state(false);
  let gone = false;
  $effect(() => () => {
    gone = true;
  });
  /** Resolves when the person works in this window (at once when they do already). */
  function focused(): Promise<void> {
    if (document.hasFocus()) return Promise.resolve();
    return new Promise((done) => {
      const back = (): void => {
        window.removeEventListener('focus', back);
        window.removeEventListener('pointerdown', back, true);
        done();
      };
      window.addEventListener('focus', back);
      window.addEventListener('pointerdown', back, true);
    });
  }
  /** Opens the terminal or the files once the person at the computer allowed them (asked once for both, for the whole session). */
  async function openAsked(what: 'terminal' | 'files'): Promise<void> {
    if (askingFiles) return;
    askingFiles = true;
    try {
      const overFullScreen = nativeWindows && (await native.fullscreenGet().then((r) => r.on, () => false));
      if (!(await callAt(serverId, (dev) => qsApi.access(dev))).allowed) {
        showToast(t('qs.files.refused'));
        return;
      }
      // The answer may come long after the click, when the person has gone elsewhere. macOS gives a window opened over a full
      // screen its own size only while that full screen window is in focus (otherwise the new one goes to the full screen too).
      if (overFullScreen) await focused();
      if (!gone) await native.openWindow(what, serverId, name, nativeWindows);
    } catch (e) {
      showToast(t(e instanceof ApiError && e.status === 409 ? 'qs.files.askBusy' : 'qs.files.askFailed'));
    } finally {
      askingFiles = false;
    }
  }

  $effect(() => screen?.setPaused(paused));
  $effect(() => screen?.setScale(display));

  async function load(): Promise<void> {
    if (quickSupport) return; // only the session of the person who started the program is there
    try {
      list = (await callAt(serverId, (dev) => assistantApi.sessions(dev))).sessions;
    } catch {
      // the list stays as it was
    }
  }
  $effect(() => {
    void serverId;
    void load();
    const i = setInterval(() => void load(), 15000);
    return () => clearInterval(i);
  });

  const live = $derived(phase === 'open');
  const linux = $derived(info?.platform === 'linux');
  const mac = $derived(info?.platform === 'mac');
  // a phone of Quick Support: it has its own three buttons, and neither the keys of Windows nor a task manager
  const android = $derived(info?.platform === 'android' || (pc?.os.startsWith('Android') ?? false));
  // a phone without control: a click only marks the place for the person to tap
  const pointer = $derived(info?.pointer === true);
  const entries = $derived.by(() => {
    const out: { value: string; s?: AssistSession }[] = list.map((s) => ({ value: s.console ? 'console' : String(s.id), s }));
    if (!out.some((e) => e.value === 'console')) out.unshift({ value: 'console' });
    return out;
  });
  const current = $derived(entries.find((e) => e.value === session)?.s);
  const canCad = $derived((current?.type ?? (session === 'console' ? 'console' : '')) === 'console');
  /** The name of a session without the computer or the domain ("HOMESRV\\bolgov" is "bolgov"). */
  const userOf = (u: string): string => u.slice(u.lastIndexOf('\\') + 1);
  function open(items: CtxItem[], ev: MouseEvent): void {
    const r = (ev.currentTarget as HTMLElement).getBoundingClientRect();
    menu = { x: r.left, y: r.bottom + 2, items };
  }
  // a row of the menu "Session": the number, the user (the address of the RDP client under it) and the kind of the session as a badge
  const sessionItems = $derived<CtxItem[]>(entries.map((e) => {
    const s = e.s;
    if (!s) return { key: e.value, icon: 'log-in', label: t('assist.console'), selected: e.value === session, onselect: () => (session = e.value) };
    const user = userOf(s.user);
    return {
      key: e.value, icon: user ? 'user' : 'log-in', lead: String(s.id), label: user || t('assist.noUser'), sub: s.type === 'rdp' && s.client ? s.client : undefined,
      badge: s.screen ? { text: t(`assist.type.${s.type}`), tone: s.type === 'rdp' ? 'info' : 'mute' } : { text: t('assist.noScreen'), tone: 'warn' },
      selected: e.value === session, disabled: !s.screen, onselect: () => (session = e.value),
    } as CtxItem;
  }));
  /** The window grows or shrinks to the size of the picture (the window of the Assistant only: the pane inside the main window does not resize it). */
  async function fitWindow(): Promise<void> {
    const d = screen?.fitDelta();
    if (!d) return;
    try {
      if (nativeWindows) await native.fitWindow(d.dw, d.dh);
      else window.resizeTo(window.outerWidth + d.dw, window.outerHeight + d.dh);
    } catch {
      showToast(t('common.genericError'));
    }
  }
  const files = $derived(hasModule('files'));
  const manager = $derived(canManage());
  let narrow = $state(false);
  /** The button of the session: what is on the screen now. */
  const sessionLabel = $derived.by(() => {
    if (session === 'console') return t('assist.console').replace(/^./, (c) => c.toUpperCase());
    const s = current;
    return s ? `${s.id} · ${userOf(s.user) || t('assist.noUser')}` : session;
  });
  // the menu "view": the scale of the picture, the monitor and the size of the window
  const viewItems = $derived.by<CtxItem[]>(() => {
    const mons = info?.monitors ?? [];
    const picked = info?.monitor ?? -1;
    const monitors: CtxItem[] = mons.length < 2 ? [] : [
      ...mons.map((m, i) => ({ key: `mon${i}`, label: `${t('assist.monitorN', { n: i + 1 })}${m.primary ? ` (${t('assist.monitorPrimary')})` : ''} · ${m.w}×${m.h}`, selected: picked === i, separated: i === 0, onselect: () => pickMonitor(i) })),
      { key: 'monall', label: t('assist.monitorAll'), selected: picked === -1, onselect: () => pickMonitor(-1) },
    ];
    return [
      { key: 'fit', label: t('assist.mode.fit'), selected: display === 'fit', onselect: () => setDisplay('fit') },
      { key: 'fill', label: t('assist.mode.fill'), selected: display === 'fill', onselect: () => setDisplay('fill') },
      { key: 'real', label: t('assist.mode.real'), selected: display === 'real', onselect: () => setDisplay('real') },
      ...monitors,
      ...(onwindow || !live ? [] : [{ key: 'fitwin', label: t('assist.mode.window'), separated: true, disabled: full.on, onselect: () => void fitWindow() }]),
    ];
  });
  // the menu "keys": the combinations that the local system keeps to itself; a Mac has its own, Command is the key the others call Windows
  const keysItems = $derived.by<CtxItem[]>(() => {
    const s = screen;
    if (mac) {
      return [
        { key: 'spot', label: t('assist.spotlight'), hint: '⌘ Space', onselect: () => s?.combo(['MetaLeft', 'Space']) },
        { key: 'lock', label: t('assist.lock'), hint: '⌃ ⌘ Q', onselect: () => s?.combo(['ControlLeft', 'MetaLeft', 'KeyQ']) },
        { key: 'alttab', label: t('assist.altTab'), hint: '⌘ Tab', onselect: () => s?.combo(['MetaLeft', 'Tab']) },
      ];
    }
    return [
      ...(linux || quickSupport ? [] : [{ key: 'cad', label: 'Ctrl+Alt+Del', hint: 'Ctrl+Alt+Del', disabled: !canCad, onselect: () => s?.ctrlAltDel() }]),
      ...(linux ? [] : [{ key: 'tm', label: t('assist.taskManager'), hint: 'Ctrl+Shift+Esc', separated: !quickSupport, onselect: () => s?.combo(['ControlLeft', 'ShiftLeft', 'Escape']) }]),
      { key: 'win', label: t('assist.winKey'), hint: 'Win', onselect: () => s?.winKey() },
      { key: 'lock', label: t('assist.lock'), hint: 'Win+L', onselect: () => s?.combo(['MetaLeft', 'KeyL']) },
      ...(linux ? [] : [{ key: 'run', label: t('assist.run'), hint: 'Win+R', onselect: () => s?.combo(['MetaLeft', 'KeyR']) }]),
      { key: 'alttab', label: t('assist.altTab'), hint: 'Alt+Tab', onselect: () => s?.combo(['AltLeft', 'Tab']) },
    ];
  });
  /** The tools of the computer that a bar without room hands to its menu. */
  const serverItems = $derived.by<CtxItem[]>(() => {
    if (quickSupport) {
      if (!live || watching) return [];
      return [
        ...(pc?.files_terminal ? [
          { key: 'terminal', icon: 'terminal', label: t('term.title'), disabled: askingFiles, onselect: () => void openAsked('terminal') },
          { key: 'files', icon: 'folder', label: t('term.files'), disabled: askingFiles, onselect: () => void openAsked('files') },
        ] : []),
        ...narrowServerItems({ serverId, name, nativeWindows, files: false, manager: !android }),
      ];
    }
    return narrowServerItems({ serverId, name, nativeWindows, files, manager: !android && manager });
  });
  const hasServer = $derived(serverItems.length > 0);
  const moreItems = $derived.by<CtxItem[]>(() => {
    const s = screen;
    const clip = s?.clipboardAvailable() ?? false;
    const disconnect: CtxItem = { key: 'off', icon: 'unplug', label: t('assist.disconnect'), danger: true, separated: true, onselect: () => s?.disconnect() };
    const info_: CtxItem = { key: 'info', icon: 'info', label: t('assist.info'), selected: $assistInfoShown, onselect: toggleAssistInfo };
    const rest: CtxItem[] = watching
      ? [info_, disconnect]
      : [
          ...(pointer ? [] : [{ key: 'send', icon: 'clipboard-paste', label: t('desk.clipSend'), disabled: !clip, onselect: () => void s?.sendClipboard() }]),
          // Android lets only the application in front read the clipboard
          ...(android ? [] : [{ key: 'save', icon: 'clipboard-copy', label: t('desk.clipSave'), disabled: !clip, onselect: () => s?.getClipboard() }]),
          { ...info_, separated: !pointer || !android },
          disconnect,
        ];
    return withServerItems(narrow ? serverItems : [], rest);
  });
  /** Switches the sound with one click; the player needs the click to be allowed to begin. */
  function toggleSound(): void {
    screen?.setSound(!sound);
  }
  /** The block of the keyboard and the mouse of the computer: asked once, freed with one click. */
  async function toggleLock(): Promise<void> {
    if (blocked !== null) {
      screen?.setLock(false);
      return;
    }
    if (await confirmAsk({ title: t('assist.lock.title'), text: t('assist.lock.text'), ok: t('assist.lock.ok') })) screen?.setLock(true);
  }
  const canType = $derived(live && !watching && !linux && !mac && !android && isSignInDesktop(info?.desktop));
  /** Types the login, the password, or both (login, Tab, password, Enter) of a key on the sign-in or UAC screen. */
  function typeKey(e: Entry, action: 'login' | 'password' | 'signin'): void {
    const s = screen;
    if (!s) return;
    const sent = action === 'login' ? s.typeText(accountOf(e), 'tab', e.name) : action === 'password' ? s.typeText(e.password, 'enter', e.name) : s.typeText(accountOf(e), 'tab', e.name) && s.typeText(e.password, 'enter', e.name);
    if (!sent) showToast(t('assist.typeFailed'));
    s.focus();
  }
</script>

{#snippet ctxTools()}
  {#if online && !quickSupport}<button class="btn sm val" type="button" title={t('assist.sessionBtn')} aria-haspopup="menu" onclick={(e) => open(sessionItems, e)}><span>{sessionLabel}</span><Icon name="chevron-down" size={11} /></button>{/if}
  {#if online && phase === 'open'}
    <AssistantBadge desktop={info?.desktop} />
    {#if watching}<span class="badge b-info" role="status" title={t('assist.watchHint')}><Icon name="eye" size={12} /><span class="mb-lbl">{t('assist.watch')}</span></span>{/if}
    {#if peers.length > 0}<span class="badge b-info" role="status" title={t('assist.peersTitle', { names: peers.join(', ') })}><Icon name="users" size={12} /><span class="mb-lbl">{t('assist.peers', { names: peersLabel(peers) })}</span></span>{/if}
  {/if}
  {#if online && phase === 'open' && blocked !== null}<span class="badge b-warn" role="status" title={blocked ? t('assist.lock.by', { name: blocked }) : t('assist.lock.badgeTitle')}><Icon name="lock" size={12} /><span class="mb-lbl">{t('assist.lock.badge')}</span></span>{/if}
  {#if live && pointer}<span class="badge b-info" role="status" title={t('assist.pointerHint')}><Icon name="hand" size={12} /><span class="mb-lbl">{t('assist.pointer')}</span></span>{/if}
  {#if askingFiles}<span class="badge b-warn" role="status">{t('qs.files.asking')}</span>{/if}
{/snippet}
{#snippet sessionTools()}
  {#if android && !watching && !pointer}
    <button class="btn sm icon" type="button" title={t('assist.android.back')} aria-label={t('assist.android.back')} onclick={() => screen?.combo(['Escape'])}><Icon name="chevron-left" size={14} /></button>
    <button class="btn sm icon" type="button" title={t('assist.android.home')} aria-label={t('assist.android.home')} onclick={() => screen?.winKey()}><Icon name="house" size={14} /></button>
    <button class="btn sm icon" type="button" title={t('assist.android.recents')} aria-label={t('assist.android.recents')} onclick={() => screen?.combo(['ContextMenu'])}><Icon name="square" size={14} /></button>
  {/if}
  {#if !watching && !linux && !android}<KeyPanel {serverId} use="uac" label={t('keys.act.title')} canFill={canType} hint="keys.web.noFormAsst" onact={typeKey} />{/if}
  {#if !linux && !mac && !android && !watching && !quickSupport}<button class="btn sm icon" class:on={msgOpen} type="button" title={info?.messages ? t('assist.msg.title') : t('assist.msg.oldAgent')} aria-label={t('assist.msg.title')} aria-expanded={msgOpen} disabled={!info?.messages} onclick={() => (msgOpen = !msgOpen)}><Icon name="message-square" size={14} /></button>{/if}
  {#if !quickSupport && !android && !pointer}
    <button class="btn sm icon" class:on={sound} type="button" title={!info?.audio ? t('assist.sound.old') : sound ? t('assist.sound.off') : t('assist.sound.on')} aria-label={t('assist.sound.title')} aria-pressed={sound} disabled={!info?.audio} onclick={toggleSound}><Icon name={sound ? 'volume-2' : 'volume-x'} size={14} /></button>
    {#if !watching}<button class="btn sm icon" class:lk-on={blocked !== null} type="button" title={!info?.lock ? t('assist.lock.old') : blocked !== null ? t('assist.lock.free') : t('assist.lock.set')} aria-label={t('assist.lock.title')} disabled={!info?.lock} onclick={() => void toggleLock()}><Icon name={blocked !== null ? 'lock' : 'lock-open'} size={14} /></button>{/if}
  {/if}
  {#if !watching && !android}<button class="btn sm icon dd" type="button" title={t('mode.keys')} aria-label={t('mode.keys')} aria-haspopup="menu" onclick={(e) => open(keysItems, e)}><Icon name="keyboard" size={14} /><Icon name="chevron-down" size={10} /></button>{/if}
  <button class="btn sm icon dd" type="button" title={t('mode.view')} aria-label={t('mode.view')} aria-haspopup="menu" onclick={(e) => open(viewItems, e)}><Icon name="scaling" size={14} /><Icon name="chevron-down" size={10} /></button>
  <button class="btn sm icon" class:on={quality !== null} type="button" title={t('assist.quality')} aria-label={t('assist.quality')} aria-haspopup="dialog" aria-expanded={quality !== null} onclick={(e) => toggleQuality(e)}><Icon name="gauge" size={14} /></button>
{/snippet}
{#snippet serverTools()}
  {#if quickSupport}
    {#if pc?.files_terminal}
      <button class="btn sm icon" type="button" title={t('term.title')} aria-label={t('term.title')} disabled={askingFiles} onclick={() => void openAsked('terminal')}><Icon name="terminal" size={14} /></button>
      <button class="btn sm icon" type="button" title={t('term.files')} aria-label={t('term.files')} disabled={askingFiles} onclick={() => void openAsked('files')}><Icon name="folder" size={14} /></button>
    {/if}
  {:else if files}
    <button class="btn sm icon" type="button" title={t('term.files')} aria-label={t('term.files')} onclick={() => native.openWindow('files', serverId, name, nativeWindows)}><Icon name="folder" size={14} /></button>
  {/if}
  {#if !android && (quickSupport || manager)}<button class="btn sm icon" type="button" title={t('term.manager')} aria-label={t('term.manager')} onclick={() => native.openWindow('manager', serverId, name, nativeWindows)}><Icon name="activity" size={14} /></button>{/if}
{/snippet}
{#snippet winTools()}
  {#if live || full.on}<button class="btn sm icon" type="button" title={full.on ? t('fs.exit') : t('mode.fullscreen')} aria-label={full.on ? t('fs.exit') : t('mode.fullscreen')} onclick={() => void full.toggle()}><Icon name={full.on ? 'minimize-2' : 'maximize'} size={14} /></button>{/if}
  {#if !full.on && onwindow}<button class="btn sm icon" type="button" title={t('pult.inWindow')} aria-label={t('pult.inWindow')} onclick={() => { screen?.handOver(); onwindow(); }}><Icon name="app-window" size={14} /></button>{/if}
  {#if live}<button class="btn sm icon" type="button" title={t('mode.more')} aria-label={t('mode.more')} aria-haspopup="menu" onclick={(e) => open(moreItems, e)}><Icon name="ellipsis" size={14} /></button>{/if}
{/snippet}
{#snippet bar(island: boolean)}
  <ModeBar {island} {name} dot={!online ? 'off' : phase === 'open' ? 'ok' : phase === 'connecting' ? 'warn' : 'off'} text={!online ? '' : phase === 'connecting' ? t('assist.connectingShort') : phase === 'closed' ? t('term.closed') : ''}
    ctx={online ? ctxTools : undefined} session={online && live ? sessionTools : undefined} server={!narrow && hasServer ? serverTools : undefined} win={live || full.on || onwindow ? winTools : undefined} bind:narrow />
{/snippet}

<div class="asst-pane" class:fs={full.on} bind:this={root}>
  {#if full.on}<FloatingBar>{@render bar(true)}</FloatingBar>{:else}{@render bar(false)}{/if}
  {#if !online}<p class="dim pad">{t(quickSupport ? 'qs.offline' : 'assist.offline')}</p>
  {:else}
    <div class="asst-box">
      <div class="asst-screen"><AssistantSessionView {serverId} {session} watch={watching} bind:phase bind:info bind:peers bind:sound bind:blocked bind:this={screen} onreply={onReply} />
        {#if msgOpen && live && info?.messages}<AssistantMessage bind:draft={msgDraft} bind:kind={msgKind} sent={msgSent} reply={msgReply} user={info.user} onsend={sendMessage} onagain={() => { msgSent = null; msgReply = null; }} onclose={() => (msgOpen = false)} />{/if}
      </div>
      {#if $assistInfoShown && !full.on}<AssistantStats {serverId} {phase} {info} />{/if}
    </div>
  {/if}
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}
{#if quality}<AssistantQualityMenu {serverId} anchor={quality} computerVp9={live ? info?.vp9 === true : null} computerEffects={live && !info?.platform && !android ? info?.effects === true : null} watch={watching} onclose={() => (quality = null)} />{/if}

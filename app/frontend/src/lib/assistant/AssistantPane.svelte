<script lang="ts">
  import { untrack } from 'svelte';
  import { ApiError, assistantApi, qsApi, type AssistSession } from '../api';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { t } from '../i18n.svelte';
  import FloatingBar from '../FloatingBar.svelte';
  import { createFullscreen } from '../fullscreen.svelte';
  import Icon from '../Icon.svelte';
  import { asstDisplayKey, parseAsstDisplay, type AsstDisplay } from '../display-pref';
  import { canControlAssistant, canManage, hasModule } from '../me.svelte';
  import { qsComputer, watchQS } from '../quicksupport/store.svelte';
  import { native } from '../native';
  import { getPref, setPref } from '../prefs';
  import AssistantBadge from './AssistantBadge.svelte';
  import { peersLabel } from './protocol';
  import AssistantQuality from './AssistantQuality.svelte';
  import AssistantSessionView, { type AssistInfo, type AssistPhase } from './AssistantSession.svelte';
  import KeyPanel from '../keys/KeyPanel.svelte';
  import { accountOf, type Entry } from '../keys/vault';
  import { showToast } from '../toast';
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
  let list = $state<AssistSession[]>([]);
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  let quality = $state(false);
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
      if (!(await qsApi.access(serverId)).allowed) {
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
      list = (await assistantApi.sessions(serverId)).sessions;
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
  const statusText = $derived(phase === 'connecting' ? t('assist.connectingShort') : phase === 'open' ? t('assist.open') : t('assist.closed'));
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
  const displayItems = $derived<CtxItem[]>([
    { key: 'fit', icon: 'scaling', label: t('assist.mode.fit'), selected: display === 'fit', onselect: () => setDisplay('fit') },
    { key: 'fill', icon: 'expand', label: t('assist.mode.fill'), selected: display === 'fill', onselect: () => setDisplay('fill') },
    { key: 'real', icon: 'scan', label: t('assist.mode.real'), selected: display === 'real', onselect: () => setDisplay('real') },
    ...(onwindow || !live ? [] : [{ key: 'fitwin', icon: 'proportions', label: t('assist.mode.window'), separated: true, disabled: full.on, onselect: () => void fitWindow() }]),
    { key: 'full', icon: full.on ? 'minimize-2' : 'maximize', label: full.on ? t('fs.exit') : t('assist.mode.full'), separated: true, onselect: () => void full.toggle() },
  ]);
  const moreItems = $derived.by<CtxItem[]>(() => {
    const s = screen;
    const clip = s?.clipboardAvailable() ?? false;
    const mons = info?.monitors ?? [];
    const picked = info?.monitor ?? -1;
    const monitors: CtxItem[] = mons.length < 2 ? [] : [
      ...mons.map((m, i) => ({ key: `mon${i}`, icon: 'monitor', label: `${t('assist.monitorN', { n: i + 1 })}${m.primary ? ` (${t('assist.monitorPrimary')})` : ''} · ${m.w}×${m.h}`, selected: picked === i, separated: i === 0, onselect: () => s?.selectMonitor(i) })),
      { key: 'monall', icon: 'monitor', label: t('assist.monitorAll'), selected: picked === -1, onselect: () => s?.selectMonitor(-1) },
    ];
    if (watching) {
      return [
        ...monitors,
        { key: 'info', icon: 'info', label: t('assist.info'), selected: $assistInfoShown, separated: monitors.length > 0, onselect: toggleAssistInfo },
        { key: 'off', icon: 'unplug', label: t('assist.disconnect'), danger: true, separated: true, onselect: () => s?.disconnect() },
      ];
    }
    // a Mac has its own shortcuts: Command is the key the others call Windows
    const keys: CtxItem[] = android
      ? []
      : mac
      ? [
          { key: 'spot', icon: 'search', label: t('assist.spotlight'), hint: '⌘ Space', onselect: () => s?.combo(['MetaLeft', 'Space']) },
          { key: 'lock', icon: 'lock', label: t('assist.lock'), hint: '⌃ ⌘ Q', onselect: () => s?.combo(['ControlLeft', 'MetaLeft', 'KeyQ']) },
          { key: 'alttab', icon: 'arrow-left-right', label: t('assist.altTab'), hint: '⌘ Tab', onselect: () => s?.combo(['MetaLeft', 'Tab']) },
        ]
      : [
      ...(linux ? [] : [{ key: 'tm', icon: 'activity', label: t('assist.taskManager'), hint: 'Ctrl+Shift+Esc', onselect: () => s?.combo(['ControlLeft', 'ShiftLeft', 'Escape']) }]),
      { key: 'win', icon: 'layout-grid', label: t('assist.winKey'), hint: 'Win', onselect: () => s?.winKey() },
      { key: 'lock', icon: 'lock', label: t('assist.lock'), hint: 'Win+L', onselect: () => s?.combo(['MetaLeft', 'KeyL']) },
      ...(linux ? [] : [{ key: 'run', icon: 'play', label: t('assist.run'), hint: 'Win+R', onselect: () => s?.combo(['MetaLeft', 'KeyR']) }]),
      { key: 'alttab', icon: 'arrow-left-right', label: t('assist.altTab'), hint: 'Alt+Tab', onselect: () => s?.combo(['AltLeft', 'Tab']) },
    ];
    return [
      ...keys,
      ...monitors,
      ...(pointer ? [] : [{ key: 'send', icon: 'clipboard-paste', label: t('desk.clipSend'), separated: !android, disabled: !clip, onselect: () => void s?.sendClipboard() }]),
      // Android lets only the application in front read the clipboard
      ...(android ? [] : [{ key: 'save', icon: 'clipboard-copy', label: t('desk.clipSave'), disabled: !clip, onselect: () => s?.getClipboard() }]),
      { key: 'info', icon: 'info', label: t('assist.info'), selected: $assistInfoShown, separated: true, onselect: toggleAssistInfo },
      { key: 'quality', icon: 'sliders-horizontal', label: t('assist.quality'), onselect: () => (quality = true) },
      { key: 'off', icon: 'unplug', label: t('assist.disconnect'), danger: true, separated: true, onselect: () => s?.disconnect() },
    ];
  });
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

{#snippet bar()}
    <span class="dot" class:ok={online && phase === 'open'}></span>
    <b>{t('assist.header', { name })}</b>{#if online}<span class="dim">· {statusText}</span>{/if}
    {#if online && phase === 'open'}<AssistantBadge desktop={info?.desktop} />{#if watching}<span class="badge b-info" role="status" title={t('assist.watchHint')}><Icon name="eye" size={12} />{t('assist.watch')}</span>{/if}{#if peers.length > 0}<span class="badge b-info" role="status" title={t('assist.peersTitle', { names: peers.join(', ') })}><Icon name="users" size={12} />{t('assist.peers', { names: peersLabel(peers) })}</span>{/if}{/if}
    {#if live && pointer}<span class="badge b-info" role="status" title={t('assist.pointerHint')}><Icon name="hand" size={12} />{t('assist.pointer')}</span>{/if}
    {#if askingFiles}<span class="badge b-warn" role="status">{t('qs.files.asking')}</span>{/if}
    <span class="grow"></span>
    {#if online}
      {#if !quickSupport}<button class="btn sm" type="button" onclick={(e) => open(sessionItems, e)}>{t('assist.sessionBtn')}<Icon name="chevron-down" size={13} /></button>{/if}
      <button class="btn sm icon" type="button" title={t('assist.display')} aria-label={t('assist.display')} onclick={(e) => open(displayItems, e)}><Icon name="monitor" size={14} /></button>
      {#if live}
        {#if android && !watching && !pointer}
          <button class="btn sm icon" type="button" title={t('assist.android.back')} aria-label={t('assist.android.back')} onclick={() => screen?.combo(['Escape'])}><Icon name="chevron-left" size={14} /></button>
          <button class="btn sm icon" type="button" title={t('assist.android.home')} aria-label={t('assist.android.home')} onclick={() => screen?.winKey()}><Icon name="house" size={14} /></button>
          <button class="btn sm icon" type="button" title={t('assist.android.recents')} aria-label={t('assist.android.recents')} onclick={() => screen?.combo(['ContextMenu'])}><Icon name="square" size={14} /></button>
        {/if}
        {#if !watching && !linux && !android}<KeyPanel {serverId} use="uac" label={t('keys.act.title')} canFill={canType} hint="keys.web.noFormAsst" onact={typeKey} />{/if}
        {#if !linux && !mac && !android && !watching && !quickSupport}<button class="btn sm icon" class:on={msgOpen} type="button" title={info?.messages ? t('assist.msg.title') : t('assist.msg.oldAgent')} aria-label={t('assist.msg.title')} aria-expanded={msgOpen} disabled={!info?.messages} onclick={() => (msgOpen = !msgOpen)}><Icon name="message-square" size={14} /></button>{/if}
        {#if !linux && !mac && !watching && !quickSupport}<button class="btn sm icon" type="button" title={canCad ? t('assist.cadHint') : t('assist.cadConsoleOnly')} aria-label="Ctrl+Alt+Del" disabled={!canCad} onclick={() => screen?.ctrlAltDel()}><Icon name="keyboard" size={14} /></button>{/if}
        <button class="btn sm" type="button" onclick={(e) => open(moreItems, e)}>{t('assist.more')}<Icon name="chevron-down" size={13} /></button>
      {/if}
    {/if}
    {#if !quickSupport || (live && !watching)}
      {#if !quickSupport && hasModule('files')}
        <button class="btn sm icon" type="button" title={t('term.files')} aria-label={t('term.files')} onclick={() => native.openWindow('files', serverId, name, nativeWindows)}><Icon name="folder" size={14} /></button>
      {:else if pc?.files_terminal}
        <button class="btn sm icon" type="button" title={t('term.title')} aria-label={t('term.title')} disabled={askingFiles} onclick={() => void openAsked('terminal')}><Icon name="terminal" size={14} /></button>
        <button class="btn sm icon" type="button" title={t('term.files')} aria-label={t('term.files')} disabled={askingFiles} onclick={() => void openAsked('files')}><Icon name="folder" size={14} /></button>
      {/if}
      {#if !android && (quickSupport || canManage())}<button class="btn sm icon" type="button" title={t('term.manager')} aria-label={t('term.manager')} onclick={() => native.openWindow('manager', serverId, name, nativeWindows)}><Icon name="activity" size={14} /></button>{/if}
    {/if}
    {#if full.on}<button class="btn sm icon" type="button" title={t('fs.exit')} aria-label={t('fs.exit')} onclick={() => void full.set(false)}><Icon name="minimize-2" size={14} /></button>
    {:else if onwindow}<button class="btn sm icon" type="button" title={t('pult.inWindow')} aria-label={t('pult.inWindow')} onclick={() => { screen?.handOver(); onwindow(); }}><Icon name="external-link" size={14} /></button>{/if}
{/snippet}

<div class="asst-pane" class:fs={full.on} bind:this={root}>
  {#if full.on}<FloatingBar>{@render bar()}</FloatingBar>{:else}<div class="asst-bar">{@render bar()}</div>{/if}
  {#if !online}<p class="dim pad">{t(quickSupport ? 'qs.offline' : 'assist.offline')}</p>
  {:else}
    <div class="asst-box">
      <div class="asst-screen"><AssistantSessionView {serverId} {session} watch={watching} bind:phase bind:info bind:peers bind:this={screen} onreply={onReply} />
        {#if msgOpen && live && info?.messages}<AssistantMessage bind:draft={msgDraft} bind:kind={msgKind} sent={msgSent} reply={msgReply} user={info.user} onsend={sendMessage} onagain={() => { msgSent = null; msgReply = null; }} onclose={() => (msgOpen = false)} />{/if}
      </div>
      {#if $assistInfoShown && !full.on}<AssistantStats {serverId} {phase} {info} onsettings={watching ? undefined : () => (quality = true)} />{/if}
    </div>
  {/if}
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}
{#if quality}<AssistantQuality {serverId} onclose={() => (quality = false)} />{/if}

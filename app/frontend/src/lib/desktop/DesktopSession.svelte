<script lang="ts" module>
  export type DeskPhase = 'form' | 'connecting' | 'open' | 'closed';

  /** WebSocket close code of the server when a remote desktop of the computer is already open. */
  export const DESKTOP_LIMIT_CODE = 4030;

  /** The rdp client wants these numbers for the scale: fit the window, fill it, or show the real pixels. */
  export const SCALE = { fit: 1, full: 2, real: 3 } as const;
</script>

<script lang="ts">
  import { onDestroy } from 'svelte';
  import { attachEdgeScroll } from '../edge-scroll';
  import type { Entry } from '../keys/vault';
  import { getPref, setPref } from '../prefs';
  import { rdpLoginKey } from '../display-pref';
  import { desktopApi, desktopSocketUrl, type DesktopState } from '../api';
  import { callAt } from '../fleet';
  import { confirmAsk } from '../dialogs.svelte';
  import { hasModule } from '../me.svelte';
  import { native } from '../native';
  import { clipboardFilesOfThisComputer, pastedOfReading } from './rdp-clip';
  import { FILES_AUTO, collectPasted, limitOf, relOf, remotePlan, summarize, type PastedFile, type RemoteFile } from './rdp-files';
  import { AudioPlayer, waveOf } from '../assistant/audio';
  import { t } from '../i18n.svelte';
  import { showToast } from '../toast';
  import { planKey } from './keys';

  /**
   * The remote desktop of a Windows computer: a login form, then the screen of the browser RDP client (IronRDP,
   * WebAssembly, loaded when it is first needed). The client talks RDCleanPath over a WebSocket to the panel, which
   * carries it through the agent to the Remote Desktop service of the computer. The password goes to the client
   * only; it is not stored and not sent to the panel in the clear.
   */
  let {
    serverId,
    address,
    phase = $bindable('form'),
    autoResize = $bindable(true),
    sound = $bindable('off'),
    onended,
  }: {
    serverId: string;
    /** How the computer is called inside the connection (its address in the panel). */
    address: string;
    phase?: DeskPhase;
    /** Ask the computer to change its resolution when the window changes. */
    autoResize?: boolean;
    /**
     * The sound of the computer: 'off' (it was not asked for when the connection was made: the audio channel of RDP is agreed with the
     * connection, so it cannot be added later), 'on' (it plays), 'muted' (it comes, and is not played).
     */
    sound?: 'off' | 'on' | 'muted';
    onended?: () => void;
  } = $props();

  const loginKey = () => rdpLoginKey(serverId);
  function savedLogin(): string {
    return getPref(loginKey()) ?? '';
  }

  /** The box "Sound" of the form. It is off at every connection and is not remembered. */
  let wantSound = $state(false);
  /** Plays the sound while the connection has it. */
  let player: AudioPlayer | null = null;
  let login = $state(savedLogin());
  let password = $state('');
  let domain = $state('');
  /** The name of the key of the vault the form was filled from (the password is not shown, only where it came from). */
  let fromKey = $state<string | null>(null);
  let message = $state('');
  let hostState = $state<DesktopState | null>(null);
  let enabling = $state(false);
  let host = $state<HTMLDivElement | null>(null);

  // Handles of the live client; not reactive.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let ui: any = null;
  let element: HTMLElement | null = null;
  let resizeTimer: ReturnType<typeof setTimeout> | undefined;
  let observer: ResizeObserver | undefined;
  let gone = false;

  // ---- the keyboard: Cmd of a Mac works as Ctrl, and the clipboard shortcuts carry the clipboard with them ----

  const mac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);
  /** Cmd was used with another key: letting it go is not a tap of the Windows key. */
  let metaUsed = false;
  let clipWarned = false;
  let keysOn = false;

  // ---- files through the clipboard (the module "files"): pasted here they go to the computer, copied there they come to this clipboard ----
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let files: any = null; // the file transfer of the RDP client; null when the person has no module "files"
  /** A paste in the window: the application looks at the clipboard of the system for files, and the paste event of the browser may bring some too; whoever finds them first sends them. */
  let pasteWait: { e: KeyboardEvent; viaMeta: boolean; done: boolean } | null = null;
  let remoteBatch = 0;
  /** When the paste key was last seen: its own paste event, which comes a moment later, is not another paste. */
  let lastPasteKey = 0;

  /** The item "paste the files of this computer" of the menu: the same as the paste key, and it says when the clipboard holds no files. */
  export async function pasteFilesNow(): Promise<void> {
    if (!files || !ui) return;
    try {
      const list = await clipboardFilesOfThisComputer();
      if (list.length === 0) return void showToast(t('desk.files.noneHere'));
      void sendPasted(list);
    } catch (err) {
      const code = err instanceof Error ? err.message : '';
      showToast(code === 'count' ? t('desk.files.tooMany') : code === 'size' ? t('desk.files.tooBig') : t('desk.files.failed', { why: code }));
    }
  }

  async function pasteMaybeFiles(e: KeyboardEvent, viaMeta: boolean): Promise<void> {
    const w = { e, viaMeta, done: false };
    pasteWait = w;
    let list: PastedFile[] = [];
    try {
      list = await clipboardFilesOfThisComputer();
    } catch (err) {
      if (w.done) return;
      w.done = true;
      if (pasteWait === w) pasteWait = null;
      const code = err instanceof Error ? err.message : '';
      showToast(code === 'count' ? t('desk.files.tooMany') : code === 'size' ? t('desk.files.tooBig') : t('desk.files.failed', { why: code }));
      return;
    }
    if (w.done) return; // the paste event brought files already
    if (list.length > 0) {
      w.done = true;
      if (pasteWait === w) pasteWait = null;
      void sendPasted(list);
      return;
    }
    // no files: the usual paste of text (a moment is left for the paste event of the browser, which may know better)
    await wait(80);
    if (w.done) return;
    w.done = true;
    if (pasteWait === w) pasteWait = null;
    void paste(e, viaMeta);
  }

  /** Files from the clipboard of this computer are offered to the remote one, which reads them when the paste comes. */
  async function sendFiles(dt: DataTransfer): Promise<void> {
    return sendPasted(await collectPasted(dt));
  }

  /**
   * Offers files of this computer to the remote one. With `paste` the paste key follows when the remote computer has accepted the list;
   * without it (a menu of the remote computer is open, the person will pick "Paste" there) the files only wait: the remote computer reads
   * them when it pastes.
   */
  async function sendPasted(list: PastedFile[], paste = true): Promise<void> {
    if (list.length === 0 || !files) return;
    const bad = limitOf(list);
    if (bad) return void showToast(t(bad === 'count' ? 'desk.files.tooMany' : 'desk.files.tooBig'));
    const sum = summarize(list);
    quietUpload = !paste;
    try {
      const rich = list.some((f) => f.path || f.isDirectory); // folders go with their structure, plain files as they are
      const provider = files;
      let accepted: Promise<boolean> | null = null;
      if (paste) {
        // The paste is sent when the remote computer has accepted the list of the files (its answer), not on a guess of the time: sent
        // too early, it would paste what the clipboard held before.
        accepted = new Promise<boolean>((resolve) => {
          const onAnswer = (ok: boolean): void => {
            provider.off('format-list-response', onAnswer);
            resolve(ok);
          };
          provider.on('format-list-response', onAnswer);
          setTimeout(() => onAnswer(true), 4000);
        });
      }
      const up = provider.uploadFiles(rich ? list : list.map((f) => f.file));
      void accepted?.then((ok) => {
        if (ok) setTimeout(() => ui?.ctrlV(), 120);
      });
      if (paste) showToast(t('desk.files.sending', { n: sum.files }));
      await up.completion;
      quietUpload = false;
      showToast(t('desk.files.sent', { n: sum.files }));
      if (sum.files > 0) void callAt(serverId, (dev) => desktopApi.filesReport(dev, 'up', sum.files, sum.bytes, sum.first)).catch(() => undefined);
    } catch (err) {
      if (paste || !quietUpload) showToast(t('desk.files.failed', { why: err instanceof Error ? err.message : String(err) }));
      if (!paste) announcedSig = ''; // they waited in vain: offered again at the next look
      quietUpload = false;
    }
  }

  // ---- files that wait for a paste with the mouse ----
  // A paste with the mouse (the context menu of the remote desktop, the button "Paste" of a window there) is the remote computer's own
  // doing: this page sees no key. So when the person comes back to the window or clicks in it, the files that are on the clipboard of this
  // computer are offered to the remote one at once, and it reads them when "Paste" is picked. They are offered once (not again until the
  // clipboard holds other files), and only the ones that are quick to fetch.
  let announcedSig = '';
  let announcing = false;
  let quietUpload = false;
  let lastLook = 0;
  let downTarget: HTMLElement | null = null;

  async function offerWaiting(loud: boolean): Promise<void> {
    if (!files || !ui || announcing || phase !== 'open') return;
    announcing = true;
    try {
      const r = await native.clipFilesRead();
      if (r.own || r.items.length === 0) return;
      const sig = r.items.map((i) => `${i.path}|${i.size}|${i.mtime}`).join('\n');
      if (sig === announcedSig) return;
      announcedSig = sig;
      if (r.truncated || r.total > FILES_AUTO) {
        if (loud) showToast(t('desk.files.bigMouse'));
        return;
      }
      void sendPasted(await pastedOfReading(r), false);
    } catch {
      // nothing to offer: the paste key and the menu item still work
    } finally {
      announcing = false;
    }
  }
  const onScreenDown = (ev: MouseEvent): void => {
    if (!ev.isTrusted || Date.now() - lastLook < 1500) return;
    lastLook = Date.now();
    void offerWaiting(ev.button === 2);
  };
  const onWindowFocus = (): void => void offerWaiting(false);

  /** Files were copied on the remote computer: they are fetched and put on the clipboard of this one. Big ones are asked about first. */
  async function fromRemote(list: RemoteFile[]): Promise<void> {
    const batch = ++remoteBatch;
    const sum = summarize(list);
    if (sum.files === 0 && !list.some((f) => f.isDirectory)) return;
    const plan = remotePlan(sum.bytes);
    if (plan === 'skip' || limitOf(list) === 'count') return void showToast(t('desk.files.tooBigRemote'));
    if (plan === 'ask' && !(await confirmAsk({ title: t('desk.files.askTitle'), text: t('desk.files.ask', { n: sum.files, size: Math.round(sum.bytes / (1 << 20)) }), ok: t('desk.files.askOk') }))) return;
    try {
      const { token } = await native.clipFilesStart();
      for (const f of list) {
        if (batch !== remoteBatch || !files) return; // a newer copy, or the session ended
        if (f.isDirectory) await native.clipFilesPut(token, relOf(f), null);
        else {
          const blob: Blob = await files.downloadFile(f, list.indexOf(f)).completion;
          await native.clipFilesPut(token, relOf(f), blob);
        }
      }
      if (batch !== remoteBatch) return;
      await native.clipFilesCommit(token);
      showToast(t('desk.files.copied', { n: sum.files }));
      if (sum.files > 0) void callAt(serverId, (dev) => desktopApi.filesReport(dev, 'down', sum.files, sum.bytes, sum.first)).catch(() => undefined);
    } catch (err) {
      showToast(t('desk.files.failed', { why: err instanceof Error ? err.message : String(err) }));
    }
  }

  /** The paste event of the browser: when it carries files itself, they go to the computer (the application's own reading may not have found them). */
  function onPasteEvent(ev: ClipboardEvent): void {
    if (!ui || document.activeElement !== element) return;
    if (!pasteWait && Date.now() - lastPasteKey > 1500) {
      // a paste that came without its key (the menu or the context menu of the window): the same as the key
      lastPasteKey = Date.now();
      ev.preventDefault();
      const e = new KeyboardEvent('keydown', { code: 'KeyV', key: 'v' });
      if (files && ev.clipboardData && ev.clipboardData.files.length > 0) void sendFiles(ev.clipboardData);
      else if (files) void pasteMaybeFiles(e, mac);
      else void paste(e, mac);
      return;
    }
    const w = pasteWait;
    if (!w || w.done || !files) return;
    if (!ev.clipboardData || ev.clipboardData.files.length === 0) return;
    w.done = true;
    pasteWait = null;
    ev.preventDefault();
    void sendFiles(ev.clipboardData);
  }

  const wait = (ms: number): Promise<void> => new Promise((resolve) => setTimeout(resolve, ms));

  /** A key event for the client (it listens on the window): with Ctrl (typed as well when it comes from Cmd) and the shift of the real key. */
  function typeKey(e: KeyboardEvent, withCtrl: boolean, full: boolean): void {
    const fire = (type: 'keydown' | 'keyup', code: string, key: string): void => {
      window.dispatchEvent(new KeyboardEvent(type, { code, key, ctrlKey: withCtrl || e.ctrlKey, shiftKey: e.shiftKey, bubbles: true, cancelable: true }));
    };
    if (full) fire('keydown', 'ControlLeft', 'Control');
    fire('keydown', e.code, e.key);
    fire('keyup', e.code, e.key);
    if (full) fire('keyup', 'ControlLeft', 'Control');
  }

  /** The local clipboard goes to the computer first (the keystroke is a user action, so the browser may ask), then the paste. */
  async function paste(e: KeyboardEvent, viaMeta: boolean): Promise<void> {
    try {
      await ui?.sendClipboardData();
    } catch (err) {
      const text = String(err instanceof Error ? err.message : err);
      // an empty clipboard is no news; a refusal is, once
      if (!clipWarned && !/no data/i.test(text)) {
        clipWarned = true;
        showToast(t('desk.clipDenied'));
      }
    }
    await wait(120);
    if (ui) typeKey(e, viaMeta, viaMeta);
  }

  /** The clipboard of the computer goes into the local one once the program has put the text there. */
  function fetchClipboard(): void {
    setTimeout(() => {
      void Promise.resolve()
        .then(() => ui?.saveRemoteClipboardData())
        .catch(() => undefined); // nothing came (the browser is still asking, or there is nothing new): nothing to say
    }, 350);
  }

  function onKey(e: KeyboardEvent): void {
    if (!e.isTrusted || !ui || !element || document.activeElement !== element) return;
    const plan = planKey(e, mac);
    const stop = (): void => {
      e.preventDefault();
      e.stopImmediatePropagation();
    };
    if (plan === 'meta') {
      stop();
      if (e.type === 'keydown') {
        if (!e.repeat) metaUsed = false;
      } else if (!metaUsed) {
        try {
          ui.metaKey();
        } catch {
          // not connected any more
        }
      }
      return;
    }
    if (plan === 'pass' || e.type !== 'keydown') return;
    const viaMeta = mac && e.metaKey;
    if (plan === 'copy' && !viaMeta) {
      fetchClipboard(); // Ctrl+C itself goes as it is
      return;
    }
    if (plan === 'paste') lastPasteKey = Date.now();
    if (plan === 'paste' && files && !e.repeat) {
      // the key is kept from the client, but not from the browser: its paste event says whether the clipboard holds files
      e.stopImmediatePropagation();
      if (viaMeta) metaUsed = true;
      void pasteMaybeFiles(e, viaMeta);
      return;
    }
    stop();
    if (viaMeta) metaUsed = true;
    if (plan === 'paste') {
      void paste(e, viaMeta);
      return;
    }
    typeKey(e, true, true);
    if (plan === 'copy') fetchClipboard();
  }

  function keys(on: boolean): void {
    if (on === keysOn) return;
    keysOn = on;
    for (const type of ['keydown', 'keyup'] as const) {
      if (on) window.addEventListener(type, onKey, true);
      else window.removeEventListener(type, onKey, true);
    }
    if (on) window.addEventListener('paste', onPasteEvent, true);
    else window.removeEventListener('paste', onPasteEvent, true);
    if (on) window.addEventListener('focus', onWindowFocus);
    else window.removeEventListener('focus', onWindowFocus);
    if (on) downTarget = host;
    downTarget?.[on ? 'addEventListener' : 'removeEventListener']('mousedown', onScreenDown as EventListener, true);
    if (!on) downTarget = null;
  }

  $effect(() => {
    if (phase !== 'form') return;
    void callAt(serverId, (dev) => desktopApi.state(dev)).then((s) => (hostState = s)).catch(() => (hostState = null));
  });

  async function enable(): Promise<void> {
    enabling = true;
    try {
      hostState = await callAt(serverId, (dev) => desktopApi.enable(dev));
      showToast(t('desk.enabled'));
    } catch (e) {
      message = e instanceof Error ? e.message : t('common.genericError');
    } finally {
      enabling = false;
    }
  }

  /** The words for what the client reports when the connection fails. */
  function explain(error: unknown): string {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const e = error as any;
    let kind = -1;
    try {
      kind = typeof e?.kind === 'function' ? e.kind() : -1;
    } catch {
      kind = -1;
    }
    switch (kind) {
      case 1:
      case 2:
        return t('desk.err.logon');
      case 3:
        return t('desk.err.denied');
      case 4:
      case 5:
        return t('desk.err.proxy');
      case 6:
        return t('desk.err.negotiation');
    }
    const text = typeof e?.backtrace === 'function' ? String(e.backtrace()) : e instanceof Error ? e.message : String(e ?? '');
    return text.split('\n')[0] || t('common.genericError');
  }

  function size(): { width: number; height: number } {
    const w = host?.clientWidth || 1024;
    const h = host?.clientHeight || 700;
    const even = (n: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, n - (n % 2)));
    return { width: even(w, 640, 4096), height: even(h, 480, 4096) };
  }

  /** Fills the form from a key of the vault (the Keys part) and signs in at once. */
  export function useKey(entry: { login: string; domain: string; password: string; name: string }): void {
    login = entry.login;
    domain = entry.domain;
    password = entry.password;
    fromKey = entry.name;
    void connect();
  }

  /** The key panel of the bar: before the connection it fills the form (and signs in); in the session there is nothing to fill. */
  export function keyAct(entry: Entry, action: 'login' | 'password' | 'signin'): void {
    if (phase === 'open' || phase === 'connecting') return;
    if (action === 'signin') return useKey({ login: entry.login, domain: entry.domain, password: entry.password, name: entry.name });
    if (action === 'login') {
      login = entry.login;
      domain = entry.domain;
    } else password = entry.password;
    fromKey = entry.name;
  }

  /**
   * The client draws a blue line around the screen while it takes the input (and the browser may ring its focused canvas):
   * it covers the edge of the remote picture. The styles are inside its shadow root, out of reach of the page's style sheet.
   */
  function hideCaptureFrame(el: HTMLElement): void {
    const style = document.createElement('style');
    style.textContent = '.capturing-inputs,canvas:focus{outline:none!important}';
    el.shadowRoot?.appendChild(style);
  }

  export async function connect(): Promise<void> {
    if (!login.trim() || !password) return;
    message = '';
    phase = 'connecting';
    // the sound card is opened here, in the click that connects: the browser lets a sound begin only after a click, and the awaits below come too late
    let withSound = false;
    if (wantSound) {
      player = new AudioPlayer();
      withSound = player.start();
      if (!withSound) {
        player = null;
        showToast(t('assist.sound.noOutput'));
      }
    }
    try {
      const [rdp] = await Promise.all([import('@devolutions/iron-remote-desktop-rdp'), import('@devolutions/iron-remote-desktop')]);
      if (gone || !host) return;
      await rdp.init('warn'); // loads the WebAssembly module
      if (gone || !host) return;
      element = document.createElement('iron-remote-desktop');
      element.setAttribute('scale', 'fit');
      element.setAttribute('verbose', 'false');
      element.setAttribute('flexcenter', 'true');
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      (element as any).module = rdp.Backend;
      const ready = new Promise<void>((resolve) => {
        element?.addEventListener('ready', (ev) => {
          ui = (ev as CustomEvent).detail?.irgUserInteraction ?? null;
          resolve();
        });
      });
      host.appendChild(element);
      await ready;
      hideCaptureFrame(element);
      ui.setEnableClipboard(true);
      ui.setEnableAutoClipboard(true);
      clipWarned = false;
      keys(true);
      ui.onWarningCallback((w: string) => showToast(w));
      files = null;
      if (hasModule('files') && rdp.RdpFileTransferProvider) {
        files = new rdp.RdpFileTransferProvider({
          // the clipboard of the computer is not watched while files are offered: its polling would replace them with text
          onUploadStarted: () => ui?.setEnableAutoClipboard(false),
          onUploadFinished: () => ui?.setEnableAutoClipboard(true),
        });
        files.on('files-available', (list: RemoteFile[]) => void fromRemote(list));
        files.on('error', (er: { message: string; direction?: string }) => {
          if (quietUpload && er.direction === 'upload') return; // files that waited for a paste that did not come
          showToast(t('desk.files.failed', { why: er.message }));
        });
        ui.enableFileTransfer(files);
      }
      let config = ui
        .configBuilder()
        .withUsername(login.trim())
        .withPassword(password)
        .withServerDomain(domain.trim())
        .withDestination(`${address}:${hostState?.port ?? 3389}`)
        .withProxyAddress(callAt(serverId, (dev) => desktopSocketUrl(dev, login.trim())))
        .withAuthToken('linager') // the panel signs the person in by the session cookie of the same page
        .withDesktopSize(size())
        .withExtension(rdp.displayControl(true));
      if (withSound) config = config.withExtension(rdp.audioPlayback(onSound)); // without the extension the computer is told there is no sound card
      const built = config.build();
      const info = await ui.connect(built);
      ui.setVisibility(true); // the screen of the client stays hidden until it is asked to show
      setPref(loginKey(), login.trim());
      password = '';
      fromKey = null;
      sound = withSound ? 'on' : 'off';
      phase = 'open';
      watchSize();
      void info.run().then(
        (end: { reason: () => string }) => finish(end.reason()),
        (err: unknown) => finish(explain(err)),
      );
    } catch (err) {
      cleanup();
      message = explain(err);
      phase = 'form';
    }
  }

  /** A message of the sound of the computer: a block of samples is played (unless the sound is muted), the others are not for us. */
  function onSound(msg: unknown): void {
    if (sound !== 'on') return;
    const w = waveOf(msg);
    if (w) player?.push(w.samples, w.rate, w.channels);
  }

  /** The button of the bar: the sound is played or not (the computer goes on sending it; a connection cannot take it back without a new one). */
  export function toggleMute(): void {
    if (sound === 'off') return;
    sound = sound === 'on' ? 'muted' : 'on';
  }

  function finish(reason: string): void {
    if (gone) return;
    cleanup();
    message = reason;
    phase = 'closed';
    onended?.();
  }

  function cleanup(): void {
    player?.close();
    player = null;
    sound = 'off';
    keys(false);
    files = null;
    remoteBatch++;
    if (pasteWait) pasteWait.done = true;
    pasteWait = null;
    observer?.disconnect();
    clearTimeout(resizeTimer);
    try {
      ui?.shutdown();
    } catch {
      // already closed
    }
    element?.remove();
    element = null;
    ui = null;
  }

  /** The window changed size: the computer changes its resolution with it (when that is switched on). */
  function watchSize(): void {
    if (!host) return;
    observer = new ResizeObserver(() => {
      if (!autoResize) return;
      clearTimeout(resizeTimer);
      resizeTimer = setTimeout(() => {
        const s = size();
        try {
          ui?.resize(s.width, s.height);
        } catch {
          // the computer does not support it
        }
      }, 350);
    });
    observer.observe(host);
  }

  // ---- what the toolbar can do ----

  export function disconnect(): void {
    cleanup();
    message = '';
    phase = 'form';
  }

  export function focus(): void {
    element?.focus();
  }

  export function ctrlAltDel(): void {
    ui?.ctrlAltDel();
    focus();
  }

  export function winKey(): void {
    ui?.metaKey();
    focus();
  }

  /** Presses and releases keys together, named by KeyboardEvent.code. The client reads them from the page's key events. */
  export function combo(codes: string[]): void {
    if (!ui) return;
    focus();
    const send = (type: 'keydown' | 'keyup', code: string, held: Set<string>) =>
      window.dispatchEvent(
        new KeyboardEvent(type, {
          code,
          key: code.replace(/^(Key|Digit)/, '').replace(/(Left|Right)$/, ''),
          ctrlKey: held.has('ControlLeft'),
          altKey: held.has('AltLeft'),
          shiftKey: held.has('ShiftLeft'),
          metaKey: held.has('MetaLeft'),
          bubbles: true,
          cancelable: true,
        }),
      );
    const held = new Set<string>();
    for (const c of codes) {
      held.add(c);
      send('keydown', c, held);
    }
    for (const c of [...codes].reverse()) {
      send('keyup', c, held);
      held.delete(c);
    }
  }

  let scaleKind: keyof typeof SCALE = 'fit';
  let hideBars: HTMLStyleElement | null = null;
  export function setScale(kind: keyof typeof SCALE): void {
    scaleKind = kind;
    ui?.setScale(SCALE[kind]);
    // in "100%" the picture is scrolled by the mouse at the edges, so the scroll bars of the client (in its shadow root) are hidden
    const root = element?.shadowRoot;
    if (!root) return;
    if (kind === 'real' && !hideBars) {
      hideBars = document.createElement('style');
      hideBars.textContent = '*{scrollbar-width:none}*::-webkit-scrollbar{display:none}';
      root.appendChild(hideBars);
    } else if (kind !== 'real' && hideBars) {
      hideBars.remove();
      hideBars = null;
    }
  }

  /** The part of the client that scrolls in "100%": the client keeps it in its shadow root. */
  function scroller(): HTMLElement | null {
    const root = element?.shadowRoot;
    if (!root) return null;
    for (const el of root.querySelectorAll<HTMLElement>('div')) {
      if (el.scrollWidth <= el.clientWidth + 1 && el.scrollHeight <= el.clientHeight + 1) continue;
      const o = getComputedStyle(el).overflow;
      if (o !== 'visible' && o !== 'hidden') return el;
    }
    return null;
  }
  $effect(() => {
    if (!host) return;
    return attachEdgeScroll(host, { scroller, enabled: () => scaleKind === 'real' });
  });

  /** The local clipboard to the computer (the browser asks for permission). */
  export async function sendClipboard(): Promise<void> {
    try {
      await ui?.sendClipboardData();
    } catch (e) {
      showToast(explain(e));
    }
  }

  /** The clipboard of the computer to the local one. */
  export async function saveClipboard(): Promise<void> {
    try {
      await ui?.saveRemoteClipboardData();
      showToast(t('desk.clipboardSaved'));
    } catch (e) {
      showToast(explain(e));
    }
  }

  export const clipboardAvailable = (): boolean => typeof navigator !== 'undefined' && !!navigator.clipboard?.readText;

  onDestroy(() => {
    gone = true;
    cleanup();
  });

  const needsEnable = $derived(hostState !== null && (!hostState.enabled || !hostState.listening));
</script>

<div class="desk">
  <div class="screen" bind:this={host} class:live={phase === 'open' || phase === 'connecting'}></div>
  {#if phase !== 'open'}
    <form class="desk-form" onsubmit={(e) => { e.preventDefault(); void connect(); }}>
      <h3>{t('desk.title')}</h3>
      {#if phase === 'connecting'}
        <p class="dim">{t('desk.connecting')}</p>
      {:else}
        {#if hostState && !hostState.supported}
          <div class="banner">{t('desk.unsupported', { edition: hostState.edition })}</div>
        {:else if needsEnable}
          <div class="banner">{hostState && !hostState.enabled ? t('desk.off') : t('desk.notListening')}</div>
          <button class="btn" type="button" disabled={enabling} onclick={() => void enable()}>{t('desk.enable')}</button>
        {/if}
        {#if fromKey}<p class="dim">{t('desk.fromKey', { name: fromKey })}</p>{/if}
        <label class="fl"><span>{t('desk.login')}</span><span class="field"><input bind:value={login} autocomplete="username" spellcheck="false" autocapitalize="off" /></span></label>
        <label class="fl"><span>{t('desk.password')}</span><span class="field"><input type="password" bind:value={password} autocomplete="current-password" /></span></label>
        <label class="fl"><span>{t('desk.domain')} <i class="dim">{t('desk.optional')}</i></span><span class="field"><input bind:value={domain} spellcheck="false" autocapitalize="off" /></span></label>
        <label class="sw-row"><span><b>{t('desk.sound')}</b><small>{t('desk.soundHint')}</small></span><span class="sw"><input type="checkbox" bind:checked={wantSound} /><i></i></span></label>
        {#if message}<div class="err" role="alert">{message}</div>{/if}
        <button class="btn primary" type="submit" disabled={!login.trim() || !password}>{phase === 'closed' ? t('desk.reconnect') : t('desk.connect')}</button>
        <p class="dim">{t('desk.note')}</p>
      {/if}
    </form>
  {/if}
</div>

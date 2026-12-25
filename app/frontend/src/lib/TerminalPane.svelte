<script lang="ts">
  // One shell of a server: xterm and its connection. The bar above it belongs to Terminal.svelte, which may show two of these.
  import { historyInput } from './terminal-history';
  import { FitAddon } from '@xterm/addon-fit';
  import { Terminal } from '@xterm/xterm';
  import '@xterm/xterm/css/xterm.css';
  import { untrack } from 'svelte';
  import { openTerminal } from './api';
  import { newTermMark } from './assistant/drop';
  import TerminalDrop from './TerminalDrop.svelte';
  import { callAt } from './fleet';
  import ContextMenu, { type CtxItem } from './ContextMenu.svelte';
  import { t } from './i18n.svelte';
  import { native } from './native';
  import { showToast } from './toast';
  import { forcesSelection, osc52Text } from './terminal-clip';
  import { forShell, typed } from './terminal-input';
  import { pickFont } from './terminal-fit';

  type Phase = 'connecting' | 'open' | 'closed';

  let { id, title, user, embedded = false, split = false, onphase, oninput }: { id: string; title: string; /** Who the shell is opened as ('' is the usual one). */ user: string; embedded?: boolean; /** One of several tiles: the state and "reconnect" are shown here, not in the common bar. */ split?: boolean; onphase: (p: Phase) => void; /** The person typed or pasted this here (for broadcast). */ oninput?: (input: { text: string; pasted: boolean }) => void } = $props();

  // The terminal is always dark: the graphite of the iPhone application.
  const THEME = { background: '#141619', foreground: '#eceae8', cursor: '#6f9cff', selectionBackground: '#363940' };
  const LIMIT_CODE = 4029;
  const FONT = 13;

  let host = $state<HTMLDivElement | null>(null);
  let body = $state<HTMLDivElement | null>(null);
  /** The mark of the terminal that is open: a file dropped on it is sent into the folder its shell is in. A new one for every connection. */
  let tid = $state('');
  let phase = $state<Phase>('connecting');
  let note = $state('');
  let attempt = $state(0);
  let current: { send: (s: string) => void; focus: () => void; bracketed: () => boolean } | null = null;
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  const mac = typeof navigator !== 'undefined' && /Mac/i.test(navigator.platform);
  /** The key that copies: Cmd+C on a Mac, Ctrl+Shift+C elsewhere (Ctrl+C is the interrupt of the shell). */
  const copyKey = (e: KeyboardEvent): boolean => e.key.toLowerCase() === 'c' && !e.altKey && (mac ? e.metaKey && !e.ctrlKey && !e.shiftKey : e.ctrlKey && e.shiftKey && !e.metaKey);

  function setPhase(p: Phase): void {
    phase = p;
    untrack(() => onphase(p));
  }
  /** Types into the shell. */
  export function send(s: string): void {
    current?.send(s);
  }
  /** Types a command of the history, without running it; false: this shell would run it by itself, so nothing was typed. */
  export function insert(command: string): boolean {
    if (!current) return true; // the terminal is closed: there is nothing to type into
    const text = historyInput(command, current.bracketed());
    if (text === null) return false;
    current.send(text);
    return true;
  }
  /** Gets what was typed into another tile. */
  export function relay(input: { text: string; pasted: boolean }): void {
    if (current) current.send(forShell(input, current.bracketed()));
  }
  export function focus(): void {
    current?.focus();
  }
  export function reconnect(): void {
    attempt += 1;
  }

  $effect(() => {
    void attempt;
    const as = user;
    if (!host) return;
    if (!embedded) document.title = `${t('term.title')} · ${title}`;
    const term = new Terminal({ fontFamily: '"Ubuntu Mono", ui-monospace, Menlo, monospace', fontSize: FONT, cursorBlink: true, theme: THEME, scrollback: 5000, macOptionClickForcesSelection: true });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(host);
    // The rows fill the height as well as the size of the text allows (a few percent either way, the line spacing stays): what is
    // left below the last row shows when a program has a background of its own. The height of a row at a size is read once.
    const cells = new Map<number, number>();
    let ratio = window.devicePixelRatio;
    const rowHeight = (size: number): number => {
      const known = cells.get(size);
      if (known !== undefined) return known;
      term.options.fontSize = size;
      const h = host?.querySelector<HTMLElement>('.xterm-rows > div')?.getBoundingClientRect().height ?? 0;
      if (h > 0) cells.set(size, h);
      return h;
    };
    const refit = (): void => {
      if (window.devicePixelRatio !== ratio) {
        ratio = window.devicePixelRatio;
        cells.clear();
      }
      const size = pickFont(FONT, host?.clientHeight ?? 0, rowHeight);
      if (term.options.fontSize !== size) term.options.fontSize = size;
      fit.fit();
    };
    refit();
    // The host shows around the rows and columns: it takes the colour that xterm paints under the text, also when a program
    // changes that colour (OSC 11) or gives it back (OSC 111).
    const surface = host.querySelector<HTMLElement>('.xterm-scrollable-element');
    const frame = host;
    const paint = (): void => {
      frame.style.backgroundColor = surface?.style.backgroundColor ?? '';
    };
    paint();
    const colors = new MutationObserver(paint);
    if (surface) colors.observe(surface, { attributes: true, attributeFilter: ['style'] });
    // The selection is xterm's own (it lives in the terminal, not in the page), so it is copied from there by hand: the copy of the web
    // view takes the text of the page and ends with a word, or with nothing, when a long text is selected.
    const copy = async (): Promise<void> => {
      const text = term.getSelection();
      if (!text) return;
      try {
        await navigator.clipboard.writeText(text);
      } catch {
        showToast(t('term.copyFailed'));
      }
    };
    // The application writes the clipboard itself: the web view lets the page do it only right after a press, and a text that the
    // server asks to copy comes by itself.
    const put = async (text: string, done: string): Promise<void> => {
      try {
        await native.clipboardWrite(text).catch(() => navigator.clipboard.writeText(text));
        showToast(done);
      } catch {
        showToast(t('term.copyFailed'));
      }
    };
    // A program that has the mouse (tmux, an editor) gets every move of it, and the next one takes the selection away: what is
    // selected against such a program (Option or Shift) is copied when the button goes up.
    const el = host;
    let forced = false;
    const onDown = (e: MouseEvent): void => {
      forced = term.modes.mouseTrackingMode !== 'none' && forcesSelection(e, mac);
    };
    const onUp = (): void => {
      if (!forced) return;
      forced = false;
      const text = term.getSelection();
      if (text) void put(text, t('term.copied'));
    };
    el.addEventListener('mousedown', onDown, true);
    window.addEventListener('mouseup', onUp, true);
    // OSC 52: tmux, neovim and the like copy through the terminal. Only writing, and only for the terminal the person is in, so
    // that the output of another one cannot change the clipboard behind their back; they are told when it happens.
    const osc = term.parser.registerOscHandler(52, (data) => {
      const text = osc52Text(data);
      if (text !== null && document.hasFocus() && el.contains(document.activeElement)) void put(text, t('term.copiedRemote'));
      return true;
    });
    term.attachCustomKeyEventHandler((e) => {
      if (e.type !== 'keydown' || !copyKey(e) || !term.hasSelection()) return true;
      e.preventDefault();
      void copy();
      return false;
    });
    const onMenu = (e: MouseEvent): void => {
      e.preventDefault();
      e.stopPropagation(); // neither xterm (it would select the word under the pointer instead of keeping the selection) nor the web view
      const has = term.hasSelection();
      menu = {
        x: e.clientX,
        y: e.clientY,
        items: [
          { key: 'copy', label: t('common.copy'), icon: 'clipboard-copy', hint: mac ? '⌘C' : 'Ctrl+Shift+C', disabled: !has, onselect: () => void copy() },
          {
            key: 'paste', label: t('term.paste'), icon: 'clipboard-paste', hint: mac ? '⌘V' : 'Ctrl+Shift+V',
            onselect: () => void navigator.clipboard.readText().then((s) => s && term.paste(s)).catch(() => showToast(t('term.pasteFailed'))),
          },
          { key: 'all', label: t('term.selectAll'), icon: 'list-checks', separated: true, onselect: () => term.selectAll() },
        ],
      };
    };
    host.addEventListener('contextmenu', onMenu, true);
    const enc = new TextEncoder();
    const mark = newTermMark();
    tid = mark;
    const ws = callAt(id, (dev) => openTerminal(dev, term.cols, term.rows, as, mark));
    setPhase('connecting');
    note = '';
    ws.onopen = () => {
      setPhase('open');
      ws.send(JSON.stringify({ resize: { cols: term.cols, rows: term.rows } }));
    };
    ws.onmessage = (ev: MessageEvent<unknown>) => {
      if (typeof ev.data === 'string') {
        try {
          const m = JSON.parse(ev.data) as { error?: unknown; closed?: unknown };
          if (typeof m.error === 'string') note = m.error;
          else if (typeof m.closed === 'string') note = m.closed;
        } catch {
          // not JSON
        }
        return;
      }
      term.write(new Uint8Array(ev.data as ArrayBuffer));
    };
    ws.onclose = (ev) => {
      setPhase('closed');
      if (ev.code === LIMIT_CODE) note = t('term.limit');
    };
    const send = (d: string): void => {
      if (ws.readyState === WebSocket.OPEN) ws.send(enc.encode(d));
    };
    current = { send, focus: () => term.focus(), bracketed: () => term.modes.bracketedPasteMode };
    // the wheel of a program on the other screen (a pager) comes as arrow keys: they are not typed and are not passed on
    let wheeling = false;
    const onWheel = (): void => {
      wheeling = true;
      setTimeout(() => (wheeling = false), 0);
    };
    el.addEventListener('wheel', onWheel, { capture: true, passive: true });
    const data = term.onData((d) => {
      send(d);
      const input = wheeling ? null : typed(d);
      if (input) oninput?.(input);
    });
    const size = term.onResize(({ cols, rows }) => ws.readyState === WebSocket.OPEN && ws.send(JSON.stringify({ resize: { cols, rows } })));
    const ro = new ResizeObserver(() => el.clientWidth > 0 && el.clientHeight > 0 && refit());
    ro.observe(host);
    term.focus();
    return () => {
      current = null;
      el.removeEventListener('contextmenu', onMenu, true);
      el.removeEventListener('mousedown', onDown, true);
      el.removeEventListener('wheel', onWheel, true);
      window.removeEventListener('mouseup', onUp, true);
      osc.dispose();
      menu = null;
      ro.disconnect();
      colors.disconnect();
      data.dispose();
      size.dispose();
      ws.close();
      term.dispose();
    };
  });

</script>

<div class="term-body" bind:this={body}>
  <div class="term-host" bind:this={host}></div>
  {#if tid && phase === 'open'}<TerminalDrop serverId={id} {tid} host={body} />{/if}
  {#if split && phase !== 'open'}
    <div class="term-state">
      <span>{phase === 'connecting' ? t('term.connecting') : t('term.closed')}</span>
      {#if phase === 'closed'}<button class="btn sm" type="button" onclick={reconnect}>{t('term.reconnect')}</button>{/if}
    </div>
  {/if}
  {#if note}<div class="term-note">{note}</div>{/if}
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => { menu = null; current?.focus(); }} />{/if}

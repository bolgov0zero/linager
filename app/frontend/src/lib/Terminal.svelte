<script lang="ts">
  import { FitAddon } from '@xterm/addon-fit';
  import { Terminal } from '@xterm/xterm';
  import '@xterm/xterm/css/xterm.css';
  import { onMount } from 'svelte';
  import { openTerminal, serverApi2, type Snippet } from './api';
  import CustomSelect from './CustomSelect.svelte';
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';
  import Menu from './Menu.svelte';
  import ContextMenu, { type CtxItem } from './ContextMenu.svelte';
  import { native } from './native';
  import { showToast } from './toast';
  import { forcesSelection, osc52Text } from './terminal-clip';

  let { id, title, embedded = false, nativeWindows = false, initialUser = '', onwindow }: { id: string; title: string; embedded?: boolean; nativeWindows?: boolean; initialUser?: string; /** The button "in a separate window" (a Console tab gives it, like the Assistant and RDP do). */ onwindow?: () => void } = $props();

  // The terminal is always dark: the graphite of the iPhone application.
  const THEME = { background: '#141619', foreground: '#eceae8', cursor: '#6f9cff', selectionBackground: '#363940' };
  const LIMIT_CODE = 4029;

  let host = $state<HTMLDivElement | null>(null);
  let phase = $state<'connecting' | 'open' | 'closed'>('connecting');
  let note = $state('');
  let attempt = $state(0);
  // svelte-ignore state_referenced_locally
  let user = $state(initialUser);
  let users = $state<string[]>([]);
  let snippets = $state<Snippet[]>([]);
  let current: { send: (s: string) => void; focus: () => void } | null = null;
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  const mac = typeof navigator !== 'undefined' && /Mac/i.test(navigator.platform);
  /** The key that copies: Cmd+C on a Mac, Ctrl+Shift+C elsewhere (Ctrl+C is the interrupt of the shell). */
  const copyKey = (e: KeyboardEvent): boolean => e.key.toLowerCase() === 'c' && !e.altKey && (mac ? e.metaKey && !e.ctrlKey && !e.shiftKey : e.ctrlKey && e.shiftKey && !e.metaKey);

  onMount(() => {
    // the people of the server (the shell can be opened as one of them) and the snippets of the panel
    serverApi2.hostUsers(id).then((r) => (users = r.users.filter((u) => u.human || u.name === 'root').map((u) => u.name))).catch(() => undefined);
    serverApi2.snippets().then((r) => (snippets = r.snippets)).catch(() => undefined);
  });

  $effect(() => {
    void attempt;
    const as = user;
    if (!host) return;
    if (!embedded) document.title = `${t('term.title')} · ${title}`;
    const term = new Terminal({ fontFamily: '"Ubuntu Mono", ui-monospace, Menlo, monospace', fontSize: 13, cursorBlink: true, theme: THEME, scrollback: 5000, macOptionClickForcesSelection: true });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(host);
    fit.fit();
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
    const ws = openTerminal(id, term.cols, term.rows, as);
    phase = 'connecting';
    note = '';
    ws.onopen = () => {
      phase = 'open';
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
      phase = 'closed';
      if (ev.code === LIMIT_CODE) note = t('term.limit');
    };
    const send = (d: string): void => {
      if (ws.readyState === WebSocket.OPEN) ws.send(enc.encode(d));
    };
    current = { send, focus: () => term.focus() };
    const data = term.onData(send);
    const size = term.onResize(({ cols, rows }) => ws.readyState === WebSocket.OPEN && ws.send(JSON.stringify({ resize: { cols, rows } })));
    const ro = new ResizeObserver(() => el.clientWidth > 0 && el.clientHeight > 0 && fit.fit());
    ro.observe(host);
    term.focus();
    return () => {
      current = null;
      el.removeEventListener('contextmenu', onMenu, true);
      el.removeEventListener('mousedown', onDown, true);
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

  /** paste: the snippet is only typed into the terminal, without the Enter that runs it. */
  function runSnippet(v: string, paste = false): void {
    if (v === MANAGE) {
      void native.openWindow('settings', 'app', 'Linager', nativeWindows, 'snippets');
      return;
    }
    const sn = snippets.find((x) => String(x.id) === v);
    if (!sn || !current) return;
    current.send(sn.command + (paste ? '' : '\r'));
    current.focus();
    void serverApi2.snippetRan(sn.id, id).catch(() => undefined);
  }
  const MANAGE = '__manage';
  const userOptions = $derived([{ v: '', t: t('term.user.default') }, ...users.map((u) => ({ v: u, t: u }))]);
</script>

<div class="term-win" class:embedded>
  <div class="term-tools">
    <span class="spacer"></span>
    {#if phase !== 'open'}<span class="muted" style="font-size:12px">{phase === 'connecting' ? t('term.connecting') : t('term.closed')}</span>{/if}
    {#if phase === 'closed'}<button class="btn sm" type="button" onclick={() => (attempt += 1)}>{t('term.reconnect')}</button>{/if}
    <CustomSelect iconOnly marked={user !== ''} title={t('term.user.title', { name: user || t('term.user.default') })} value={user} options={userOptions} icon="circle-user-round" onchange={(v) => (user = v)} />
    <Menu iconOnly icon="code" label={t('term.snippets')} items={[...snippets.map((s) => ({ v: String(s.id), t: s.name, alt: true })), { v: MANAGE, t: t('term.snippets.manage'), sep: true }]} empty={t('term.snippets.none')} onpick={(v) => runSnippet(v)} onalt={(v) => runSnippet(v, true)} altIcon="clipboard-paste" altTitle={t('term.snippetPaste')} />
    <button class="btn sm icon" type="button" title={t('term.files')} aria-label={t('term.files')} onclick={() => native.openWindow('files', id, title, nativeWindows)}><Icon name="folder" size={14} /></button>
    <button class="btn sm icon" type="button" title={t('term.manager')} aria-label={t('term.manager')} onclick={() => native.openWindow('manager', id, title, nativeWindows)}><Icon name="activity" size={14} /></button>
    {#if onwindow}<button class="btn sm icon" type="button" title={t('pult.inWindow')} aria-label={t('pult.inWindow')} onclick={onwindow}><Icon name="external-link" size={14} /></button>{/if}
  </div>
  <div class="term-host" bind:this={host}></div>
  {#if note}<div class="term-note">{note}</div>{/if}
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => { menu = null; current?.focus(); }} />{/if}

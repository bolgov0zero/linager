<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { serverApi2, type Snippet } from './api';
  import { callAt } from './fleet';
  import ContextMenu, { type CtxItem } from './ContextMenu.svelte';
  import CustomSelect from './CustomSelect.svelte';
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';
  import { canManage, hasModule } from './me.svelte';
  import Menu from './Menu.svelte';
  import ModeBar from './ModeBar.svelte';
  import ServerTools from './ServerTools.svelte';
  import { narrowServerItems } from './mode-bar';
  import { native } from './native';
  import { place, tiles, type Shell } from './terminal-layout';
  import TerminalHistory from './TerminalHistory.svelte';
  import TerminalPane from './TerminalPane.svelte';
  import { qs } from './quicksupport/store.svelte';
  import { showToast } from './toast';

  type Phase = 'connecting' | 'open' | 'closed';

  let {
    id = '', title = '', embedded = false, nativeWindows = false, initialUser = '', shells, shown, x = 0.5, y = 0.5, broadcast = false, onwindow, onclosepane, onratio, onbroadcast, onswap, onactive,
  }: {
    /** One shell of one server (the window of a terminal, the page of a server): the server and its name. */
    id?: string; title?: string; embedded?: boolean; nativeWindows?: boolean; initialUser?: string;
    /** The Console: all the shells that live, of every tab; they stay where they are in the page, whatever tab shows them. */
    shells?: Shell[];
    /** The shells of the tab on the screen, in the order of their tiles. */
    shown?: number[];
    /** The part of the width of the first column and of the height of the first row. */
    x?: number; y?: number;
    /** What is typed into one tile goes to all of them. */
    broadcast?: boolean;
    /** The button "in a separate window" (a Console tab gives it, like the Assistant and RDP do): it moves the active shell. */
    onwindow?: (user: string, sid: number) => void;
    onclosepane?: (sid: number) => void;
    onratio?: (r: { x?: number; y?: number }) => void;
    onbroadcast?: (on: boolean) => void;
    /** A tile was dragged onto another one: they change places. */
    onswap?: (a: number, b: number) => void;
    onactive?: (sid: number) => void;
  } = $props();

  /** The narrowest a column or a row may be. */
  const MIN = 0.2;
  const clamp = (v: number): number => Math.min(1 - MIN, Math.max(MIN, v));

  const all = $derived<Shell[]>(shells ?? [{ sid: 0, serverId: id, name: title }]);
  // the page keeps one order, whatever the tiles are: moving an element of a terminal is of no use and risks its state
  const ordered = $derived([...all].sort((a, b) => a.sid - b.sid));
  const vis = $derived(shown ?? [0]);
  const multi = $derived(vis.length > 1);
  const layout = $derived(tiles(vis.length));
  // what belongs to one shell: who it is opened as, its state and itself
  // svelte-ignore state_referenced_locally
  let as = $state<Record<number, string>>(shells ? {} : { 0: initialUser });
  let phases = $state<Record<number, Phase>>({});
  const refs: Record<number, ReturnType<typeof TerminalPane> | undefined> = {};
  let chosen = $state(-1);
  const active = $derived(vis.includes(chosen) ? chosen : (vis[0] ?? -1));
  const current = $derived(all.find((s) => s.sid === active));
  const user = $derived(as[active] ?? '');
  const phase = $derived(phases[active] ?? 'connecting');
  let narrow = $state(false);
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  const files = $derived(hasModule('files'));
  const manager = $derived(canManage());
  /** With no room for the server tools they go into the menu "more". */
  const moreItems = $derived(narrow && current ? narrowServerItems({ serverId: current.serverId, name: current.name, nativeWindows, files, manager }) : []);
  $effect(() => {
    const sid = active;
    if (sid >= 0) untrack(() => onactive?.(sid));
  });

  let people = $state<Record<string, string[]>>({});
  const asked = new Set<string>();
  // the people of the server of the active shell (it can be opened as one of them)
  $effect(() => {
    const server = current?.serverId;
    if (!server || asked.has(server)) return;
    asked.add(server);
    callAt(server, (dev) => serverApi2.hostUsers(dev)).then((r) => (people[server] = r.users.filter((u) => u.human || u.name === 'root').map((u) => u.name))).catch(() => asked.delete(server));
  });
  let snippets = $state<Snippet[]>([]);
  onMount(() => {
    serverApi2.snippets().then((r) => (snippets = r.snippets)).catch(() => undefined);
  });

  /** paste: the snippet is only typed into the terminal, without the Enter that runs it. With broadcast on it goes to all tiles. */
  function runSnippet(v: string, paste = false): void {
    if (v === MANAGE) {
      void native.openWindow('settings', 'app', `${t('st.settings.window')} · Linager`, nativeWindows, 'snippets');
      return;
    }
    const sn = snippets.find((s) => String(s.id) === v);
    if (!sn) return;
    for (const sid of multi && broadcast ? vis : [active]) {
      const server = all.find((s) => s.sid === sid)?.serverId;
      if (!refs[sid] || !server) continue;
      refs[sid]!.send(sn.command + (paste ? '' : '\r'));
      void callAt(server, (dev) => serverApi2.snippetRan(sn.id, dev)).catch(() => undefined);
    }
    refs[active]?.focus();
  }
  // the history of commands of the active shell: a window over the terminal (the button, or Ctrl+Shift+H). A computer of Quick
  // Support has none: what its person typed before is theirs.
  let history = $state(false);
  const canHistory = $derived(!!current && !qs.computers.some((c) => c.id === current.serverId));
  function closeHistory(): void {
    history = false;
    refs[active]?.focus();
  }
  function typeHistory(command: string): void {
    // as a snippet: with broadcast on, into all tiles
    if (!refs[active]?.insert(command)) return showToast(t('term.history.multiline'));
    if (multi && broadcast) for (const sid of vis) if (sid !== active) refs[sid]?.insert(command);
    closeHistory();
  }
  function shortcut(e: KeyboardEvent): void {
    if (!(e.ctrlKey || e.metaKey) || !e.shiftKey || e.altKey || e.code !== 'KeyH' || !canHistory) return;
    e.preventDefault();
    e.stopPropagation(); // before the terminal takes it
    if (history) closeHistory();
    else history = true;
  }
  const MANAGE = '__manage';
  /** The tab came to the screen: the keys go to the shell that was active in it. */
  export function focus(): void {
    refs[active]?.focus();
  }
  const userOptions = $derived([{ v: '', t: t('term.user.default') }, ...(people[current?.serverId ?? ''] ?? []).map((u) => ({ v: u, t: u }))]);

  function relay(from: number, input: { text: string; pasted: boolean }): void {
    if (!broadcast || !multi || !vis.includes(from)) return;
    for (const sid of vis) if (sid !== from) refs[sid]?.relay(input);
  }

  function rect(sid: number): string {
    const i = vis.indexOf(sid);
    if (i < 0) return 'display:none';
    const c = place(layout[i].col, px);
    const r = place(layout[i].row, py);
    return `left:${c.start};width:${c.size};top:${r.start};height:${r.size}`;
  }

  // ---- the dividers of the tiles ----
  let box = $state<HTMLDivElement | null>(null);
  let dragged = $state<{ axis: 'x' | 'y'; at: number } | null>(null);
  const px = $derived(clamp(dragged?.axis === 'x' ? dragged.at : x));
  const py = $derived(clamp(dragged?.axis === 'y' ? dragged.at : y));
  const set = (axis: 'x' | 'y', v: number): void => onratio?.(axis === 'x' ? { x: v } : { y: v });
  function grab(e: PointerEvent, axis: 'x' | 'y'): void {
    if (e.button !== 0) return;
    e.preventDefault();
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    dragged = { axis, at: axis === 'x' ? px : py };
  }
  function drag(e: PointerEvent): void {
    if (!dragged || !box) return;
    const r = box.getBoundingClientRect();
    const size = dragged.axis === 'x' ? r.width : r.height;
    if (size > 0) dragged = { axis: dragged.axis, at: clamp(dragged.axis === 'x' ? (e.clientX - r.left) / size : (e.clientY - r.top) / size) };
  }
  function drop(): void {
    if (!dragged) return;
    set(dragged.axis, dragged.at);
    dragged = null;
  }
  function nudge(e: KeyboardEvent, axis: 'x' | 'y'): void {
    const [less, more] = axis === 'x' ? ['ArrowLeft', 'ArrowRight'] : ['ArrowUp', 'ArrowDown'];
    const step = e.key === less ? -0.02 : e.key === more ? 0.02 : 0;
    if (!step) return;
    e.preventDefault();
    set(axis, clamp((axis === 'x' ? px : py) + step));
  }

  // ---- a tile is taken by its head and put onto another one ----
  let carried = $state<{ sid: number; x: number; y: number; moved: boolean; over: number } | null>(null);
  function take(e: PointerEvent, sid: number): void {
    if (e.button !== 0 || (e.target as Element).closest('button')) return;
    e.preventDefault();
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    carried = { sid, x: e.clientX, y: e.clientY, moved: false, over: -1 };
  }
  function carry(e: PointerEvent): void {
    if (!carried) return;
    const moved = carried.moved || Math.hypot(e.clientX - carried.x, e.clientY - carried.y) >= 5;
    const slot = moved ? document.elementFromPoint(e.clientX, e.clientY)?.closest<HTMLElement>('.term-slot') : null;
    const over = slot ? Number(slot.dataset.sid) : -1;
    carried = { ...carried, moved, over: over === carried.sid ? -1 : over };
  }
  function put(): void {
    if (carried?.moved && vis.includes(carried.over)) onswap?.(carried.sid, carried.over);
    carried = null;
  }
</script>

{#snippet sessionTools()}
  {#if multi && onbroadcast}<button class="btn sm icon term-bcast" type="button" aria-pressed={broadcast} title={broadcast ? t('term.broadcastOn') : t('term.broadcast')} aria-label={t('term.broadcast')} onclick={() => { onbroadcast(!broadcast); refs[active]?.focus(); }}><Icon name="radio" size={14} /></button>{/if}
  <CustomSelect iconOnly dd valueText={user} title={t('term.user.title', { name: user || t('term.user.default') })} value={user} options={userOptions} icon="circle-user-round" onchange={(v) => (as[active] = v)} />
  <Menu iconOnly dd icon="code" label={t('term.snippets')} items={[...snippets.map((s) => ({ v: String(s.id), t: s.name, alt: true })), { v: MANAGE, t: t('term.snippets.manage'), sep: true }]} empty={t('term.snippets.none')} onpick={(v) => runSnippet(v)} onalt={(v) => runSnippet(v, true)} altIcon="clipboard-paste" altTitle={t('term.snippetPaste')} />
  {#if canHistory}<button class="btn sm icon" type="button" aria-pressed={history} title={`${t('term.history')} (Ctrl+Shift+H)`} aria-label={t('term.history')} onclick={() => (history ? closeHistory() : (history = true))}><Icon name="history" size={14} /></button>{/if}
{/snippet}
{#snippet serverTools()}{#if current}<ServerTools serverId={current.serverId} name={current.name} {nativeWindows} {files} {manager} />{/if}{/snippet}
{#snippet winTools()}
  {#if onwindow}<button class="btn sm icon" type="button" title={t('pult.inWindow')} aria-label={t('pult.inWindow')} onclick={() => onwindow(user, active)}><Icon name="app-window" size={14} /></button>{/if}
  {#if moreItems.length}<button class="btn sm icon" type="button" title={t('mode.more')} aria-label={t('mode.more')} aria-haspopup="menu" onclick={(e) => { const r = e.currentTarget.getBoundingClientRect(); menu = { x: r.left, y: r.bottom + 2, items: moreItems }; }}><Icon name="ellipsis" size={14} /></button>{/if}
{/snippet}

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="term-win" class:embedded onkeydowncapture={shortcut}>
  <ModeBar dot={phase === 'open' ? 'ok' : phase === 'connecting' ? 'warn' : 'off'} text={multi || phase === 'open' ? '' : phase === 'connecting' ? t('term.connecting') : t('term.closed')}
    again={!multi && phase === 'closed' ? { label: t('term.reconnect'), run: () => refs[active]?.reconnect() } : undefined}
    session={sessionTools} server={!narrow && (files || manager) ? serverTools : undefined} win={onwindow || moreItems.length ? winTools : undefined} bind:narrow />
  <div class="term-panes" class:bcast={multi && broadcast} bind:this={box}>
    {#if history && canHistory && current}
      {#key `${active}:${user}`}
        <TerminalHistory {user} load={() => callAt(current.serverId, (dev) => serverApi2.terminalHistory(dev, user))} onpick={typeHistory} onclose={closeHistory} />
      {/key}
    {/if}
    {#each ordered as shell (shell.sid)}
      <div class="term-slot" class:multi class:active={multi && shell.sid === active} class:over={carried?.over === shell.sid} class:carried={carried?.moved && carried.sid === shell.sid} data-sid={shell.sid} style={rect(shell.sid)} onfocusin={() => (chosen = shell.sid)} onpointerdown={() => (chosen = shell.sid)} role="presentation">
        {#if multi}
          <div class="term-head" role="presentation" title={t('term.tileDrag')} onpointerdown={(e) => take(e, shell.sid)} onpointermove={carry} onpointerup={put} onpointercancel={() => (carried = null)}>
            <span class="nm">{shell.name}</span>
            {#if onclosepane}<button class="term-x" type="button" title={t('term.closePane')} aria-label={t('term.closePane')} onclick={() => onclosepane(shell.sid)}><Icon name="x" size={12} /></button>{/if}
          </div>
        {/if}
        <TerminalPane bind:this={refs[shell.sid]} id={shell.serverId} title={shell.name} {embedded} split={multi} user={as[shell.sid] ?? ''} onphase={(p) => (phases[shell.sid] = p)} oninput={(input) => relay(shell.sid, input)} />
      </div>
    {/each}
    {#if multi}
      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
      <div class="term-divider v" role="separator" tabindex="0" aria-orientation="vertical" aria-label={t('term.divider')} aria-valuenow={Math.round(px * 100)} title={t('term.divider')} style="left:calc({px * 100}% - 2.5px);height:{vis.length === 3 ? `calc(${py * 100}% - 2.5px)` : '100%'}" onpointerdown={(e) => grab(e, 'x')} onpointermove={drag} onpointerup={drop} onpointercancel={drop} ondblclick={() => set('x', 0.5)} onkeydown={(e) => nudge(e, 'x')}></div>
    {/if}
    {#if vis.length > 2}
      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
      <div class="term-divider h" role="separator" tabindex="0" aria-orientation="horizontal" aria-label={t('term.divider')} aria-valuenow={Math.round(py * 100)} title={t('term.divider')} style="top:calc({py * 100}% - 2.5px)" onpointerdown={(e) => grab(e, 'y')} onpointermove={drag} onpointerup={drop} onpointercancel={drop} ondblclick={() => set('y', 0.5)} onkeydown={(e) => nudge(e, 'y')}></div>
    {/if}
  </div>
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => { menu = null; refs[active]?.focus(); }} />{/if}

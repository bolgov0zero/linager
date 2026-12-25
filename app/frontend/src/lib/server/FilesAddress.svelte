<script lang="ts">
  import { tick } from 'svelte';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { foldCrumbs, type Crumb } from './path-crumbs';
  import { childPath, matching, shownPath, splitTyped, typedPath, type PathStyle } from './path-input';

  // The address row of a file panel, as in the Explorer of Windows: the arrows, the address (the root, the way after it) and the refresh,
  // and with one panel the search. The root is the computer or the server; in the left panel its arrow offers other places to show.
  // With little room the earlier steps of the way are folded under "…". A click beside the way (or Ctrl+L) turns the line into a field:
  // a path typed or pasted there is opened with Enter, the folders that go on from it are offered while it is typed. The arrow at the
  // end of the field lists the recent paths; once something is typed, "Go" stands in its place.
  let { path, style, folders, ongo, recent, root, crumbs, keep = 8, canBack, canForward, canUp, onback, onforward, onup, onopen, onrefresh, sources, query = '', onquery, searchName = '', dnd }: {
    /** The folder shown, as the panel names it. */
    path: string;
    style: PathStyle;
    /** The names of the folders in a folder (for the offers). */
    folders: (dir: string) => Promise<string[]>;
    /** Goes to a typed path; false: there is nothing to open there. */
    ongo: (target: string) => Promise<boolean>;
    /** The recent paths, the newest first. */
    recent: () => string[];
    root: { icon: string; label: string; path: string };
    /** The steps after the root. */
    crumbs: Crumb[];
    /** How many steps of the way stay in the line; the earlier ones are in the menu "…". */
    keep?: number;
    canBack: boolean;
    canForward: boolean;
    canUp: boolean;
    onback: () => void;
    onforward: () => void;
    onup: () => void;
    onopen: (path: string) => void;
    onrefresh: () => void;
    /** Other places the panel may show (this computer, a server): the arrow beside the root opens them. */
    sources?: { items: { id: string; label: string; icon: string; checked: boolean; header?: boolean; hint?: string }[]; onpick: (id: string) => void };
    /** The search box (one panel): its text, and the change of it. Without `onquery` there is no box. */
    query?: string;
    onquery?: (q: string) => void;
    searchName?: string;
    /** The steps of the way take what is dragged onto them (the folder under the pointer is `over`). */
    dnd?: { over: string; enter: (to: string, ev: DragEvent) => void; leave: (to: string) => void; drop: (to: string, ev: DragEvent) => void };
  } = $props();

  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  const fold = $derived(foldCrumbs(crumbs, keep));

  function below(e: MouseEvent, items: CtxItem[]): void {
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    menu = { x: r.left, y: r.bottom + 4, items };
  }
  const openSources = (e: MouseEvent): void => {
    if (sources) below(e, sources.items.map((s, i) => ({ key: s.id, label: s.label, icon: s.icon, selected: s.checked, disabled: s.header, separated: !!s.header && i > 0, hint: s.hint, onselect: () => sources.onpick(s.id) })));
  };
  const openHidden = (e: MouseEvent): void => below(e, fold.hidden.map((c) => ({ key: c.path, label: c.name, icon: 'folder', onselect: () => onopen(c.path) })));

  // ---- the field ----
  let editing = $state(false);
  let draft = $state('');
  let typed = $state(false); // the text was changed by the person
  let history = $state<string[] | null>(null); // the list of recent paths, when it is open
  let listOff = $state(false); // the offers were closed with Escape
  let hi = $state(-1); // the row of the list chosen with the arrows of the keyboard
  let failed = $state('');
  let listed = $state<{ dir: string; names: string[] }>({ dir: '', names: [] });
  let input = $state<HTMLInputElement | null>(null);
  const read = new Map<string, Promise<string[]>>(); // the folders read while the field is open
  let turn = 0; // what was asked before the text changed or the field closed is dropped

  const at = $derived.by(() => {
    const { head, tail } = splitTyped(draft, style);
    return { dir: head ? typedPath(head, path, style) : path, tail };
  });
  const offered = $derived.by(() => {
    if (!editing) return [];
    if (history) return history.map((p) => ({ path: p, label: shownPath(p, style) }));
    if (!typed || listOff || !draft.trim() || listed.dir !== at.dir) return [];
    return matching(listed.names, at.tail).map((n) => {
      const p = childPath(at.dir, n, style);
      return { path: p, label: shownPath(p, style) };
    });
  });
  const go = $derived(editing && typed && !history && !!draft.trim());

  function look(): void {
    const dir = at.dir;
    let names = read.get(dir);
    if (!names) read.set(dir, (names = folders(dir).catch(() => [])));
    void names.then((list) => editing && at.dir === dir && (listed = { dir, names: list }));
  }

  export async function edit(): Promise<void> {
    editing = true;
    draft = shownPath(path, style);
    typed = false;
    history = null;
    listOff = false;
    hi = -1;
    failed = '';
    turn++;
    read.clear();
    listed = { dir: '', names: [] };
    await tick();
    input?.focus();
    input?.select();
  }

  function close(): void {
    editing = false;
    history = null;
    failed = '';
    turn++;
  }

  function changed(value: string): void {
    draft = value;
    typed = true;
    history = null;
    listOff = false;
    hi = -1;
    failed = '';
    turn++;
    look();
  }

  async function toggleHistory(): Promise<void> {
    if (history) {
      history = null;
      hi = -1;
      return;
    }
    if (!editing) await edit();
    history = recent();
    hi = -1;
    input?.focus();
  }

  async function goTo(target: string): Promise<void> {
    if (!target) return close();
    const asked = ++turn;
    const ok = await ongo(target);
    if (asked !== turn) return;
    if (ok) return close();
    failed = t('files.address.fail', { path: shownPath(target, style) });
    listOff = true;
    history = null;
    hi = -1;
  }
  const submit = (): void => void goTo(offered[hi]?.path ?? typedPath(draft, path, style));

  /** Tab: the offered folder is written into the field, ready for the next name. */
  async function complete(p: string): Promise<void> {
    const sep = style === 'unix' ? '/' : '\\';
    const s = shownPath(p, style);
    changed(s.endsWith(sep) ? s : s + sep);
    await tick();
    input?.setSelectionRange(draft.length, draft.length);
  }

  function onKey(ev: KeyboardEvent): void {
    if (ev.isComposing) return;
    const n = offered.length;
    if (ev.key === 'Enter') submit();
    else if (ev.key === 'Escape') {
      if (n > 0) {
        listOff = true;
        history = null;
        hi = -1;
      } else close();
    } else if (ev.key === 'F4' && !ev.altKey) void toggleHistory();
    else if ((ev.key === 'ArrowDown' || ev.key === 'ArrowUp') && n > 0) {
      const step = ev.key === 'ArrowDown' ? 1 : -1;
      hi = hi < 0 ? (step > 0 ? 0 : n - 1) : (hi + step + n) % n;
    } else if (ev.key === 'Tab' && !ev.shiftKey && !history && n > 0) void complete(offered[Math.max(hi, 0)].path);
    else return;
    ev.preventDefault();
    ev.stopPropagation();
  }

  // the field stays when the whole window loses the focus (a path is often copied from another one)
  const onBlur = (): void => {
    if (document.activeElement !== input) close();
  };
  // the buttons and the lists of the field must not take the focus from it
  const stay = (ev: MouseEvent): void => ev.preventDefault();
</script>

{#snippet step(c: Crumb)}
  <button type="button" class="fa-c fa-step" title={c.name} class:fa-last={c.path === fold.shown.at(-1)?.path} class:over={dnd?.over === c.path} onclick={() => onopen(c.path)}
    ondragover={dnd ? (e) => dnd.enter(c.path, e) : undefined} ondragleave={dnd ? () => dnd.leave(c.path) : undefined} ondrop={dnd ? (e) => dnd.drop(c.path, e) : undefined}>{c.name}</button>
{/snippet}

<div class="fa">
  <button type="button" class="fa-nb" title={t('files.back')} aria-label={t('files.back')} disabled={!canBack} onclick={onback}><Icon name="arrow-left" size={16} /></button>
  <button type="button" class="fa-nb" title={t('files.forward')} aria-label={t('files.forward')} disabled={!canForward} onclick={onforward}><Icon name="arrow-right" size={16} /></button>
  <button type="button" class="fa-nb" title={t('files.up')} aria-label={t('files.up')} disabled={!canUp} onclick={onup}><Icon name="arrow-up" size={16} /></button>
  <div class="fa-box">
  {#if editing}
    <input class="fa-in" class:bad={!!failed} bind:this={input} value={draft} oninput={(e) => changed(e.currentTarget.value)} onkeydown={onKey} onblur={onBlur}
      aria-label={t('files.address.input')} aria-invalid={!!failed} spellcheck="false" autocomplete="off" autocapitalize="off" />
  {:else}
  <div class="fa-addr">
    <button type="button" class="fa-c fa-root" class:over={dnd?.over === root.path} title={root.label} onclick={() => onopen(root.path)}
      ondragover={dnd ? (e) => dnd.enter(root.path, e) : undefined} ondragleave={dnd ? () => dnd.leave(root.path) : undefined} ondrop={dnd ? (e) => dnd.drop(root.path, e) : undefined}><Icon name={root.icon} size={14} /><span>{root.label}</span></button>
    {#if sources}<button type="button" class="fa-c fa-dd" title={t('files.address.source')} aria-label={t('files.address.source')} onclick={openSources}><Icon name="chevron-down" size={12} /></button>{/if}
    {#if fold.hidden.length > 0}
      <i class="fa-sep"><Icon name="chevron-right" size={13} /></i>
      <button type="button" class="fa-c fa-dd" title={t('files.address.hidden')} aria-label={t('files.address.hidden')} onclick={openHidden}><Icon name="ellipsis" size={14} /></button>
    {/if}
    {#each fold.shown as c (c.path)}<i class="fa-sep"><Icon name="chevron-right" size={13} /></i>{@render step(c)}{/each}
    <button type="button" class="fa-fill" title={t('files.address.edit')} aria-label={t('files.address.edit')} onclick={() => void edit()}></button>
  </div>
  {/if}
  {#if go}
    <button type="button" class="fa-end fa-go" title={t('files.address.go')} aria-label={t('files.address.go')} onmousedown={stay} onclick={submit}><Icon name="arrow-right" size={14} /></button>
  {:else}
    <button type="button" class="fa-end" title={t('files.address.recent')} aria-label={t('files.address.recent')} aria-expanded={!!history} onmousedown={stay} onclick={() => void toggleHistory()}><Icon name="chevron-down" size={13} /></button>
  {/if}
  {#if failed}<div class="fa-err" role="alert">{failed}</div>{/if}
  {#if offered.length > 0}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="fa-list" onmousedown={stay}>
      {#each offered as o, i (o.path)}
        <button type="button" class="fa-opt" class:on={i === hi} onclick={() => void goTo(o.path)}><Icon name="folder" size={14} /><span>{o.label}</span></button>
      {/each}
      <div class="fa-hint">{history ? t('files.address.hintRecent') : t('files.address.hint')}</div>
    </div>
  {/if}
  </div>
  <button type="button" class="fa-nb" title={t('files.refresh')} aria-label={t('files.refresh')} onclick={onrefresh}><Icon name="refresh-cw" size={15} /></button>
  {#if onquery}
    <label class="fa-srch"><Icon name="search" size={14} /><input value={query} oninput={(e) => onquery(e.currentTarget.value)} placeholder={t('files.search.in', { name: searchName })} aria-label={t('files.search')} /></label>
  {/if}
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

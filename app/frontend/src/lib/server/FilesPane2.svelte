<script lang="ts">
  import { filesStart } from '../status';
  import { onMount } from 'svelte';
  import { api, forServer } from '../api';
  import { hasModuleOn, setMe } from '../me.svelte';
  import { checkServer, servers as known } from '../servers.svelte';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { promptAsk } from '../dialogs.svelte';
  import Icon from '../Icon.svelte';
  import { band } from '../files-band';
  import FilesAddress from './FilesAddress.svelte';
  import FilesView from './FilesView.svelte';
  import { Walk } from './files-nav';
  import type { ListView, PaneState } from './files-pane';
  import { clickSort, sortEntries, type SortCols, type SortDir, type SortKey } from './files-sort';
  import { typeLabel } from './files-type';
  import { showToast } from '../toast';
  import { localCrumbs } from './path-crumbs';
  import { goTyped, type PathStyle } from './path-input';
  import { addRecent, readRecent, recentKey, writeRecent } from './recent-paths';
  import { tick } from 'svelte';
  import { t } from '../i18n.svelte';
  import { native, type FsEntry } from '../native';
  import { getPref, setPref } from '../prefs';
  import { fmtBytes } from '../status';
  import { DRAG_TYPE, type DragPayload } from '../files-drag';

  // The second panel of the file manager: the disk of this computer, or the files of another server (the same view as the first panel,
  // with all its actions). Files are dragged out of it (or sent with "Transfer") into the first panel, and dragged into it from there;
  // the application moves them (internal/xfer).
  let { thisServer, thisLinager, nativeWindows, win = false, ready, look = 'details', ontransfer, ondropped, onstate, onpane, onchange }: {
    /** The machine of the first panel (offered too: copying inside one server goes through the panel as well). */
    thisServer: string;
    /** The Linager server (profile) that machine is on. */
    thisLinager: string;
    nativeWindows: boolean;
    win?: boolean;
    /** The first panel has a folder to send files to. */
    ready: boolean;
    /** All the columns, or the names alone. */
    look?: ListView;
    ontransfer: (names: string[]) => void;
    ondropped: (p: DragPayload) => void;
    /** Where the panel is now: the side and its folder (the first panel needs it to start a transfer). */
    onstate: (s: { kind: 'local' | 'server'; id: string; path: string; server: string }) => void;
    /** How the panel stands (the common bar enables its buttons by it). */
    onpane: (s: PaneState) => void;
    /** Files of a server were made, changed or removed here. */
    onchange: () => void;
  } = $props();

  const KEY = 'linager.files.peer';
  let kind = $state<'local' | 'server'>('local');
  let serverId = $state('');
  // the Linager server of the machine this panel shows (the window's own at first)
  // svelte-ignore state_referenced_locally
  let linager = $state(thisLinager);
  let path = $state('');
  let sep = $state('/');
  let parent = $state('');
  let inner = $state<FilesView | null>(null);
  // the first folder of the chosen server ('' while another one is being chosen)
  let first = $state('');
  let entries = $state<FsEntry[]>([]);
  let servers = $state<{ sid: string; id: string; name: string; os: string; online: boolean }[]>([]);
  let error = $state('');
  let loading = $state(false);
  let sel = $state<Record<string, boolean>>({});
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  let dragging = $state(false);

  const chosen = $derived(entries.filter((e) => sel[e.name]));
  let sortKey = $state<SortKey>('name');
  let sortDir = $state<SortDir>(1);
  let query = $state('');
  const walk = new Walk();
  let canBack = $state(false);
  let canForward = $state(false);
  const syncWalk = (): void => {
    canBack = walk.canBack;
    canForward = walk.canForward;
  };
  const cols: SortCols<FsEntry> = { name: (e) => e.name, dir: (e) => e.dir, mtime: (e) => e.mtime, size: (e) => e.size, type: (e) => typeLabel(e.name, e.dir ? 'dir' : 'file', t) };
  const shown = $derived(sortEntries(query.trim() ? entries.filter((e) => e.name.toLowerCase().includes(query.trim().toLowerCase())) : entries, sortKey, sortDir, cols));

  // selecting with the mouse: with Ctrl, Cmd or Shift the box adds to what was selected
  let banded: Record<string, boolean> = {};
  const bandStart = (add: boolean): void => {
    banded = add ? { ...sel } : {};
  };
  const bandPick = (names: string[]): void => {
    sel = { ...banded, ...Object.fromEntries(names.map((n) => [n, true])) };
  };
  const value = $derived(kind === 'local' ? 'local' : `s:${linager}:${serverId}`);
  // the machines of every Linager server that is open: one server lists them flat, several are grouped under the name of the server
  const sources = $derived.by(() => {
    const items: { id: string; label: string; icon: string; checked: boolean; header?: boolean; hint?: string }[] = [
      { id: 'local', label: t('files.peer.local'), icon: 'laptop', checked: value === 'local' },
    ];
    const open = known.list.filter((p) => p.open || p.id === thisLinager);
    const many = open.length > 1;
    for (const p of open) {
      const mine = servers.filter((s) => s.sid === p.id && s.online);
      const usable = p.id === thisLinager || (p.state === 'ok' && hasModuleOn(p.id, 'files'));
      // a server that cannot be used yet (a sign-in is needed, no answer) is named with its state; one without the files for this person is left out
      if (!usable && p.state === 'ok') continue;
      if (many) items.push({ id: `h:${p.id}`, label: p.title, icon: 'server', checked: false, header: true, hint: usable ? undefined : t(`srv.state.${p.state}`) });
      if (!usable) continue;
      for (const s of mine) {
        const same = s.sid === thisLinager && s.id === thisServer;
        items.push({ id: `s:${s.sid}:${s.id}`, label: s.name, icon: 'server', checked: value === `s:${s.sid}:${s.id}`, hint: same ? t('files.peer.same') : undefined });
      }
    }
    return { items, onpick: (v: string) => void choose(v) };
  });
  const serverName = $derived(servers.find((s) => s.sid === linager && s.id === serverId)?.name ?? '');

  // the address line of the disk of this computer
  const style = $derived<PathStyle>(sep === '\\' ? 'local-win' : 'unix');
  const recentAt = recentKey('local');
  const recents = (): string[] => readRecent(getPref(recentAt));
  let address = $state<FilesAddress | null>(null);
  let listEl = $state<HTMLDivElement | null>(null);
  export const editAddress = (): void => (kind === 'server' ? inner?.editAddress() : void address?.edit());

  async function jump(target: string): Promise<boolean> {
    let picked = '';
    const ok = await goTyped(target, style, {
      list: async (d) => (await native.fsList(d)).entries,
      open: (d) => load(d, 'new', true),
      select: (n) => (picked = n),
    });
    if (!ok) return false;
    if (picked) {
      query = '';
      sel = { [picked]: true };
    }
    await tick();
    listEl?.focus({ preventScroll: true });
    if (picked) listEl?.querySelector(`tr[data-name="${CSS.escape(picked)}"]`)?.scrollIntoView({ block: 'nearest' });
    return true;
  }
  const folderNames = async (d: string): Promise<string[]> => (await native.fsList(d)).entries.filter((e) => e.dir).map((e) => e.name);

  /** `quiet`: the address line says itself that a folder cannot be opened. */
  async function load(p: string, how: 'new' | 'walk' = 'new', quiet = false): Promise<boolean> {
    loading = true;
    error = '';
    try {
      const r = await native.fsList(p);
      if (r.path !== path) {
        if (how === 'new') setPref(recentAt, writeRecent(addRecent(recents(), r.path)));
        query = '';
        if (path && how === 'new') walk.go(path, r.path);
      }
      path = r.path;
      parent = r.parent;
      entries = r.entries.slice().sort((a, b) => Number(b.dir) - Number(a.dir) || a.name.localeCompare(b.name));
      sel = {};
      syncWalk();
      onstate({ kind, id: serverId, path, server: linager });
      return true;
    } catch {
      if (!quiet) error = t('files.err');
      return false;
    } finally {
      loading = false;
    }
  }

  async function choose(v: string): Promise<void> {
    setPref(KEY, v);
    walk.clear();
    syncWalk();
    query = '';
    if (v === 'local') {
      kind = 'local';
      serverId = '';
      onstate({ kind: 'local', id: '', path: '', server: '' });
      const h = await native.fsHome();
      sep = h.sep;
      await load(h.home);
      return;
    }
    kind = 'server';
    // "s:<linager>:<machine>"; a choice kept before there were several servers is "s:<machine>" on the window's own server
    const m = /^s:([0-9a-f]{16}):(.+)$/.exec(v);
    linager = m ? m[1] : thisLinager;
    serverId = m ? m[2] : v.slice(2);
    onstate({ kind: 'server', id: serverId, path: '', server: linager });
    const s = servers.find((x) => x.sid === linager && x.id === serverId);
    first = s ? filesStart(s.os) : '/root';
  }

  /** The machines of one Linager server, asked for with its own sign-in. */
  async function machinesOf(sid: string): Promise<typeof servers> {
    try {
      return (await forServer(sid, api).serversAll()).map((x) => ({ sid, id: x.id, name: x.name, os: x.os, online: x.online }));
    } catch {
      return [];
    }
  }

  onMount(async () => {
    // the other Linager servers that are open: their state and the rights on them (a machine is offered where the person has the files)
    const others = known.list.filter((p) => p.open && p.id !== thisLinager);
    await Promise.allSettled(others.map((p) => checkServer(p.id, (x) => setMe(x, p.id))));
    const all = await Promise.all([thisLinager, ...others.filter((p) => p.state === 'ok' && hasModuleOn(p.id, 'files')).map((p) => p.id)].map(machinesOf));
    servers = all.flat();
    const saved = getPref(KEY) ?? 'local';
    const key = /^s:[0-9a-f]{16}:/.test(saved) ? saved : saved.startsWith('s:') ? `s:${thisLinager}:${saved.slice(2)}` : saved;
    const ok = saved === 'local' || servers.some((s) => `s:${s.sid}:${s.id}` === key && s.online);
    await choose(ok ? saved : 'local');
  });

  /** Reads the folder again (the first panel calls it when a transfer is over). */
  export function reload(): Promise<boolean> {
    if (kind === 'server') return inner?.reload() ?? Promise.resolve(false);
    return load(path);
  }

  const noop = (): void => undefined;
  export const cutChosen = (): void => (kind === 'server' ? inner?.cutChosen() : noop());
  export const copyChosen = (): void => (kind === 'server' ? inner?.copyChosen() : noop());
  export const pasteHere = (): void => (kind === 'server' ? inner?.pasteHere() : noop());
  export const renameChosen = (): void => (kind === 'server' ? inner?.renameChosen() : noop());
  export const removeChosen = (): void => (kind === 'server' ? inner?.removeChosen() : noop());
  export const chooseFiles = (): void => (kind === 'server' ? inner?.chooseFiles() : noop());
  export const downloadChosen = (): void => (kind === 'server' ? inner?.downloadChosen() : noop());
  export const showProps = (): void => (kind === 'server' ? inner?.showProps() : noop());
  export function createNew(what: 'dir' | 'file'): void {
    if (kind === 'server') inner?.createNew(what);
    else if (what === 'dir') void mkdir();
  }
  export function setSort(key: SortKey, dir?: SortDir): void {
    if (kind === 'server') return inner?.setSort(key, dir);
    if (dir) {
      sortKey = key;
      sortDir = dir;
    } else ({ key: sortKey, dir: sortDir } = clickSort({ key: sortKey, dir: sortDir }, key));
  }
  export function setQuery(q: string): void {
    if (kind === 'server') inner?.setQuery(q);
    else query = q;
  }
  const goBack = (): void => {
    const to = walk.prev(path);
    if (to !== null) void load(to, 'walk');
    syncWalk();
  };
  const goForward = (): void => {
    const to = walk.next(path);
    if (to !== null) void load(to, 'walk');
    syncWalk();
  };
  $effect(() => {
    if (kind !== 'local') return;
    onpane({ kind: 'local', count: shown.length, selected: chosen.length, canPaste: false, canCreate: !!path, sortKey, sortDir, query, path, names: chosen.map((e) => e.name) });
  });
  const root = $derived({ icon: 'laptop', label: t('files.peer.local'), path: sep === '\\' ? (localCrumbs(path, sep)[0]?.path ?? path) : '/' });
  const steps = $derived(sep === '\\' ? localCrumbs(path, sep) : localCrumbs(path, sep).slice(1));

  const join = (dir: string, name: string): string => (dir.endsWith(sep) ? dir + name : dir + sep + name);
  const fmtDate = (s: number): string => new Date(s * 1000).toLocaleString(undefined, { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' });

  function pick(e: FsEntry, ev: MouseEvent): void {
    if (ev.metaKey || ev.ctrlKey) sel = { ...sel, [e.name]: !sel[e.name] };
    else sel = { [e.name]: true };
  }
  const open = (e: FsEntry): void => {
    if (e.dir) void load(join(path, e.name));
  };

  async function mkdir(): Promise<void> {
    const name = await promptAsk({
      title: t('files.promptDir'), label: `${t('files.nameLabel')} · ${t('files.inDir', { path })}`, ok: t('files.create'),
      check: (v) => (!v ? t('files.err.nameEmpty') : /[/\\]/.test(v) ? t('files.err.nameSlash') : v === '.' || v === '..' ? t('files.err.nameReserved') : ''),
    });
    if (name === null) return;
    try {
      await native.fsMkdir(join(path, name));
      await load(path);
    } catch {
      showToast(t('files.err'));
    }
  }

  function menuFor(list: FsEntry[], ev: MouseEvent): void {
    ev.preventDefault();
    const items: CtxItem[] = [];
    const one = list.length === 1 ? list[0] : null;
    if (one?.dir) items.push({ key: 'open', label: t('files.menu.open'), icon: 'folder', onselect: () => open(one) });
    if (list.length > 0) items.push({ key: 'send', label: t('files.menu.transferBack'), icon: 'arrow-left-right', onselect: () => ontransfer(list.map((x) => x.name)) });
    items.push({ key: 'mkdir', label: t('files.newFolder'), icon: 'folder-plus', separated: list.length > 0, onselect: () => void mkdir() });
    items.push({ key: 'refresh', label: t('files.refresh'), icon: 'refresh-cw', onselect: () => void load(path) });
    menu = { x: ev.clientX, y: ev.clientY, items };
  }
  function rowMenu(e: FsEntry, ev: MouseEvent): void {
    ev.stopPropagation();
    if (!sel[e.name]) sel = { [e.name]: true };
    menuFor(chosen, ev);
  }

  function dragStart(e: FsEntry, ev: DragEvent): void {
    if (!sel[e.name]) sel = { [e.name]: true };
    const payload: DragPayload = { side: 'peer', names: chosen.map((x) => x.name) };
    ev.dataTransfer?.setData(DRAG_TYPE, JSON.stringify(payload));
    if (ev.dataTransfer) ev.dataTransfer.effectAllowed = 'copy';
  }
  function onDrop(ev: DragEvent): void {
    ev.preventDefault();
    dragging = false;
    const raw = ev.dataTransfer?.getData(DRAG_TYPE);
    if (!raw) return;
    try {
      const p = JSON.parse(raw) as DragPayload;
      if (p.side === 'main') ondropped(p);
    } catch {
      // not ours
    }
  }
</script>

{#snippet head(key: SortKey, label: string, right = false)}
  <th class:r={right} aria-sort={sortKey === key ? (sortDir === 1 ? 'ascending' : 'descending') : 'none'}>
    <button type="button" class="fm-th" onclick={() => setSort(key)}>{label}{#if sortKey === key}<Icon name={sortDir === 1 ? 'chevron-up' : 'chevron-down'} size={12} />{/if}</button>
  </th>
{/snippet}

{#if kind === 'server'}
  {#key `${linager}:${serverId}`}
    <FilesView bind:this={inner} id={serverId} {linager} title={serverName} {nativeWindows} {win} start={first} side="peer" source={sources} view={look}
      dual={{ on: true, peerReady: ready }} onstate={onpane} onpath={(p) => onstate({ kind: 'server', id: serverId, path: p, server: linager })} {ontransfer} {ondropped} {onchange} />
  {/key}
{:else}
<div class="fmv">
  <FilesAddress {root} bind:this={address} {path} {style} folders={folderNames} ongo={jump} recent={recents} crumbs={steps.map((c) => ({ name: c.name, path: c.path }))} keep={2} {canBack} {canForward} canUp={!!parent} onback={goBack} onforward={goForward} onup={() => void load(parent)}
    onopen={(p) => void load(p)} onrefresh={() => void load(path)} sources={sources} />
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_static_element_interactions, a11y_click_events_have_key_events -->
  <div class="fm-list" bind:this={listEl} use:band={{ start: bandStart, pick: bandPick }} class:drop={dragging} tabindex="0" oncontextmenu={(ev) => { sel = {}; menuFor([], ev); }} onclick={(e) => e.target === e.currentTarget && (sel = {})}
    ondragover={(e) => { if (e.dataTransfer?.types.includes(DRAG_TYPE)) { e.preventDefault(); dragging = true; } }} ondragleave={() => (dragging = false)} ondrop={onDrop}>
    {#if error}<div class="err" style="margin:10px">{error}</div>{/if}
    <table class="tbl compact">
      <thead><tr>
        {@render head('name', t('files.name'))}
        {#if look === 'details'}{@render head('date', t('files.modified'))}{@render head('size', t('files.size'), true)}{/if}
      </tr></thead>
      <tbody>
        {#each shown as e (e.name)}
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
          <tr class="fr" class:sel={sel[e.name]} data-name={e.name} draggable={sel[e.name] ? 'true' : 'false'} ondragstart={(ev) => dragStart(e, ev)} onclick={(ev) => { ev.stopPropagation(); pick(e, ev); }} ondblclick={() => open(e)} oncontextmenu={(ev) => rowMenu(e, ev)}>
            <td><span class="fm-nm" class:dirn={e.dir} draggable="true"><Icon name={e.dir ? 'folder' : 'file-text'} size={14} />{e.name}</span></td>
            {#if look === 'details'}<td class="mono dim">{e.mtime ? fmtDate(e.mtime) : ''}</td><td class="mono r">{e.dir ? '—' : fmtBytes(e.size)}</td>{/if}
          </tr>
        {:else}
          <tr><td colspan={look === 'details' ? 3 : 1} class="dim">{loading ? t('dash.loading') : query.trim() ? t('files.noMatch') : t('files.empty')}</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
  <div class="fm-status"><span>{t('files.status.items', { n: shown.length })}{#if chosen.length > 0}{' · '}{t('files.status.chosen', { n: chosen.length, size: fmtBytes(chosen.reduce((a, e) => a + (e.dir ? 0 : e.size), 0)) })}{/if}</span></div>
</div>
{/if}
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

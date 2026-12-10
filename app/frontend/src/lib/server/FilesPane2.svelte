<script lang="ts">
  import { filesStart } from '../status';
  import { onMount } from 'svelte';
  import { api } from '../api';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { promptAsk } from '../dialogs.svelte';
  import CustomSelect from '../CustomSelect.svelte';
  import Icon from '../Icon.svelte';
  import { band } from '../files-band';
  import FilesView from './FilesView.svelte';
  import { showToast } from '../toast';
  import { localCrumbs } from './path-crumbs';
  import { t } from '../i18n.svelte';
  import { native, type FsEntry } from '../native';
  import { getPref, setPref } from '../prefs';
  import { fmtBytes } from '../status';
  import { DRAG_TYPE, type DragPayload } from '../files-drag';

  // The second panel of the file manager: the disk of this computer, or the files of another server (the same view as the first panel,
  // with all its actions). Files are dragged out of it (or sent with "Transfer") into the first panel, and dragged into it from there;
  // the application moves them (internal/xfer).
  let { thisServer, nativeWindows, win = false, ready, ontransfer, ondropped, onstate, onchange }: {
    /** The server of the first panel (offered too: copying inside one server goes through the panel as well). */
    thisServer: string;
    nativeWindows: boolean;
    win?: boolean;
    /** The first panel has a folder to send files to. */
    ready: boolean;
    ontransfer: (names: string[]) => void;
    ondropped: (p: DragPayload) => void;
    /** Where the panel is now: the side and its folder (the first panel needs it to start a transfer). */
    onstate: (s: { kind: 'local' | 'server'; id: string; path: string }) => void;
    /** Files of a server were made, changed or removed here. */
    onchange: () => void;
  } = $props();

  const KEY = 'linager.files.peer';
  let kind = $state<'local' | 'server'>('local');
  let serverId = $state('');
  let path = $state('');
  let sep = $state('/');
  let parent = $state('');
  let view = $state<FilesView | null>(null);
  // the first folder of the chosen server ('' while another one is being chosen)
  let first = $state('');
  let entries = $state<FsEntry[]>([]);
  let servers = $state<{ id: string; name: string; os: string; online: boolean }[]>([]);
  let error = $state('');
  let loading = $state(false);
  let sel = $state<Record<string, boolean>>({});
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  let dragging = $state(false);

  const chosen = $derived(entries.filter((e) => sel[e.name]));

  // selecting with the mouse: with Ctrl, Cmd or Shift the box adds to what was selected
  let banded: Record<string, boolean> = {};
  const bandStart = (add: boolean): void => {
    banded = add ? { ...sel } : {};
  };
  const bandPick = (names: string[]): void => {
    sel = { ...banded, ...Object.fromEntries(names.map((n) => [n, true])) };
  };
  const value = $derived(kind === 'local' ? 'local' : `s:${serverId}`);
  const options = $derived([
    { v: 'local', t: t('files.peer.local'), i: 'monitor' },
    ...servers.filter((s) => s.online).map((s) => ({ v: `s:${s.id}`, t: s.name, i: 'server' })),
  ]);
  const serverName = $derived(servers.find((s) => s.id === serverId)?.name ?? '');
  const same = $derived(thisServer === serverId ? t('files.peer.same') : '');

  async function load(p: string): Promise<boolean> {
    loading = true;
    error = '';
    try {
      const r = await native.fsList(p);
      path = r.path;
      parent = r.parent;
      entries = r.entries.slice().sort((a, b) => Number(b.dir) - Number(a.dir) || a.name.localeCompare(b.name));
      sel = {};
      onstate({ kind, id: serverId, path });
      return true;
    } catch {
      error = t('files.err');
      return false;
    } finally {
      loading = false;
    }
  }

  async function choose(v: string): Promise<void> {
    setPref(KEY, v);
    if (v === 'local') {
      kind = 'local';
      serverId = '';
      onstate({ kind: 'local', id: '', path: '' });
      const h = await native.fsHome();
      sep = h.sep;
      await load(h.home);
      return;
    }
    kind = 'server';
    serverId = v.slice(2);
    onstate({ kind: 'server', id: serverId, path: '' });
    const s = servers.find((x) => x.id === serverId);
    first = s ? filesStart(s.os) : '/root';
  }

  onMount(async () => {
    try {
      servers = await api.serversAll();
    } catch {
      servers = [];
    }
    const saved = getPref(KEY) ?? 'local';
    const ok = saved === 'local' || servers.some((s) => `s:${s.id}` === saved && s.online);
    await choose(ok ? saved : 'local');
  });

  /** Reads the folder again (the first panel calls it when a transfer is over). */
  export function reload(): Promise<boolean> {
    if (kind === 'server') return view?.reload() ?? Promise.resolve(false);
    return load(path);
  }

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

{#snippet choice()}
  <div class="pe-sel"><CustomSelect value={value} {options} icon="" small onchange={(v) => void choose(v)} /></div>
{/snippet}

{#if kind === 'server'}
  {#key serverId}
    <FilesView bind:this={view} id={serverId} title={serverName} {nativeWindows} {win} start={first} side="peer" lead={choice} sub={same}
      dual={{ on: true, peerReady: ready }} onpath={(p) => onstate({ kind: 'server', id: serverId, path: p })} {ontransfer} {ondropped} {onchange} />
  {/key}
{:else}
<div class="fmv">
  <div class="fm-bar">
    {@render choice()}
    <span class="grow"></span>
    <button class="btn sm icon" type="button" title={t('files.up')} aria-label={t('files.up')} disabled={!parent} onclick={() => void load(parent)}><Icon name="folder-up" size={14} /></button>
    <button class="btn sm icon" type="button" title={t('files.newFolder')} aria-label={t('files.newFolder')} onclick={() => void mkdir()}><Icon name="folder-plus" size={14} /></button>
    <button class="btn sm icon" type="button" title={t('files.refresh')} aria-label={t('files.refresh')} onclick={() => void load(path)}><Icon name="refresh-cw" size={14} /></button>
  </div>
  <div class="fm-note pe-path" title={path}>
    <div class="crumbs">{#each localCrumbs(path, sep) as c, i (c.path)}{#if i > 0}<i>{sep}</i>{/if}<button type="button" onclick={() => void load(c.path)}>{c.name}</button>{/each}</div>
  </div>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_static_element_interactions, a11y_click_events_have_key_events -->
  <div class="fm-list" use:band={{ start: bandStart, pick: bandPick }} class:drop={dragging} tabindex="0" oncontextmenu={(ev) => { sel = {}; menuFor([], ev); }} onclick={(e) => e.target === e.currentTarget && (sel = {})}
    ondragover={(e) => { if (e.dataTransfer?.types.includes(DRAG_TYPE)) { e.preventDefault(); dragging = true; } }} ondragleave={() => (dragging = false)} ondrop={onDrop}>
    {#if error}<div class="err" style="margin:10px">{error}</div>{/if}
    <table class="tbl compact">
      <thead><tr><th>{t('files.name')}</th><th class="r">{t('files.size')}</th><th>{t('files.modified')}</th></tr></thead>
      <tbody>
        {#each entries as e (e.name)}
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
          <tr class="fr" class:sel={sel[e.name]} data-name={e.name} draggable={sel[e.name] ? 'true' : 'false'} ondragstart={(ev) => dragStart(e, ev)} onclick={(ev) => { ev.stopPropagation(); pick(e, ev); }} ondblclick={() => open(e)} oncontextmenu={(ev) => rowMenu(e, ev)}>
            <td><span class="fm-nm" draggable="true"><Icon name={e.dir ? 'folder' : 'file-text'} size={14} />{e.name}{e.dir ? '/' : ''}</span></td>
            <td class="mono r">{e.dir ? '—' : fmtBytes(e.size)}</td><td class="mono dim">{e.mtime ? fmtDate(e.mtime) : ''}</td>
          </tr>
        {:else}
          <tr><td colspan="3" class="dim">{loading ? t('dash.loading') : t('files.empty')}</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
</div>
{/if}
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

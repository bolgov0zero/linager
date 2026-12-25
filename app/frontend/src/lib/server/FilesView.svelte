<script lang="ts">
  import { ApiError, forServer, getActiveServer, serverApi2, type ExtractMode, type FileConflictMode, type FileEntry } from '../api';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { confirmAsk, promptAsk } from '../dialogs.svelte';
  import FileProps from '../FileProps.svelte';
  import { clipboard, startDownload } from '../files-clip.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import { native } from '../native';
  import { fmtBytes } from '../status';
  import { DRAG_TYPE, type DragPayload } from '../files-drag';
  import { archiveErrorKey, archiveName, folderOf, isZip, type ArchiveLine } from './archive';
  import FilesAddress from './FilesAddress.svelte';
  import { Walk } from './files-nav';
  import type { ListView, PaneState } from './files-pane';
  import { clickSort, sortEntries, type SortCols, type SortDir, type SortKey } from './files-sort';
  import { typeLabel } from './files-type';
  import { serverCrumbs } from './path-crumbs';
  import { goTyped, type PathStyle } from './path-input';
  import { addRecent, readRecent, recentKey, writeRecent } from './recent-paths';
  import { getPref, setPref } from '../prefs';
  import { tick } from 'svelte';
  import { band } from '../files-band';
  import { plainFiles, readDrop, topFolders, type Dropped } from './upload-tree';

  let { id, title, nativeWindows, start = '/root', win = false, dual = null, side = 'main', source, view = 'details', onstate, onpath, ontransfer, ondropped, onchange, linager = getActiveServer() }: {
    id: string; title: string; nativeWindows: boolean; start?: string; win?: boolean;
    /** The Linager server (profile) the machine is on: the panel talks to it (the left panel may show a machine of another server). */
    linager?: string;
    /** The two panels: whether both are there (then no tree, fewer columns), and whether the other one has a folder to send files to. */
    dual?: { on: boolean; peerReady: boolean } | null;
    /** Which of the two this is: "peer" is the left one. */
    side?: DragPayload['side'];
    /** The left panel: the places it may show (the arrow beside the root of the address offers them). */
    source?: { items: { id: string; label: string; icon: string; checked: boolean; header?: boolean; hint?: string }[]; onpick: (id: string) => void };
    /** All the columns, or the names alone. */
    view?: ListView;
    /** How the panel stands (the common bar enables its buttons by it). */
    onstate?: (s: PaneState) => void;
    /** The folder shown changed (the transfers start from it). */
    onpath?: (p: string) => void;
    /** "Transfer": send these names to the other panel. */
    ontransfer?: (names: string[]) => void;
    /** Something from the other panel was dropped on this one. */
    ondropped?: (p: DragPayload) => void;
    /** Files were made, changed or removed here (the other panel may show the same folder). */
    onchange?: () => void;
  } = $props();

  /** The calls of this panel go to the Linager server of its machine. */
  // svelte-ignore state_referenced_locally
  const sapi = forServer(linager, serverApi2);

  // svelte-ignore state_referenced_locally
  let path = $state(start);
  let entries = $state<FileEntry[]>([]);
  let error = $state('');
  let loading = $state(false);
  let shown = false; // a folder is on the screen
  // the folder tree: the folders met so far, and which are open
  let kids = $state<Record<string, string[]>>({});
  let open = $state<Record<string, boolean>>({ '/': true });
  // the selection (names in the folder), the anchor of a range, the context menu, the dialog of properties
  let sel = $state<Record<string, boolean>>({});
  let anchor = '';
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  let propsPath = $state('');
  let note = $state<{ text: string; bad: boolean } | null>(null);
  let upload = $state<{ name: string; index: number; total: number; pct: number; stop: AbortController } | null>(null);
  let picker = $state<HTMLInputElement | null>(null);
  let noteTimer: ReturnType<typeof setTimeout> | undefined;
  let dragging = $state(false);

  const join = (p: string, n: string): string => (p === '/' ? '/' + n : p + '/' + n);
  const parent = (p: string): string => p.replace(/\/[^/]+\/?$/, '') || '/';
  const crumbs = $derived(serverCrumbs(path));
  const chosen = $derived(entries.filter((e) => sel[e.name]));
  // the order and the search of the panel; what is chosen is kept while the list is filtered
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
  const cols: SortCols<FileEntry> = { name: (e) => e.name, dir: (e) => e.type === 'dir', mtime: (e) => e.mtime, size: (e) => e.size, type: (e) => typeLabel(e.name, e.type, t) };
  const shownEntries = $derived(sortEntries(query.trim() ? entries.filter((e) => e.name.toLowerCase().includes(query.trim().toLowerCase())) : entries, sortKey, sortDir, cols));
  // one panel: the tree, and all the columns; two panels: no tree, and the columns that fit
  const wide = $derived(!dual?.on && view === 'details');
  const chosenBytes = $derived(chosen.reduce((a, e) => a + (e.type === 'file' ? e.size : 0), 0));
  const ncols = $derived(view === 'list' ? 1 : wide ? 6 : 3);

  // selecting with the mouse: with Ctrl, Cmd or Shift the box adds to what was selected
  let banded: Record<string, boolean> = {};
  const bandStart = (add: boolean): void => {
    banded = add ? { ...sel } : {};
  };
  const bandPick = (names: string[]): void => {
    sel = { ...banded, ...Object.fromEntries(names.map((n) => [n, true])) };
  };
  const clip = $derived(clipboard.clip && clipboard.clip.serverId === id ? clipboard.clip : null);

  function say(text: string, bad = false): void {
    note = { text, bad };
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => (note = null), bad ? 8000 : 4000);
  }
  const why = (e: unknown): string => (e instanceof ApiError && e.code ? e.code : t('sp.err.action'));

  async function list(p: string): Promise<FileEntry[]> {
    return (await sapi.files(id, p)).entries;
  }

  // the address line: how this machine writes its paths (a Windows one names its drives at the top), and where it went lately
  const style = $derived<PathStyle>(/^\/[A-Za-z]:/.test(path) || (!!kids['/']?.length && kids['/'].every((n) => /^[A-Za-z]:$/.test(n))) ? 'panel-win' : 'unix');
  // svelte-ignore state_referenced_locally
  const recentAt = recentKey(`${linager}:${id}`);
  const recents = (): string[] => readRecent(getPref(recentAt));
  const remember = (p: string): void => setPref(recentAt, writeRecent(addRecent(recents(), p.replace(/(.)\/+$/, '$1'))));
  let address = $state<FilesAddress | null>(null);
  let listEl = $state<HTMLDivElement | null>(null);
  export const editAddress = (): void => void address?.edit();

  async function jump(target: string): Promise<boolean> {
    let picked = '';
    const ok = await goTyped(target, style, {
      list: async (d) => (await list(d)).map((e) => ({ name: e.name, dir: e.type === 'dir' })),
      open: (d) => go(d, false, 'new', true),
      select: (n) => (picked = n),
    });
    if (!ok) return false;
    if (picked) {
      query = '';
      sel = { [picked]: true };
      anchor = picked;
    }
    await tick();
    listEl?.focus({ preventScroll: true });
    if (picked) listEl?.querySelector(`tr[data-name="${CSS.escape(picked)}"]`)?.scrollIntoView({ block: 'nearest' });
    return true;
  }
  const folderNames = async (d: string): Promise<string[]> => (await list(d)).filter((e) => e.type === 'dir').map((e) => e.name);

  /** `quiet`: the address line says itself that a folder cannot be opened. */
  async function go(p: string, keepSel = false, how: 'new' | 'walk' = 'new', quiet = false): Promise<boolean> {
    loading = true;
    error = '';
    try {
      const e = await list(p);
      if (p !== path) {
        keepSel = false;
        query = '';
        if (shown && how === 'new') walk.go(path, p);
      }
      if (how === 'new' && (p !== path || !shown)) remember(p);
      path = p;
      syncWalk();
      shown = true;
      onpath?.(p);
      entries = e;
      if (!keepSel) sel = {};
      kids[p] = e.filter((x) => x.type === 'dir').map((x) => x.name).sort();
      // the way to this folder is open in the tree
      let acc = '/';
      open['/'] = true;
      const above = ['/'];
      for (const part of p.split('/').filter(Boolean)) {
        acc = join(acc, part);
        open[acc] = true;
        above.push(acc);
      }
      // the folders on the way are shown with their children (a start deep in the tree has no other way to fill them)
      for (const a of above) {
        if (kids[a] === undefined) {
          list(a).then((x) => (kids[a] = x.filter((y) => y.type === 'dir').map((y) => y.name).sort())).catch(() => undefined);
        }
      }
    } catch {
      if (!quiet) {
        if (shown) say(t('files.err'), true);
        else error = t('files.err');
      }
      return false;
    } finally {
      loading = false;
    }
    return true;
  }

  /** Reads the folder again (after a transfer). */
  export function reload(): Promise<boolean> {
    return go(path, true);
  }

  async function toggle(p: string): Promise<void> {
    if (open[p]) {
      open[p] = false;
      return;
    }
    open[p] = true;
    if (!kids[p]) {
      try {
        kids[p] = (await list(p)).filter((x) => x.type === 'dir').map((x) => x.name).sort();
      } catch {
        kids[p] = [];
      }
    }
  }

  // the agent works as root: its home folder first, the top of the tree when there is none (Windows)
  $effect(() => {
    const p = start;
    void go(p).then((ok) => !ok && p !== '/' && go('/'));
  });

  function openEntry(e: FileEntry): void {
    if (e.type === 'dir') void go(join(path, e.name));
    else if (e.type === 'file') void native.openWindow('editor', id, e.name, nativeWindows, join(path, e.name), false, linager);
  }
  const fmtDate = (s: number): string => new Date(s * 1000).toLocaleString(undefined, { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' });

  // ---- selection ----
  function pick(e: FileEntry, ev: MouseEvent): void {
    if (ev.shiftKey && anchor) {
      const a = shownEntries.findIndex((x) => x.name === anchor), b = shownEntries.findIndex((x) => x.name === e.name);
      const [lo, hi] = a < b ? [a, b] : [b, a];
      sel = Object.fromEntries(shownEntries.slice(lo, hi + 1).map((x) => [x.name, true]));
    } else if (ev.metaKey || ev.ctrlKey) {
      sel = { ...sel, [e.name]: !sel[e.name] };
      anchor = e.name;
    } else {
      sel = { [e.name]: true };
      anchor = e.name;
    }
  }

  // ---- names ----
  const checkName = (v: string): string => (!v ? t('files.err.nameEmpty') : v.includes('/') ? t('files.err.nameSlash') : v === '.' || v === '..' ? t('files.err.nameReserved') : '');

  async function create(kind: 'dir' | 'file'): Promise<void> {
    const name = await promptAsk({ title: kind === 'dir' ? t('files.promptDir') : t('files.promptFile'), label: `${t('files.nameLabel')} · ${t('files.inDir', { path })}`, ok: t('files.create'), check: checkName });
    if (name === null) return;
    try {
      if (kind === 'dir') await sapi.fileMkdir(id, join(path, name));
      else await sapi.fileCreate(id, join(path, name));
      say(t('files.created', { name }));
      await go(path, true);
      if (kind === 'dir') kids[path] = entries.filter((x) => x.type === 'dir').map((x) => x.name).sort();
      onchange?.();
    } catch (e) {
      say(why(e), true);
    }
  }

  async function renameEntry(e: FileEntry): Promise<void> {
    const name = await promptAsk({ title: t('files.promptRename'), label: t('files.nameLabel'), value: e.name, ok: t('files.rename.submit'), check: (v) => checkName(v) || (v === e.name ? t('files.err.nameEmpty') : '') });
    if (name === null) return;
    try {
      await sapi.fileRename(id, join(path, e.name), name);
      say(t('files.renamed', { name }));
      await go(path);
      onchange?.();
    } catch (er) {
      say(why(er), true);
    }
  }

  async function removeEntries(list: FileEntry[]): Promise<void> {
    if (list.length === 0) return;
    const one = list[0];
    const ok = await confirmAsk(list.length === 1
      ? { title: t('files.deleteTitle'), text: t(one.type === 'dir' ? 'files.deleteDir' : 'files.deleteFile', { path: join(path, one.name) }), ok: t('files.delete'), danger: true }
      : { title: t('files.deleteManyTitle'), text: t('files.deleteMany', { n: list.length }), ok: t('files.delete'), danger: true });
    if (!ok) return;
    let done = 0;
    for (const e of list) {
      try {
        await sapi.fileDelete(id, join(path, e.name));
        done++;
      } catch (er) {
        say(`${e.name}: ${why(er)}`, true);
      }
    }
    if (done > 0) say(list.length === 1 ? t('files.deleted', { name: one.name }) : t('files.deletedMany', { n: done }));
    await go(path);
    onchange?.();
  }

  // ---- clipboard ----
  function setClip(mode: 'cut' | 'copy'): void {
    clipboard.clip = { mode, serverId: id, dir: path, names: chosen.map((e) => e.name) };
    say(t(mode === 'cut' ? 'files.cut' : 'files.copied', { n: chosen.length }));
  }

  async function pasteInto(target: string): Promise<void> {
    const c = clip;
    if (!c) return;
    await place(c.mode, c.names, c.dir, target);
    if (c.mode === 'cut') clipboard.clip = null;
  }

  /** Moves or copies the names of one folder into another; a name that is taken is asked about. */
  async function place(how: 'cut' | 'copy', names: string[], from: string, target: string): Promise<void> {
    let done = 0;
    const failed: string[] = [];
    for (const name of names) {
      const src = join(from, name);
      if (how === 'cut' && from === target) continue;
      let mode: FileConflictMode = 'fail';
      for (;;) {
        try {
          if (how === 'cut') await sapi.fileMove(id, src, target, mode);
          else await sapi.fileCopy(id, src, target, mode);
          done++;
          break;
        } catch (e) {
          if (mode === 'fail' && e instanceof ApiError && e.status === 409) {
            // the name is taken: replace it, or keep both under a free name
            mode = (await confirmAsk({ title: t('files.conflict.title'), text: t('files.conflict.text', { name }), ok: t('files.conflict.overwrite'), cancel: t('files.conflict.keep'), danger: true })) ? 'overwrite' : 'keep';
            continue;
          }
          failed.push(name);
          break;
        }
      }
    }
    say(failed.length ? t('files.paste.failed', { list: failed.join(', ') }) : t(how === 'cut' ? 'files.move.done' : 'files.paste.done', { n: done }), failed.length > 0);
    await go(path);
    // the tree shows the folders that went from one place to the other
    for (const p of [from, target]) if (kids[p]) kids[p] = (await list(p).catch(() => [])).filter((x) => x.type === 'dir').map((x) => x.name).sort();
    onchange?.();
  }

  // ---- moving by drag inside the panel ----
  let held = $state<{ from: string; names: string[] } | null>(null); // what is dragged out of the list of this panel
  let over = $state(''); // the folder under the pointer

  /** A folder takes what is dragged unless it is where the things already are, or one of them (or lies inside it). */
  function takes(target: string): boolean {
    const h = held;
    if (!h || target === h.from) return false;
    return !h.names.some((n) => target === join(h.from, n) || target.startsWith(join(h.from, n) + '/'));
  }
  function overFolder(target: string, ev: DragEvent): void {
    if (!takes(target)) return;
    ev.preventDefault();
    ev.stopPropagation();
    over = target;
    dragging = false;
    if (ev.dataTransfer) ev.dataTransfer.dropEffect = 'move';
  }
  function leaveFolder(target: string): void {
    if (over === target) over = '';
  }
  function dragEnd(): void {
    held = null;
    over = '';
  }
  async function dropFolder(target: string, ev: DragEvent): Promise<void> {
    const h = held;
    if (!h || !takes(target)) return;
    ev.preventDefault();
    ev.stopPropagation();
    dragEnd();
    // a drag is easy to do by accident, and the agent works as root: the move is confirmed
    const text = h.names.length === 1 ? t('files.move.text', { name: h.names[0], path: target }) : t('files.move.textMany', { n: h.names.length, path: target });
    if (await confirmAsk({ title: t('files.move.title'), text, ok: t('files.move.ok') })) await place('cut', h.names, h.from, target);
  }

  // ---- download and upload ----
  async function save(url: string, name: string): Promise<void> {
    say(t('files.downloading', { name }));
    try {
      const to = await startDownload(url, name);
      if (to) say(t('files.downloaded', { path: to }));
      else note = null;
    } catch (e) {
      say(why(e), true);
    }
  }
  const downloadOne = (e: FileEntry): Promise<void> => save(sapi.fileDownloadUrl(id, join(path, e.name)), e.name);
  function downloadZip(list: FileEntry[]): Promise<void> {
    const names = list.map((e) => e.name);
    return save(sapi.fileZipUrl(id, path, names), names.length === 1 ? `${names[0]}.zip` : 'files.zip');
  }

  /** Uploads files, and folders with what is in them, into the folder that is shown now. */
  async function send(d: Dropped): Promise<void> {
    if (upload || (d.files.length === 0 && d.dirs.length === 0)) return;
    const into = path; // the person may walk elsewhere while it goes
    const tops = topFolders(d);
    const taken = tops.filter((n) => entries.some((e) => e.name === n));
    if (taken.length > 0) {
      const blocked = taken.find((n) => entries.some((e) => e.name === n && e.type !== 'dir'));
      if (blocked) return say(t('files.upload.notFolder', { name: blocked }), true);
      if (!(await confirmAsk({ title: t('files.upload.mergeTitle'), text: t('files.upload.merge', { names: taken.join(', ') }), ok: t('files.upload.mergeOk'), danger: true }))) return;
    }
    const stop = new AbortController();
    const total = d.files.length;
    const failed: string[] = [];
    let sent = 0;
    upload = { name: tops[0] ?? d.files[0].path, index: 0, total, pct: 0, stop };
    for (const dir of d.dirs) {
      if (stop.signal.aborted) break;
      try {
        await sapi.fileMkdir(id, join(into, dir));
      } catch (e) {
        if (!(e instanceof ApiError && e.status === 409)) failed.push(`${dir}: ${why(e)}`); // a folder that is there is merged with
      }
    }
    for (let i = 0; i < total && !stop.signal.aborted; i++) {
      const f = d.files[i];
      upload = { name: f.path, index: i + 1, total, pct: 0, stop };
      try {
        await sapi.uploadFile(id, join(into, f.path), f.file, (p) => upload && (upload.pct = Math.round(p * 100)), stop.signal);
        sent++;
      } catch (e) {
        if (!stop.signal.aborted) failed.push(`${f.path}: ${why(e)}`);
      }
    }
    upload = null;
    if (stop.signal.aborted) say(t('files.upload.cancelled', { n: sent }));
    else if (failed.length === 1) say(t('files.upload.failOne', { error: failed[0] }), true);
    else if (failed.length > 1) say(t('files.upload.failMany', { n: failed.length, error: failed[0] }), true);
    else if (tops.length > 0) say(t('files.upload.tree', { n: sent }));
    await go(path, true);
    if (tops.length > 0) kids[path] = entries.filter((x) => x.type === 'dir').map((x) => x.name).sort();
    onchange?.();
  }
  function onPick(): void {
    const f = [...(picker?.files ?? [])];
    if (picker) picker.value = '';
    void send(plainFiles(f));
  }
  function onDrop(e: DragEvent): void {
    e.preventDefault();
    dragging = false;
    const raw = e.dataTransfer?.getData(DRAG_TYPE);
    if (raw) {
      // from the other panel
      try {
        const p = JSON.parse(raw) as DragPayload;
        if (p.side !== side) ondropped?.(p);
      } catch {
        // not ours
      }
      return;
    }
    if (e.dataTransfer) void readDrop(e.dataTransfer).then(send, () => say(t('files.upload.tooMany'), true));
  }
  function dragStart(e: FileEntry, ev: DragEvent): void {
    if (!sel[e.name]) {
      sel = { [e.name]: true };
      anchor = e.name;
    }
    const payload: DragPayload = { side, names: chosen.filter((x) => x.type === 'dir' || x.type === 'file').map((x) => x.name) };
    if (payload.names.length === 0) {
      ev.preventDefault(); // a link or a device is not moved by drag
      return;
    }
    held = { from: path, names: payload.names };
    ev.dataTransfer?.setData(DRAG_TYPE, JSON.stringify(payload));
    if (ev.dataTransfer) ev.dataTransfer.effectAllowed = 'copyMove';
  }

  // ---- zip archives ----
  let job = $state<{ text: string; pct: number; stop: AbortController } | null>(null);
  let clash = $state<{ name: string; answer: (m: ExtractMode | null) => void } | null>(null);

  const whyZip = (e: unknown): string => {
    const key = e instanceof ApiError ? archiveErrorKey(e.status, e.code) : '';
    return key ? t(key) : why(e);
  };

  /** Runs one packing or unpacking with its line of progress; null when the person stopped it. */
  async function runZip(text: string, work: (on: (l: ArchiveLine) => void, signal: AbortSignal) => Promise<ArchiveLine>): Promise<ArchiveLine | null> {
    const stop = new AbortController();
    job = { text, pct: 0, stop };
    try {
      return await work((l) => job && (job.pct = l.total > 0 ? Math.min(100, Math.round((l.done / l.total) * 100)) : 0), stop.signal);
    } catch (e) {
      if (stop.signal.aborted) return null;
      throw e;
    } finally {
      job = null;
    }
  }

  async function zipDone(res: ArchiveLine | null, words: (r: ArchiveLine) => string): Promise<void> {
    if (res) say(words(res) + (res.skipped ? ` · ${t('files.zip.skipped', { n: res.skipped })}` : ''));
    else {
      say(t('files.zip.cancelled'));
      setTimeout(() => void go(path, true), 1500); // the device removes what was half made after it hears of the cancel
    }
    await go(path, true);
    kids[path] = entries.filter((x) => x.type === 'dir').map((x) => x.name).sort();
    onchange?.();
  }

  async function compress(list: FileEntry[]): Promise<void> {
    const dir = path;
    const taken = entries.map((e) => e.name);
    const full = (v: string): string => (isZip(v) ? v : `${v}.zip`);
    const typed = await promptAsk({
      title: t('files.zip.title'), label: `${t('files.nameLabel')} · ${t('files.inDir', { path: dir })}`, ok: t('files.zip.submit'),
      value: archiveName(list.map((e) => ({ name: e.name, dir: e.type === 'dir' })), dir, taken),
      check: (v) => checkName(v) || (taken.includes(full(v)) ? t('files.zip.exists') : ''),
    });
    if (typed === null || job) return;
    const name = full(typed);
    try {
      const res = await runZip(t('files.zip.packing', { name }), (on, signal) => sapi.fileCompress(id, dir, list.map((e) => e.name), name, on, signal));
      await zipDone(res, (r) => t('files.zip.packed', { name: r.name ?? name }));
    } catch (e) {
      say(whyZip(e), true);
    }
  }

  async function extract(e: FileEntry, into: 'here' | 'folder'): Promise<void> {
    const archive = join(path, e.name);
    let mode: ExtractMode = 'fail';
    for (;;) {
      if (job) return;
      try {
        const res = await runZip(t('files.zip.unpacking', { name: e.name }), (on, signal) => sapi.fileExtract(id, archive, into, mode, on, signal));
        await zipDone(res, (r) => (r.name ? t('files.zip.unpackedTo', { name: r.name }) : t('files.zip.unpacked', { name: e.name })));
        return;
      } catch (er) {
        if (mode !== 'fail' || !(er instanceof ApiError) || er.status !== 409) {
          say(whyZip(er), true);
          await go(path, true);
          return;
        }
        // something of the archive is already in the folder: the person says what to do, nothing was written yet
        const chosen = await new Promise<ExtractMode | null>((answer) => (clash = { name: e.name, answer }));
        clash = null;
        if (!chosen) return;
        mode = chosen;
      }
    }
  }

  function zipItems(list: FileEntry[]): CtxItem[] {
    const packed = list.filter((e) => e.type === 'dir' || e.type === 'file');
    if (packed.length === 0) return [];
    const one = list.length === 1 && list[0].type === 'file' && isZip(list[0].name) ? list[0] : null;
    const out: CtxItem[] = [{ key: 'compress', label: t('files.menu.compress'), icon: 'box', separated: true, disabled: !!job, onselect: () => void compress(packed) }];
    if (one) {
      out.push({
        key: 'extract', label: t('files.menu.extract'), icon: 'folder', disabled: !!job, children: [
          { key: 'here', label: t('files.menu.extractHere'), onselect: () => void extract(one, 'here') },
          { key: 'to', label: t('files.menu.extractTo', { name: folderOf(one.name) }), onselect: () => void extract(one, 'folder') },
        ],
      });
    }
    return out;
  }

  // ---- the commands of the common bar ----
  export function cutChosen(): void {
    if (chosen.length > 0) setClip('cut');
  }
  export function copyChosen(): void {
    if (chosen.length > 0) setClip('copy');
  }
  export const pasteHere = (): void => void pasteInto(path);
  export function renameChosen(): void {
    if (chosen.length === 1) void renameEntry(chosen[0]);
  }
  export function removeChosen(): void {
    if (chosen.length > 0) void removeEntries(chosen);
  }
  export const createNew = (kind: 'dir' | 'file'): void => void create(kind);
  export function chooseFiles(): void {
    picker?.click();
  }
  export function downloadChosen(): void {
    const one = chosen.length === 1 ? chosen[0] : null;
    if (one && one.type === 'file') void downloadOne(one);
    else if (chosen.length > 0) void downloadZip(chosen);
  }
  export const showProps = (): void => {
    propsPath = chosen.length === 1 ? join(path, chosen[0].name) : path;
  };
  export function setSort(key: SortKey, dir?: SortDir): void {
    if (dir) {
      sortKey = key;
      sortDir = dir;
    } else ({ key: sortKey, dir: sortDir } = clickSort({ key: sortKey, dir: sortDir }, key));
  }
  export const setQuery = (q: string): void => {
    query = q;
  };
  const goBack = (): void => {
    const to = walk.prev(path);
    if (to !== null) void go(to, false, 'walk');
    syncWalk();
  };
  const goForward = (): void => {
    const to = walk.next(path);
    if (to !== null) void go(to, false, 'walk');
    syncWalk();
  };
  $effect(() => {
    onstate?.({
      kind: 'server', count: shownEntries.length, selected: chosen.length, canPaste: !!clip, canCreate: !error && shown, sortKey, sortDir, query, path,
      names: chosen.filter((e) => e.type === 'dir' || e.type === 'file').map((e) => e.name),
    });
  });
  const dnd = $derived({ over, enter: overFolder, leave: leaveFolder, drop: (to: string, ev: DragEvent) => void dropFolder(to, ev) });

  // ---- the context menu ----
  function itemsFor(list: FileEntry[]): CtxItem[] {
    const one = list.length === 1 ? list[0] : null;
    const items: CtxItem[] = [];
    if (list.length > 0) {
      if (one) items.push({ key: 'open', label: t('files.menu.open'), icon: one.type === 'dir' ? 'folder' : 'file-text', disabled: one.type !== 'dir' && one.type !== 'file', onselect: () => openEntry(one) });
      if (one && one.type !== 'dir') items.push({ key: 'dl', label: t('files.menu.download'), icon: 'download', disabled: one.type !== 'file', onselect: () => void downloadOne(one) });
      else items.push({ key: 'zip', label: t('files.menu.downloadZip'), icon: 'download', onselect: () => void downloadZip(list) });
      items.push(...zipItems(list));
      if (dual?.peerReady) items.push({ key: 'transfer', label: t(side === 'main' ? 'files.menu.transfer' : 'files.menu.transferBack'), icon: 'arrow-left-right', separated: true, onselect: () => ontransfer?.(list.filter((e) => e.type === 'dir' || e.type === 'file').map((e) => e.name)) });
      items.push({ key: 'cut', label: t('files.menu.cut'), icon: 'scissors', separated: !dual?.peerReady, onselect: () => setClip('cut') });
      items.push({ key: 'copy', label: t('files.menu.copy'), icon: 'copy', onselect: () => setClip('copy') });
      if (clip) {
        if (one?.type === 'dir') items.push({ key: 'pasteInto', label: t('files.menu.pasteInto'), icon: 'clipboard-paste', onselect: () => void pasteInto(join(path, one.name)) });
        else items.push({ key: 'paste', label: t('files.menu.paste'), icon: 'clipboard-paste', onselect: () => void pasteInto(path) });
      }
      if (one) {
        items.push({ key: 'rename', label: t('files.menu.rename'), icon: 'pencil', separated: true, onselect: () => void renameEntry(one) });
        items.push({ key: 'props', label: t('files.menu.props'), icon: 'info', onselect: () => (propsPath = join(path, one.name)) });
      }
      items.push({ key: 'delete', label: list.length > 1 ? t('files.menu.deleteN', { n: list.length }) : t('files.menu.delete'), icon: 'trash-2', danger: true, separated: true, onselect: () => void removeEntries(list) });
    } else {
      if (clip) items.push({ key: 'paste', label: t('files.menu.paste'), icon: 'clipboard-paste', onselect: () => void pasteInto(path) });
      items.push({ key: 'mkdir', label: t('files.newFolder'), icon: 'folder-plus', separated: !!clip, onselect: () => void create('dir') });
      items.push({ key: 'mkfile', label: t('files.newFile'), icon: 'file-plus', onselect: () => void create('file') });
      items.push({ key: 'upload', label: t('files.upload'), icon: 'upload', onselect: () => picker?.click() });
      items.push({ key: 'refresh', label: t('files.refresh'), icon: 'refresh-cw', onselect: () => void go(path, true) });
      items.push({ key: 'props', label: t('files.menu.props'), icon: 'info', separated: true, onselect: () => (propsPath = path) });
    }
    return items;
  }

  function rowMenu(e: FileEntry, ev: MouseEvent): void {
    ev.preventDefault();
    ev.stopPropagation();
    if (!sel[e.name]) {
      sel = { [e.name]: true };
      anchor = e.name;
    }
    menu = { x: ev.clientX, y: ev.clientY, items: itemsFor(chosen) };
  }
  function areaMenu(ev: MouseEvent): void {
    ev.preventDefault();
    sel = {};
    menu = { x: ev.clientX, y: ev.clientY, items: itemsFor([]) };
  }

  function onKey(ev: KeyboardEvent): void {
    if ((ev.target as HTMLElement).closest('input,textarea')) return;
    if (ev.key === 'Delete' && chosen.length > 0) void removeEntries(chosen);
    else if (ev.key === 'Enter' && chosen.length === 1) openEntry(chosen[0]);
    else if (ev.key === 'F2' && chosen.length === 1) void renameEntry(chosen[0]);
    else if ((ev.metaKey || ev.ctrlKey) && ev.key === 'a') {
      ev.preventDefault();
      sel = Object.fromEntries(shownEntries.map((e) => [e.name, true]));
    }
  }
</script>

{#snippet node(p: string, name: string, depth: number)}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="tr" class:on={path === p} class:over={over === p} style="padding-left:{4 + depth * 14}px"
    ondragover={(e) => overFolder(p, e)} ondragleave={() => leaveFolder(p)} ondrop={(e) => void dropFolder(p, e)}>
    <button class="tg" class:nil={kids[p] !== undefined && kids[p].length === 0} type="button" aria-label="toggle" onclick={() => toggle(p)}><Icon name={open[p] ? 'chevron-down' : 'chevron-right'} size={13} /></button>
    <button class="tl" type="button" onclick={() => go(p)}>{#if p === '/'}<span class="fm-srv"><Icon name="server" size={14} /></span><span>{title}</span>{:else}<Icon name="folder" size={14} /><span>{name}</span>{/if}</button>
  </div>
  {#if open[p]}{#each kids[p] ?? [] as k (k)}{@render node(join(p, k), k, depth + 1)}{/each}{/if}
{/snippet}

{#snippet head(key: SortKey, label: string, right = false)}
  <th class:r={right} aria-sort={sortKey === key ? (sortDir === 1 ? 'ascending' : 'descending') : 'none'}>
    <button type="button" class="fm-th" onclick={() => setSort(key)}>{label}{#if sortKey === key}<Icon name={sortDir === 1 ? 'chevron-up' : 'chevron-down'} size={12} />{/if}</button>
  </th>
{/snippet}

<div class="fmv" class:fm-win={win} class:working={!!job || !!upload}>
  <FilesAddress bind:this={address} {path} {style} folders={folderNames} ongo={jump} recent={recents} root={{ icon: 'server', label: title, path: '/' }} {crumbs} keep={dual?.on ? 2 : 8} {canBack} {canForward} canUp={path !== '/'} onback={goBack} onforward={goForward}
    onup={() => void go(parent(path))} onopen={(p) => void go(p)} onrefresh={() => void go(path, true)} sources={source} {query} onquery={dual?.on ? undefined : (q) => (query = q)} searchName={title} {dnd} />
  <input bind:this={picker} type="file" multiple hidden onchange={onPick} />
  <div class="fm-split">
    {#if !dual?.on}<div class="fm-tree"><div class="tree">{@render node('/', '/', 0)}</div></div>{/if}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_static_element_interactions -->
    <div class="fm-list" bind:this={listEl} use:band={{ start: bandStart, pick: bandPick }} class:drop={dragging} tabindex="0" onkeydown={onKey} oncontextmenu={areaMenu} onclick={(e) => e.target === e.currentTarget && (sel = {})}
      ondragover={(e) => { if (held || (e.dataTransfer?.types.includes(DRAG_TYPE) && !dual?.peerReady)) return; e.preventDefault(); dragging = true; }} ondragleave={() => (dragging = false)} ondrop={onDrop}>
      {#if error}<div class="err" style="margin:10px">{error}</div>{/if}
      <table class="tbl compact">
        <thead><tr>
          {@render head('name', t('files.name'))}
          {#if view === 'details'}
            {@render head('date', t('files.modified'))}
            {#if wide}{@render head('type', t('files.col.type'))}{/if}
            {@render head('size', t('files.size'), true)}
            {#if wide}<th>{t('files.rights')}</th><th>{t('files.owner')}</th>{/if}
          {/if}
        </tr></thead>
        <tbody>
          {#each shownEntries as e (e.name)}
            {@const full = join(path, e.name)}
            <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
            <tr class="fr" class:sel={sel[e.name]} class:over={over === full} data-name={e.name} draggable={sel[e.name] ? 'true' : 'false'} ondragstart={(ev) => dragStart(e, ev)} ondragend={dragEnd}
              ondragover={(ev) => e.type === 'dir' && overFolder(full, ev)} ondragleave={() => leaveFolder(full)} ondrop={(ev) => e.type === 'dir' && void dropFolder(full, ev)} onclick={(ev) => { ev.stopPropagation(); pick(e, ev); }} ondblclick={() => openEntry(e)} oncontextmenu={(ev) => rowMenu(e, ev)}>
              <td><span class="fm-nm" class:dirn={e.type === 'dir'} draggable="true"><Icon name={e.type === 'dir' ? 'folder' : 'file-text'} size={14} />{e.name}</span></td>
              {#if view === 'details'}
                <td class="mono dim">{fmtDate(e.mtime)}</td>
                {#if wide}<td class="dim">{typeLabel(e.name, e.type, t)}</td>{/if}
                <td class="mono r">{e.type === 'dir' ? '—' : fmtBytes(e.size)}</td>
                {#if wide}<td class="mono dim">{e.mode_str}</td><td class="dim">{e.owner}</td>{/if}
              {/if}
            </tr>
          {:else}
            <tr><td colspan={ncols} class="dim">{loading ? t('dash.loading') : query.trim() ? t('files.noMatch') : t('files.empty')}</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
  <div class="fm-status"><span>{t('files.status.items', { n: shownEntries.length })}{#if chosen.length > 0}{' · '}{t('files.status.chosen', { n: chosen.length, size: fmtBytes(chosenBytes) })}{/if}</span></div>
  <div class="fm-float">
    {#if note}<div class="fm-toast" class:bad={note.bad} role={note.bad ? 'alert' : 'status'}>{note.text}</div>{/if}
    {#if job}
      <div class="fm-work" role="status">
        <span class="fm-what" title={job.text}>{job.text}</span><span class="bar"><i style="width:{job.pct}%"></i></span>
        <button class="btn xs" type="button" onclick={() => job?.stop.abort()}>{t('files.zip.cancel')}</button>
      </div>
    {/if}
    {#if upload}
      <div class="fm-work" role="status">
        <span class="fm-what" title={upload.name}>{t('files.uploading', { name: upload.name, index: upload.index, total: upload.total })}</span><span class="bar"><i style="width:{upload.pct}%"></i></span>
        <button class="btn xs" type="button" onclick={() => upload?.stop.abort()}>{t('files.zip.cancel')}</button>
      </div>
    {/if}
  </div>
</div>
{#if clash}
  <Modal title={t('files.conflict.title')} onclose={() => clash?.answer(null)}>
    <p>{t('files.zip.clash', { name: clash.name })}</p>
    {#snippet foot()}
      <button class="btn" type="button" onclick={() => clash?.answer('skip')}>{t('files.xfer.skip')}</button>
      <button class="btn" type="button" onclick={() => clash?.answer('keep')}>{t('files.conflict.keep')}</button>
      <span class="spacer"></span>
      <button class="btn danger" type="button" onclick={() => clash?.answer('replace')}>{t('files.conflict.overwrite')}</button>
    {/snippet}
  </Modal>
{/if}
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}
{#if propsPath}<FileProps {id} {linager} path={propsPath} onclose={() => (propsPath = '')} ondone={() => void go(path, true).then(() => onchange?.())} />{/if}

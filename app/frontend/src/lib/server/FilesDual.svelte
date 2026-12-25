<script lang="ts">
  import { onMount } from 'svelte';
  import { forServer, getActiveServer, getCsrf, serverApi2 } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { getPref, setPref } from '../prefs';
  import { onXferEnd, startMove } from '../files-xfer.svelte';
  import { showToast } from '../toast';
  import FilesBar from './FilesBar.svelte';
  import FilesPane2 from './FilesPane2.svelte';
  import FilesView from './FilesView.svelte';
  import TransferBar from './TransferBar.svelte';
  import type { DragPayload } from '../files-drag';
  import type { ListView, PaneApi, PaneState } from './files-pane';

  // The window of the files, as the Explorer of Windows: a bar of commands on top (common to both panels, it works on the active one), then
  // one panel with the tree of folders, or two panels without it (the left one shows this computer or another server, the right one is
  // always the server the window was opened for). Files go from one panel to the other when they are dragged, or with "Copy" and
  // "Move" of the bar; the application moves them, and a bar shows the progress.
  let { id, title, nativeWindows, start = '/root', win = false }: { id: string; title: string; nativeWindows: boolean; start?: string; win?: boolean } = $props();
  /** The Linager server the window was opened for: the right panel is its machine. */
  const linager = getActiveServer();

  const KEY = 'linager.files.dual';
  const LOOK = 'linager.files.view';
  let two = $state(getPref(KEY) === '1');
  let look = $state<ListView>(getPref(LOOK) === 'list' ? 'list' : 'details');
  let main = $state<FilesView | null>(null);
  let peer = $state<FilesPane2 | null>(null);
  let mainPath = $state('');
  let peerAt = $state<{ kind: 'local' | 'server'; id: string; path: string; server: string }>({ kind: 'local', id: '', path: '', server: '' });
  // the panel the bar works on, and how each stands
  let active = $state<'main' | 'peer'>('main');
  let mainState = $state<PaneState | null>(null);
  let peerState = $state<PaneState | null>(null);
  const side = $derived(two ? active : 'main');
  const api = $derived<PaneApi | null>(side === 'main' ? main : peer);
  const pane = $derived(side === 'main' ? mainState : peerState);
  const ready = $derived(side === 'main' ? !!peerAt.path : !!mainPath);

  function toggle(): void {
    two = !two;
    active = 'main';
    setPref(KEY, two ? '1' : '0');
  }
  function setLook(v: ListView): void {
    look = v;
    setPref(LOOK, v);
  }

  // what is moved (copied, and then removed at the source): the job and what to remove when it ends well
  const moving = new Map<number, { linager: string; serverId: string; dir: string; names: string[] }>();

  /** Sends the names of one panel into the folder of the other one. */
  async function move(from: 'main' | 'peer', names: string[], remove = false): Promise<void> {
    if (names.length === 0 || (from === 'main' ? !peerAt.path : !mainPath)) return;
    // each side names its Linager server and carries the token of the sign-in to it; between machines of two servers the file passes this computer
    const here = { kind: 'server' as const, id, server: linager, csrf: getCsrf(linager) };
    const there = peerAt.kind === 'server' ? { kind: 'server' as const, id: peerAt.id, server: peerAt.server, csrf: getCsrf(peerAt.server) } : { kind: 'local' as const };
    const fromDir = from === 'main' ? mainPath : peerAt.path;
    const toDir = from === 'main' ? peerAt.path : mainPath;
    try {
      const job = await startMove(from === 'main'
        ? { from: here, fromDir, to: there, toDir, names }
        : { from: there, fromDir, to: here, toDir, names });
      if (remove) moving.set(job.id, { linager: from === 'main' ? linager : peerAt.server, serverId: from === 'main' ? id : peerAt.id, dir: fromDir, names });
    } catch (e) {
      showToast(e instanceof Error && e.message ? e.message : t('files.xfer.failed'));
    }
  }
  function dropped(into: 'main' | 'peer', p: DragPayload): void {
    void move(into === 'main' ? 'peer' : 'main', p.names);
  }

  /** "Move": the same as "Copy", and what was copied is removed at the source once the job ended well and skipped nothing. */
  async function moveAway(): Promise<void> {
    const from = side;
    const names = pane?.names ?? [];
    if (names.length === 0 || pane?.kind !== 'server') return;
    const to = from === 'main' ? peerAt.path : mainPath;
    const ok = await confirmAsk({ title: t('files.xmove.title'), text: names.length === 1 ? t('files.xmove.text', { name: names[0], path: to }) : t('files.xmove.textMany', { n: names.length, path: to }), ok: t('files.xmove.ok'), danger: true });
    if (ok) await move(from, names, true);
  }

  async function finished(job: { id: number; state: string; skipped: number }): Promise<void> {
    const m = moving.get(job.id);
    if (!m) return;
    moving.delete(job.id);
    if (job.state !== 'done' || job.skipped > 0) return showToast(t('files.xmove.kept'));
    const sep = m.dir.endsWith('/') ? '' : '/';
    let failed = 0;
    for (const name of m.names) {
      try {
        await forServer(m.linager, serverApi2).fileDelete(m.serverId, m.dir + sep + name);
      } catch {
        failed++;
      }
    }
    showToast(failed > 0 ? t('files.xmove.partly', { n: failed }) : t('files.xmove.done', { n: m.names.length }));
  }

  // Ctrl+L (Cmd+L) and F4, as in the Explorer: the address of the active panel becomes a field. Keys typed in a field or a terminal
  // elsewhere in the window are left to it.
  let wrap = $state<HTMLDivElement | null>(null);
  function shortcut(e: KeyboardEvent): void {
    const l = (e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.code === 'KeyL';
    const f4 = e.key === 'F4' && !e.altKey && !e.ctrlKey && !e.metaKey;
    if ((!l && !f4) || e.defaultPrevented || !wrap || !wrap.offsetParent || document.querySelector('[aria-modal="true"]')) return;
    const from = e.target as HTMLElement;
    if (!wrap.contains(from) && from.closest('input,textarea,select,[contenteditable],.xterm')) return;
    e.preventDefault();
    api?.editAddress();
  }

  onMount(() =>
    onXferEnd((job) => {
      void finished(job).finally(() => void Promise.all([main?.reload(), peer?.reload()]));
    }),
  );
</script>

<svelte:window onkeydown={shortcut} />

<div class="fm-wrap" bind:this={wrap}>
  <FilesBar {api} {pane} view={look} {two} canTransfer={!!pane && pane.names.length > 0 && ready} canMove={pane?.kind === 'server'} ontoggle={toggle} onview={setLook}
    oncopyto={() => void move(side, pane?.names ?? [])} onmoveto={() => void moveAway()} />
  <div class="fm-dual" class:two>
    {#if two}
      <!-- the left panel: this computer, or another server -->
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div class="fm-side" class:fm-act={active === 'peer'} onpointerdowncapture={() => (active = 'peer')} onfocusin={() => (active = 'peer')}>
        <FilesPane2 bind:this={peer} thisServer={id} thisLinager={linager} {nativeWindows} {win} ready={!!mainPath} {look} onstate={(s) => (peerAt = s)} onpane={(s) => (peerState = s)}
          ontransfer={(names) => void move('peer', names)} ondropped={(p) => dropped('peer', p)} onchange={() => void main?.reload()} />
      </div>
      <div class="fm-mid">
        <button type="button" class="fm-midb" title={t('files.bar.toRight')} aria-label={t('files.bar.toRight')} disabled={!peerState?.names.length || !mainPath} onclick={() => void move('peer', peerState?.names ?? [])}><Icon name="arrow-right" size={15} /></button>
        <button type="button" class="fm-midb" title={t('files.bar.toLeft')} aria-label={t('files.bar.toLeft')} disabled={!mainState?.names.length || !peerAt.path} onclick={() => void move('main', mainState?.names ?? [])}><Icon name="arrow-left" size={15} /></button>
      </div>
    {/if}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="fm-main" class:fm-act={two && active === 'main'} onpointerdowncapture={() => (active = 'main')} onfocusin={() => (active = 'main')}>
      <FilesView bind:this={main} {id} {linager} {title} {nativeWindows} {start} {win} view={look} dual={{ on: two, peerReady: two && !!peerAt.path }} onstate={(s) => (mainState = s)}
        onpath={(p) => (mainPath = p)} ontransfer={(names) => void move('main', names)} ondropped={(p) => dropped('main', p)}
        onchange={() => void peer?.reload()} />
    </div>
  </div>
  <TransferBar {id} server={linager} />
</div>

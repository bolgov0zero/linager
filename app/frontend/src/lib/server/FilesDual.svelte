<script lang="ts">
  import { onMount } from 'svelte';
  import { t } from '../i18n.svelte';
  import { getPref, setPref } from '../prefs';
  import { onXferEnd, startMove } from '../files-xfer.svelte';
  import { showToast } from '../toast';
  import FilesPane2 from './FilesPane2.svelte';
  import FilesView from './FilesView.svelte';
  import TransferBar from './TransferBar.svelte';
  import type { DragPayload } from '../files-drag';

  // The file manager of a server with an optional second panel: the disk of this computer or another server. Files go from one panel to
  // the other when they are dragged, or with "Transfer" in the menu; the application moves them, and a bar shows the progress.
  let { id, title, nativeWindows, start = '/root', win = false }: { id: string; title: string; nativeWindows: boolean; start?: string; win?: boolean } = $props();

  const KEY = 'linager.files.dual';
  let two = $state(getPref(KEY) === '1');
  let main = $state<FilesView | null>(null);
  let peer = $state<FilesPane2 | null>(null);
  let mainPath = $state('');
  let peerAt = $state<{ kind: 'local' | 'server'; id: string; path: string }>({ kind: 'local', id: '', path: '' });

  function toggle(): void {
    two = !two;
    setPref(KEY, two ? '1' : '0');
  }

  /** Moves the names of one panel into the folder that the other one shows. */
  async function move(from: 'main' | 'peer', names: string[]): Promise<void> {
    if (names.length === 0 || !peerAt.path) return;
    const here = { kind: 'server' as const, id };
    const there = { kind: peerAt.kind, id: peerAt.kind === 'server' ? peerAt.id : undefined };
    try {
      await startMove(from === 'main'
        ? { from: here, fromDir: mainPath, to: there, toDir: peerAt.path, names }
        : { from: there, fromDir: peerAt.path, to: here, toDir: mainPath, names });
    } catch (e) {
      showToast(e instanceof Error && e.message ? e.message : t('files.xfer.failed'));
    }
  }
  function dropped(into: 'main' | 'peer', p: DragPayload): void {
    void move(into === 'main' ? 'peer' : 'main', p.names);
  }

  onMount(() => onXferEnd(() => void Promise.all([main?.reload(), peer?.reload()])));
</script>

<div class="fm-wrap">
<div class="fm-dual" class:two>
  {#if two}
    <!-- this computer (or another server) on the left, the server of the window on the right -->
    <div class="fm-side">
      <FilesPane2 bind:this={peer} thisServer={id} {nativeWindows} {win} ready={!!mainPath} onstate={(s) => (peerAt = s)}
        ontransfer={(names) => void move('peer', names)} ondropped={(p) => dropped('peer', p)} onchange={() => void main?.reload()} />
    </div>
  {/if}
  <div class="fm-main">
    <FilesView bind:this={main} {id} {title} {nativeWindows} {start} {win} dual={{ on: two, toggle, peerReady: two && !!peerAt.path }}
      onpath={(p) => (mainPath = p)} ontransfer={(names) => void move('main', names)} ondropped={(p) => dropped('main', p)}
      onchange={() => void peer?.reload()} />
  </div>
</div>
<TransferBar />
</div>

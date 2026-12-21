<script lang="ts">
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { t } from '../i18n.svelte';
  import FloatingBar from '../FloatingBar.svelte';
  import ModeBar from '../ModeBar.svelte';
  import ServerTools from '../ServerTools.svelte';
  import { narrowServerItems, withServerItems } from '../mode-bar';
  import { createFullscreen } from '../fullscreen.svelte';
  import Icon from '../Icon.svelte';
  import { flagValue, parseFlag, parseRdpScale, rdpAutoKey, rdpScaleKey, type RdpScale } from '../display-pref';
  import { canManage, hasModule } from '../me.svelte';
  import { getPref, setPref } from '../prefs';
  import KeyPanel from '../keys/KeyPanel.svelte';
  import DesktopSessionView, { type DeskPhase } from './DesktopSession.svelte';

  // The remote desktop (RDP) of a Windows computer: the bar, then the client. Used in a Console tab and on the server page.
  let { serverId, name, address, online, nativeWindows = false, onwindow }: { serverId: string; name: string; address: string; online: boolean; nativeWindows?: boolean; onwindow?: () => void } = $props();

  let phase = $state<DeskPhase>('form');
  // the scale and the resolution that follows the window are remembered for each server (by the application)
  // svelte-ignore state_referenced_locally
  let autoResize = $state(parseFlag(getPref(rdpAutoKey(serverId)), true));
  // svelte-ignore state_referenced_locally
  let scale = $state<RdpScale>(parseRdpScale(getPref(rdpScaleKey(serverId))));
  $effect(() => {
    autoResize = parseFlag(getPref(rdpAutoKey(serverId)), true);
    scale = parseRdpScale(getPref(rdpScaleKey(serverId)));
  });
  // a new connection starts as "fit": the remembered scale is put on it when it is open
  $effect(() => {
    if (phase === 'open') session?.setScale(scale);
  });
  function setScale(v: RdpScale): void {
    scale = v;
    setPref(rdpScaleKey(serverId), v);
    session?.setScale(v);
  }
  function toggleAuto(): void {
    autoResize = !autoResize;
    setPref(rdpAutoKey(serverId), flagValue(autoResize));
  }
  let session = $state<DesktopSessionView | null>(null);
  /** The sound of the computer: off unless the box of the form was ticked for this connection. */
  let sound = $state<'off' | 'on' | 'muted'>('off');
  /** The tab came to the screen: the keys go to the remote screen. */
  export function focus(): void {
    session?.focus();
  }
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  let root = $state<HTMLDivElement | null>(null);
  const full = createFullscreen({ native: () => nativeWindows, root: () => root });

  const live = $derived(phase === 'open');
  const files = $derived(hasModule('files'));
  const manager = $derived(canManage());
  let narrow = $state(false);
  // the menu "keys": the combinations that the local system keeps to itself
  const keysItems = $derived.by<CtxItem[]>(() => {
    const s = session;
    return [
      { key: 'cad', label: 'Ctrl+Alt+Del', hint: 'Ctrl+Alt+Del', onselect: () => s?.ctrlAltDel() },
      { key: 'tm', label: t('desk.taskManager'), hint: 'Ctrl+Shift+Esc', separated: true, onselect: () => s?.combo(['ControlLeft', 'ShiftLeft', 'Escape']) },
      { key: 'win', label: t('desk.winKey'), hint: 'Win', onselect: () => s?.winKey() },
      { key: 'lock', label: t('desk.lock'), hint: 'Win+L', onselect: () => s?.combo(['MetaLeft', 'KeyL']) },
      { key: 'run', label: t('desk.run'), hint: 'Win+R', onselect: () => s?.combo(['MetaLeft', 'KeyR']) },
      { key: 'alttab', label: t('desk.altTab'), hint: 'Alt+Tab', onselect: () => s?.combo(['AltLeft', 'Tab']) },
    ];
  });
  // the menu "view": the scale of the picture and the resolution that follows the window
  const viewItems = $derived<CtxItem[]>([
    { key: 'fit', label: t('desk.scaleFit'), selected: scale === 'fit', onselect: () => setScale('fit') },
    { key: 'real', label: t('desk.scaleReal'), selected: scale === 'real', onselect: () => setScale('real') },
    { key: 'auto', label: t('desk.autoResize'), selected: autoResize, separated: true, onselect: toggleAuto },
  ]);
  const moreItems = $derived.by<CtxItem[]>(() => {
    const s = session;
    const clip = s?.clipboardAvailable() ?? false;
    const rest: CtxItem[] = [
      { key: 'send', icon: 'clipboard-paste', label: t('desk.clipSend'), disabled: !clip, onselect: () => void s?.sendClipboard() },
      { key: 'save', icon: 'clipboard-copy', label: t('desk.clipSave'), disabled: !clip, onselect: () => void s?.saveClipboard() },
      ...(files ? [{ key: 'files', icon: 'upload', label: t('desk.files.pasteMenu'), onselect: () => void s?.pasteFilesNow() }] : []),
      { key: 'off', icon: 'unplug', label: t('desk.disconnect'), danger: true, separated: true, onselect: () => s?.disconnect() },
    ];
    return withServerItems(narrow ? narrowServerItems({ serverId, name, nativeWindows, files, manager }) : [], rest);
  });
  function open(items: CtxItem[], ev: MouseEvent): void {
    const r = (ev.currentTarget as HTMLElement).getBoundingClientRect();
    menu = { x: r.left, y: r.bottom + 2, items };
  }
</script>

{#snippet sessionTools()}
  {#if online}<KeyPanel {serverId} use="rdp" label={t('keys.act.titleRdp')} canFill={!live} hint="keys.web.noFormRdp" onact={(e, a) => session?.keyAct(e, a)} />{/if}
  {#if online && live}
    <button class="btn sm icon" class:on={sound === 'on'} type="button" title={sound === 'off' ? t('desk.sound.notChosen') : sound === 'on' ? t('desk.sound.mute') : t('desk.sound.unmute')} aria-label={t('assist.sound.title')} aria-pressed={sound === 'on'} disabled={sound === 'off'} onclick={() => session?.toggleMute()}><Icon name={sound === 'on' ? 'volume-2' : 'volume-x'} size={14} /></button>
    <button class="btn sm icon dd" type="button" title={t('mode.keys')} aria-label={t('mode.keys')} aria-haspopup="menu" onclick={(e) => open(keysItems, e)}><Icon name="keyboard" size={14} /><Icon name="chevron-down" size={10} /></button>
    <button class="btn sm icon dd" type="button" title={t('mode.view')} aria-label={t('mode.view')} aria-haspopup="menu" onclick={(e) => open(viewItems, e)}><Icon name="scaling" size={14} /><Icon name="chevron-down" size={10} /></button>
  {/if}
{/snippet}
{#snippet serverTools()}<ServerTools {serverId} {name} {nativeWindows} {files} {manager} />{/snippet}
{#snippet winTools()}
  {#if live || full.on}<button class="btn sm icon" type="button" title={full.on ? t('fs.exit') : t('mode.fullscreen')} aria-label={full.on ? t('fs.exit') : t('mode.fullscreen')} onclick={() => void full.toggle()}><Icon name={full.on ? 'minimize-2' : 'maximize'} size={14} /></button>{/if}
  {#if !full.on && onwindow}<button class="btn sm icon" type="button" title={t('pult.inWindow')} aria-label={t('pult.inWindow')} onclick={onwindow}><Icon name="app-window" size={14} /></button>{/if}
  {#if online && live}<button class="btn sm icon" type="button" title={t('mode.more')} aria-label={t('mode.more')} aria-haspopup="menu" onclick={(e) => open(moreItems, e)}><Icon name="ellipsis" size={14} /></button>{/if}
{/snippet}
{#snippet bar(island: boolean)}
  <ModeBar {island} {name} dot={!online || phase !== 'open' ? (phase === 'connecting' ? 'warn' : 'off') : 'ok'} text={!online ? '' : phase === 'connecting' ? t('desk.connecting') : phase === 'closed' ? t('term.closed') : ''}
    session={online ? sessionTools : undefined} server={!narrow && (files || manager) ? serverTools : undefined} win={live || full.on || onwindow ? winTools : undefined} bind:narrow />
{/snippet}

<div class="asst-pane" class:fs={full.on} bind:this={root}>
  {#if full.on}<FloatingBar>{@render bar(true)}</FloatingBar>{:else}{@render bar(false)}{/if}
  {#if !online}<p class="dim pad">{t('desk.offline')}</p>
  {:else}<div class="asst-box"><div class="asst-screen"><DesktopSessionView {serverId} {address} bind:phase bind:autoResize bind:sound bind:this={session} /></div></div>{/if}
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

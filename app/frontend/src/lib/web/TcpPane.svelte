<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { api as rawApi, ApiError, forServer, getActiveServer, withServer } from '../api';
  import { plainNum } from '../fleet';
  import { NativeError } from '../native';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import CopyButton from '../CopyButton.svelte';
  import Icon from '../Icon.svelte';
  import ModeBar from '../ModeBar.svelte';
  import { isAdmin } from '../me.svelte';
  import { i18n, t } from '../i18n.svelte';
  import { native, type TcpStats } from '../native';
  import { fmtBytes } from '../status';
  import { loadWeb, putWeb, resource, web, webOf } from './store.svelte';
  import { tcpLive } from './tcp-live.svelte';
  import { isOwnHost, splitHostPort } from './web';

  // A TCP resource in a tab of the Console: the application listens on a port of this computer, and every connection to it goes through the
  // server and the agent of a device to the target. The tab shows the way, whether it works, the address to point a program at, and what
  // goes through. The port closes with the tab (and by itself after an hour without a connection).
  let { resId, tabId = 0, onclose, onedit, linager = getActiveServer() }: {
    /** The number of the resource in the lists. */
    resId: number;
    tabId?: number;
    onclose: () => void;
    onedit: () => void;
    /** The Linager server the resource is on (the profile). */
    linager?: string;
  } = $props();
  // svelte-ignore state_referenced_locally
  const api = forServer(linager, rawApi);
  // svelte-ignore state_referenced_locally
  const rid = plainNum(resId);
  // the port of this computer is asked of the application for the server of the resource
  const onServer = <T,>(fn: () => T): T => withServer(linager, fn);

  /** Why there is no port: the intermediary of the device is off, its agent is offline, the resource is gone, something else. */
  type Fail = '' | 'proxy_off' | 'offline' | 'gone' | 'failed' | 'busy';
  const HISTORY = 60;

  const r = $derived(resource(resId));
  let stats = $state<TcpStats | null>(null);
  let fail = $state<Fail>('');
  let speed = $state({ sent: 0, received: 0 });
  let history = $state<{ sent: number; received: number }[]>(Array.from({ length: HISTORY }, () => ({ sent: 0, received: 0 })));
  let now = $state(Date.now());
  let alive = true;
  let opened = false;
  let last: { at: number; sent: number; received: number } | null = null;
  let tick = 0;

  function take(s: TcpStats): void {
    const at = Date.now();
    if (last && at > last.at) {
      const sec = (at - last.at) / 1000;
      speed = { sent: Math.max(0, s.sent - last.sent) / sec, received: Math.max(0, s.received - last.received) / sec };
      history = [...history.slice(1), speed];
    }
    last = { at, sent: s.sent, received: s.received };
    stats = s;
    now = at;
    tcpLive[tabId] = s.conns.length;
  }

  /** Opens the resource on the server (the journal), then the port of this computer. */
  async function start(): Promise<void> {
    fail = '';
    stats = null;
    last = null;
    try {
      const cur = webOf(linager, await api.webOpen(rid));
      putWeb(cur);
      if (!cur.proxy_on) return void (fail = 'proxy_off');
      if (!cur.online) return void (fail = 'offline');
      const s = await onServer(() => native.tcpOpen(rid, cur.local_port));
      if (!alive) return void onServer(() => native.tcpClose(rid)).catch(() => undefined);
      opened = true;
      take(s);
      void api.webCheckOne(rid).then((x) => putWeb(webOf(linager, x))).catch(() => undefined);
    } catch (e) {
      // the port of this computer is taken by a resource of another server
      if (e instanceof NativeError && e.code === 'port_busy') fail = 'busy';
      else fail = e instanceof ApiError && e.status === 404 ? 'gone' : 'failed';
    }
  }

  async function poll(): Promise<void> {
    if (!opened || stats?.closed) return;
    try {
      take(await onServer(() => native.tcpStats(rid)));
    } catch {
      // the application closed the ports (another server, signed out): the tab goes with it
    }
    if (++tick % 15 === 0) void loadWeb(); // the check of the server and the access of this person
  }

  onMount(() => {
    void start();
    const timer = setInterval(() => void poll(), 1000);
    return () => clearInterval(timer);
  });
  onDestroy(() => {
    alive = false;
    delete tcpLive[tabId];
    if (!opened) return;
    void onServer(() => native.tcpClose(rid)).catch(() => undefined);
    void api.webCloseResource(rid).catch(() => undefined);
  });

  const target = $derived(splitHostPort(r?.address ?? ''));
  /** The target is the device itself: the way has two ends, not three. */
  const own = $derived(isOwnHost(target.host));
  const local = $derived(stats ? `127.0.0.1:${stats.port}` : '');
  const noDevice = $derived(!!r && web.loaded && (!r.online || !r.proxy_on || (stats?.failure === 'tunnel' && (stats.status === 503 || stats.status === 409))));
  const noTarget = $derived(!noDevice && (stats?.failure === 'target' || (stats?.conns.length === 0 && r?.state === 'crit')));
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  /** The rare and the hard to undo: changing the resource, closing the tunnel. */
  const moreItems = $derived<CtxItem[]>([
    ...(isAdmin() && r ? [{ key: 'edit', icon: 'pencil', label: t('web.edit'), onselect: onedit }] : []),
    { key: 'close', icon: 'unplug', label: t('tcp.close'), danger: true, separated: isAdmin() && !!r, onselect: onclose },
  ]);
  const refused = $derived(!noDevice && stats?.failure === 'tunnel');
  const flowing = $derived(!noDevice && (speed.sent > 0 || speed.received > 0));
  const bad = $derived(noDevice || noTarget || refused);
  const stateLine = $derived.by((): string => {
    if (!stats) return t('tcp.opening');
    const server = r?.server_name ?? '';
    if (noDevice) return t(r && r.online && !r.proxy_on ? 'tcp.proxyOff' : 'tcp.nodev', { server });
    if (noTarget) return t('tcp.noaim', { server, address: r?.address ?? '' });
    if (refused) return t(stats.status === 429 ? 'tcp.busy' : 'tcp.refused');
    return t(flowing ? 'tcp.flow' : stats.conns.length > 0 ? 'tcp.connected' : 'tcp.idle');
  });
  /** The two lines of a part of the way: both directions while data goes, one broken or quiet line otherwise. */
  const first = $derived(noDevice || refused ? 'bad' : own && noTarget ? 'bad' : flowing ? 'flow' : 'idle');
  const second = $derived(noDevice || refused ? 'idle' : noTarget ? 'bad' : flowing ? 'flow' : 'idle');

  const clock = (unix: number): string => new Date(unix * 1000).toLocaleTimeString(i18n.locale);
  function lasted(from: number): string {
    const s = Math.max(0, Math.floor(now / 1000 - from));
    const two = (n: number): string => String(n).padStart(2, '0');
    return s >= 3600 ? `${Math.floor(s / 3600)}:${two(Math.floor(s / 60) % 60)}:${two(s % 60)}` : `${two(Math.floor(s / 60))}:${two(s % 60)}`;
  }
  const rate = (v: number): string => t('tcp.perSec', { v: fmtBytes(Math.round(v)) });
  const top = $derived(Math.max(1, ...history.map((h) => Math.max(h.sent, h.received))));
  const line = (key: 'sent' | 'received'): string => history.map((h, i) => `${i ? 'L' : 'M'}${((i * 600) / (HISTORY - 1)).toFixed(1)} ${(61 - (h[key] / top) * 56).toFixed(1)}`).join(' ');
</script>

{#snippet wire(kind: string)}
  <div class="tcpp-wire" aria-hidden="true">
    {#if kind === 'flow'}<span class="ln go"></span><span class="ln go back"></span>
    {:else}<span class="ln {kind}"></span>{/if}
  </div>
{/snippet}
{#snippet node(cls: string, icon: string, name: string, sub: string)}
  <div class="tcpp-node {cls}"><div class="bx"><Icon name={icon} size={26} /></div><b>{name}</b><code>{sub}</code></div>
{/snippet}

{#snippet ctxTools()}<span class="badge b-info" title={t('tcp.note')}><Icon name="cable" size={12} /><span class="mb-lbl">TCP</span></span>{/snippet}
{#snippet winTools()}
  <button class="btn sm icon" type="button" title={t('mode.more')} aria-label={t('mode.more')} aria-haspopup="menu" onclick={(e) => { const b = e.currentTarget.getBoundingClientRect(); menu = { x: b.left, y: b.bottom + 2, items: moreItems }; }}><Icon name="ellipsis" size={14} /></button>
{/snippet}

<div class="tcpp">
  <ModeBar dot={fail || stats?.closed === 'idle' || noDevice ? 'off' : 'ok'} ctx={ctxTools} win={winTools} />
  {#if fail}
    <div class="pe">
      <h3>{t(`web.fail.${fail}.title`, { server: r?.server_name ?? '' })}</h3>
      <p>{t(`web.fail.${fail}.text`, { server: r?.server_name ?? '', why: '' })}</p>
      <div class="row"><button class="btn" type="button" onclick={() => void start()}><Icon name="refresh-cw" size={14} />{t('web.retry')}</button></div>
    </div>
  {:else if stats?.closed === 'idle'}
    <div class="pe">
      <h3>{t('tcp.idleClosed.title')}</h3>
      <p>{t('tcp.idleClosed.text')}</p>
      <div class="row"><button class="btn primary" type="button" onclick={() => void start()}><Icon name="plug" size={14} />{t('tcp.reopen')}</button></div>
    </div>
  {:else}
    <div class="tcpp-stage">
      {@render node(noDevice ? '' : 'ok', 'monitor', t('tcp.here'), local)}
      {@render wire(first)}
      {#if own}
        {@render node(noDevice || noTarget ? 'bad' : 'ok', r?.icon ?? 'cable', r?.server_name ?? '', `:${target.port}`)}
      {:else}
        {@render node(noDevice ? 'bad' : 'ok', 'server', r?.server_name ?? '', t('tcp.via'))}
        {@render wire(second)}
        {@render node(noTarget ? 'bad' : flowing ? 'ok' : '', r?.icon ?? 'cable', r?.name ?? '', r?.address ?? '')}
      {/if}
    </div>
    <div class="tcpp-state" class:bad role="status">{stateLine}{#if noTarget && stats?.reason} ({stats.reason}){/if}</div>
    {#if stats}
      <div class="tcpp-addr" title={t('tcp.copy')}><code>{local}</code><CopyButton text={local} label={t('tcp.copy')} /></div>
      {#if stats.wanted && stats.wanted !== stats.port}<div class="tcpp-note">{t('tcp.otherPort', { port: stats.wanted })}</div>{/if}
      <div class="tcpp-tiles">
        <div class="tile"><div class="tile-h">{t('tcp.t.conns')}</div><div class="tile-v">{stats.conns.length}</div><div class="tile-s">{t('tcp.t.total', { n: stats.total })}</div></div>
        <div class="tile"><div class="tile-h">{t('tcp.t.sent')}</div><div class="tile-v">{fmtBytes(stats.sent)}</div><div class="tile-s">↑ {rate(speed.sent)}</div></div>
        <div class="tile"><div class="tile-h">{t('tcp.t.received')}</div><div class="tile-v">{fmtBytes(stats.received)}</div><div class="tile-s">↓ {rate(speed.received)}</div></div>
        <div class="tile"><div class="tile-h">{t('tcp.t.open')}</div><div class="tile-v">{lasted(stats.opened)}</div><div class="tile-s">{t('tcp.t.since', { time: clock(stats.opened) })}</div></div>
      </div>
      <div class="tcpp-graph">
        <header>{t('tcp.graph')}<span class="grow"></span><span><i style="background:var(--accent)"></i>{t('tcp.graph.received')}</span><span><i style="background:var(--ok)"></i>{t('tcp.graph.sent')}</span></header>
        <svg viewBox="0 0 600 64" preserveAspectRatio="none" role="img" aria-label={t('tcp.graph')}>
          <path d={line('received')} fill="none" stroke="var(--accent)" stroke-width="1.5" vector-effect="non-scaling-stroke" />
          <path d={line('sent')} fill="none" stroke="var(--ok)" stroke-width="1.5" vector-effect="non-scaling-stroke" />
        </svg>
      </div>
      <div class="tcpp-conns">
        <div class="tbl-wrap"><table class="tbl compact">
          <thead><tr><th>{t('tcp.col.from')}</th><th>{t('tcp.col.since')}</th><th class="r">{t('tcp.t.sent')}</th><th class="r">{t('tcp.t.received')}</th></tr></thead>
          <tbody>
            {#each stats.conns as c (c.from)}
              <tr><td class="mono">{c.from}</td><td>{clock(c.since)}</td><td class="r mono">{fmtBytes(c.sent)}</td><td class="r mono">{fmtBytes(c.received)}</td></tr>
            {:else}
              <tr><td colspan="4" class="dim">{t('tcp.none')}</td></tr>
            {/each}
          </tbody>
        </table></div>
      </div>
      <div class="tcpp-note" style="margin-top:12px">{t('tcp.note')}</div>
    {/if}
  {/if}
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

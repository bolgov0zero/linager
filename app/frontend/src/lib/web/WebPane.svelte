<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { api as rawApi, ApiError, forServer, withServer, type WebCert } from '../api';
  import { plainNum, splitId } from '../fleet';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import CopyButton from '../CopyButton.svelte';
  import Icon from '../Icon.svelte';
  import ModeBar from '../ModeBar.svelte';
  import { isAdmin } from '../me.svelte';
  import { i18n, t } from '../i18n.svelte';
  import { native } from '../native';
  import { showToast } from '../toast';
  import KeyPanel from '../keys/KeyPanel.svelte';
  import { accountOf, type Entry } from '../keys/vault';
  import { getServerPref, setServerPref } from '../prefs';
  import { getActiveServer } from '../server-ctx';
  import { putWeb, resource, webOf } from './store.svelte';
  import { linkTarget } from './link';
  import { fitZoom, whyText, ZOOMS, zoomStep } from './web';

  // A web resource in a tab of the Console. Under the tab is the route of the connection: this computer, the server the resource is
  // opened through, the resource (the dashes move while it connects and while the page reloads, and break where the way is closed),
  // and the button "Refresh" at the right edge. The page itself is a frame on a loopback address: the proxy of the application behind it
  // carries every connection through the server and its agent.
  let { resId, tabId = 0, path: startPath = '', onlink, onedit, linager = getActiveServer() }: { resId: number; /** The Linager server the resource is on (the profile). */ linager?: string; /** The tab: a resource may be open in several, and its proxy stops with the last. */ tabId?: number; /** The page the tab opens first (a link that asked for a new tab). */ path?: string; /** A page of this resource asked for a new tab. */ onlink?: (path: string) => void; onedit: () => void } = $props();
  // svelte-ignore state_referenced_locally
  const api = forServer(linager, rawApi);
  // svelte-ignore state_referenced_locally
  const rid = plainNum(resId);
  /** The calls to the application about the proxy name the server of the resource. */
  const onServer = <T,>(fn: () => T): T => withServer(linager, fn);

  type Phase = 'conn' | 'ready' | 'reload';
  /** Why there is no page: the intermediary of the server is off, its agent is offline, the resource does not answer, it is gone. */
  type Fail = '' | 'proxy_off' | 'offline' | 'down' | 'cert' | 'gone' | 'failed';

  const r = $derived(resource(resId));
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  let phase = $state<Phase>('conn');
  let fail = $state<Fail>('');
  let url = $state('');
  let key = $state(0);
  // the scale of the page, kept for each resource (a page of a small interface is easier to read larger)
  // svelte-ignore state_referenced_locally
  let zoom = $state(Number(getServerPref(getActiveServer(), `linager.webzoom.${resId}`)) || 1);
  function setZoom(z: number): void {
    zoom = z;
    setServerPref(getActiveServer(), `linager.webzoom.${resId}`, String(z));
  }
  // the script that the proxy puts into the page says whether a login form is there; a key is then picked for it
  let frame = $state<HTMLIFrameElement | null>(null);
  /** The tab came to the screen: the keys go to the page. */
  export function focus(): void {
    frame?.focus();
  }
  let form = $state({ found: false, user: false, submit: false });
  // the width the page needs (sw) and the width it has (cw), in the pixels of the page
  let size = $state({ sw: 0, cw: 0 });
  let box = $state<HTMLDivElement | null>(null);
  // the page the frame is on now (it says so): the button "Refresh" reloads this one, and not the first page of the resource
  let curPath = '';
  function onMessage(ev: MessageEvent): void {
    const d = ev.data as { lgr?: string; found?: boolean; user?: boolean; submit?: boolean; sw?: number; cw?: number; path?: string; url?: string } | null;
    if (!frame || ev.source !== frame.contentWindow) return;
    if (d?.lgr === 'open' && typeof d.url === 'string' && url) return void openLink(d.url);
    if (d?.lgr !== 'form') return;
    if (typeof d.path === 'string' && d.path.startsWith('/') && !d.path.startsWith('//')) curPath = d.path;
    form = { found: !!d.found, user: !!d.user, submit: !!d.submit };
    size = { sw: Number(d.sw) || 0, cw: Number(d.cw) || 0 };
    if (measuring && zoom === 1) {
      measuring = false;
      if (box && size.sw > size.cw + 1) setZoom(fitZoom(box.clientWidth, size.sw));
      return;
    }
    autoFit();
  }
  /** A link of the page that asked for a new tab: a page of this resource is a new tab of the Console, another site goes to the browser of the system. */
  function openLink(href: string): void {
    const target = linkTarget(href, new URL(url).origin, r?.address ?? '');
    if (!target) return;
    if (target.kind === 'page') onlink?.(target.path);
    else void native.webExternal(target.url).catch(() => showToast(t('web.browser.failed')));
  }
  // "fit to width" is on by default: while it is on, a page that scrolls sideways is made smaller until it does not, whenever it says so. A
  // scale chosen by hand turns it off; the button turns it on again.
  // svelte-ignore state_referenced_locally
  let fitOn = $state(getServerPref(getActiveServer(), `linager.webfit.${resId}`) !== '0');
  function setFit(on: boolean): void {
    fitOn = on;
    setServerPref(getActiveServer(), `linager.webfit.${resId}`, on ? '1' : '0');
  }
  function autoFit(): void {
    if (!fitOn || !box || size.sw <= size.cw + 1) return;
    const z = fitZoom(box.clientWidth, size.sw);
    if (z < zoom - 0.005) setZoom(z);
  }
  // The button fits the page now, from the size it has at 100%: what the page says at another scale is not its own width (at 50% the
  // window of the page is twice as wide, and nothing overflows). So the scale goes to 100%, the page is asked to measure itself after the
  // layout has settled, and the answer is what the page is fitted by.
  let measuring = false;
  function toggleFit(): void {
    setFit(true);
    measuring = true;
    setZoom(1);
    setTimeout(() => frame?.contentWindow?.postMessage({ lgr: 'measure' }, url ? new URL(url).origin : '*'), 250);
  }
  /** A scale chosen by hand. */
  function manual(z: number): void {
    setFit(false);
    setZoom(z);
  }
  /** Fills the form with a key the person picked: the login, the password, or both and the button (what the Assistant types in the same way). */
  function fillKey(e: Entry, action: 'login' | 'password' | 'signin'): void {
    if (!frame?.contentWindow || !url) return;
    frame.contentWindow.postMessage({ lgr: 'fill', user: action === 'password' ? undefined : accountOf(e), pass: action === 'login' ? undefined : e.password, submit: action === 'signin' }, new URL(url).origin);
  }
  let alive = true;
  let opened = false;

  /** What the two parts of the route look like: the way from this computer to the server, and from the server to the resource. */
  const lines = $derived.by((): [string, string] => {
    if (fail === 'down' || fail === 'cert') return ['go', 'bad'];
    if (fail) return ['bad', 'idle'];
    if (phase !== 'ready') return ['go warn fast', 'go warn fast'];
    return ['go', r?.state === 'warn' ? 'go warn' : 'go'];
  });
  /** The way to the resource is encrypted (https); with http everything, a password too, goes as it is from the server to the resource. */
  const secure = $derived((r?.address ?? '').toLowerCase().startsWith('https:'));
  /** https, but the certificate is not checked: a man in the middle would not be seen. */
  const unchecked = $derived(secure && r?.tls_mode === 'off');
  const busy = $derived(!fail && phase !== 'ready');

  // ---- the certificate: a click on the key of the route opens a card; the agent of the server reads the certificate again ----
  let certOpen = $state(false);
  let cert = $state<WebCert | null>(null);
  let certState = $state<'idle' | 'busy' | 'none' | 'failed'>('idle');
  async function toggleCert(): Promise<void> {
    certOpen = !certOpen;
    if (!certOpen || !secure || !r) return;
    certState = 'busy';
    try {
      cert = (await api.webProbe(splitId(r.server_id).id, r.address)).cert;
      certState = cert ? 'idle' : 'none';
    } catch {
      cert = null;
      certState = 'failed';
    }
  }
  /** What the certificate says against the way it is judged: the pinned fingerprint must be the one that is shown now. */
  const certVerdict = $derived.by((): { tone: 'ok' | 'bad' | 'warn'; key: string } | null => {
    if (!cert || !r) return null;
    if (r.tls_mode === 'pin') return cert.pin === r.tls_pin ? { tone: 'ok', key: 'web.cert.pinOk' } : { tone: 'bad', key: 'web.cert.pinBad' };
    if (r.tls_mode === 'verify') return cert.valid ? { tone: 'ok', key: 'web.cert.verifyOk' } : { tone: 'bad', key: 'web.cert.verifyBad' };
    return { tone: 'warn', key: 'web.cert.offNote' };
  });
  const certDate = (iso: string): string => (iso ? new Date(iso).toLocaleDateString(i18n.locale, { year: 'numeric', month: 'long', day: 'numeric' }) : '—');
  $effect(() => {
    if (!certOpen) return;
    const close = (e: MouseEvent): void => {
      if (!(e.target as Element | null)?.closest('.wcert-w')) certOpen = false;
    };
    const esc = (e: KeyboardEvent): void => {
      if (e.key === 'Escape') certOpen = false;
    };
    document.addEventListener('mousedown', close);
    document.addEventListener('keydown', esc);
    return () => {
      document.removeEventListener('mousedown', close);
      document.removeEventListener('keydown', esc);
    };
  });
  const serverDot = $derived(busy ? 'chk' : fail === 'proxy_off' || fail === 'offline' ? 'off' : 'ok');

  /** Connects: says to the server that the resource is opened (the journal), asks the agent whether it answers, starts the proxy. */
  async function start(reload: boolean): Promise<void> {
    phase = reload ? 'reload' : 'conn';
    fail = '';
    form = { found: false, user: false, submit: false };
    try {
      let cur = r;
      if (!reload || !cur) {
        cur = webOf(linager, await api.webOpen(rid));
        putWeb(cur);
      }
      if (!cur.proxy_on) return void (fail = 'proxy_off');
      if (!cur.online) return void (fail = 'offline');
      cur = webOf(linager, await api.webCheckOne(rid)); // a fresh answer: the one of the last minute may be old
      putWeb(cur);
      if (!alive) return;
      if (cur.state === 'crit') return void (fail = cur.text === 'cert_changed' || cur.text === 'cert_untrusted' ? 'cert' : 'down');
      if (!cur.online) return void (fail = 'offline');
      const o = await onServer(() => native.webOpen(rid, cur.address, reload, String(tabId), reload ? curPath : startPath, { mode: cur.tls_mode, pin: cur.tls_pin }));
      url = o.url;
      key++; // a new frame: the same address would not reload the page
    } catch (e) {
      fail = e instanceof ApiError && e.status === 404 ? 'gone' : 'failed';
    }
  }

  onMount(() => {
    opened = true;
    void start(false);
  });
  onDestroy(() => {
    alive = false;
    if (opened) void onServer(() => native.webClose(rid, String(tabId))).catch(() => undefined);
  });

  function loaded(): void {
    if (url) phase = 'ready';
  }
</script>

<svelte:window onmessage={onMessage} />

{#snippet routeCtx()}
    <div class="rt" role="img" aria-label={t('web.route', { server: r?.server_name ?? '' })}>
      <span class="rt-end" class:ok={!fail} class:bad={fail === 'proxy_off' || fail === 'offline'} title={t('web.route.here')}><Icon name="monitor" size={16} /></span>
      <span class="ln {lines[0]}"></span>
      <span class="sb" title={t('web.route.via', { server: r?.server_name ?? '' })}><span class="dot {serverDot}"></span>{r?.server_name ?? ''}</span>
      <span class="ln {lines[1]}"></span>
      <span class="rt-end" class:ok={!fail && phase === 'ready'} class:bad={!!fail} title={r?.name ?? ''}><Icon name={r?.icon ?? 'globe'} size={16} /></span>
      <span class="wcert-w">
        <button class="sb sch" type="button" aria-expanded={certOpen} title={!secure ? t('web.scheme.http') : unchecked ? t('web.scheme.httpsOff') : t('web.scheme.https')} onclick={() => void toggleCert()}><Icon name="key-round" size={13} /><span class="dot" class:crit={!secure} class:warn={unchecked}></span></button>
        {#if certOpen}
          <div class="wcert" role="dialog" aria-label={t('web.cert.title')}>
            <h4>{t('web.cert.title')}</h4>
            {#if !secure}
              <p class="bad">{t('web.cert.http')}</p>
            {:else}
              <p class="dim">{t('web.cert.mode')}: <b>{t(`web.cert.mode.${r?.tls_mode ?? 'off'}`)}</b></p>
              {#if certState === 'busy'}<p class="dim">{t('dash.loading')}</p>
              {:else if certState === 'failed'}<p class="bad">{t('web.cert.failed')}</p>
              {:else if certState === 'none' || !cert}<p class="bad">{t('web.cert.none')}</p>
              {:else}
                <dl>
                  <div><dt>{t('web.cert.subject')}</dt><dd>{cert.subject || '—'}</dd></div>
                  <div><dt>{t('web.cert.issuer')}</dt><dd>{cert.issuer || '—'}</dd></div>
                  <div><dt>{t('web.cert.until')}</dt><dd>{certDate(cert.not_after)}</dd></div>
                  <div><dt>{t('web.cert.pin')}</dt><dd class="mono">{cert.pin}<CopyButton text={cert.pin} label={t('web.cert.pin')} /></dd></div>
                </dl>
                {#if certVerdict}<p class="verdict {certVerdict.tone}">{t(certVerdict.key)}</p>{/if}
              {/if}
              <small class="dim">{t('web.cert.note')}</small>
            {/if}
          </div>
        {/if}
      </span>
    </div>
  {#if busy}<span class="pbar" aria-hidden="true"></span>{/if}
{/snippet}
{#snippet sessionTools()}
  {#if url && !fail}<KeyPanel serverId={r?.server_id ?? ''} resourceId={rid} use="web" canFill={form.found} onact={fillKey} />{/if}
  <button class="btn icon sm" type="button" title={t('web.refresh')} aria-label={t('web.refresh')} onclick={() => void start(!!url && !fail)}><Icon name="refresh-cw" size={14} /></button>
  {#if url && !fail}<button class="btn sm icon" type="button" title={t('web.browser')} aria-label={t('web.browser')} onclick={() => void onServer(() => native.webBrowser(rid)).catch(() => showToast(t('web.browser.failed')))}><Icon name="external-link" size={14} /></button>{/if}
  <span class="mb-sepi"></span>
  <div class="wzoom" role="group" aria-label={t('web.zoom')}>
    <button class="btn icon sm" type="button" title={t('web.zoom.out')} aria-label={t('web.zoom.out')} disabled={zoom <= ZOOMS[0]} onclick={() => manual(zoomStep(zoom, -1))}><Icon name="minus" size={14} /></button>
    <button class="btn sm icon wz-v" type="button" title={t('web.zoom.reset')} aria-label={t('web.zoom.reset')} onclick={() => manual(1)}>{Math.round(zoom * 100)}%</button>
    <button class="btn icon sm" type="button" title={t('web.zoom.in')} aria-label={t('web.zoom.in')} disabled={zoom >= ZOOMS[ZOOMS.length - 1]} onclick={() => manual(zoomStep(zoom, 1))}><Icon name="plus" size={14} /></button>
  </div>
  <button class="btn icon sm" type="button" title={t('web.fit')} aria-label={t('web.fit')} aria-pressed={fitOn} onclick={toggleFit}><Icon name="scaling" size={14} /></button>
{/snippet}
{#snippet winTools()}
  {#if isAdmin() && r}<button class="btn sm icon" type="button" title={t('mode.more')} aria-label={t('mode.more')} aria-haspopup="menu" onclick={(e) => { const b = e.currentTarget.getBoundingClientRect(); menu = { x: b.left, y: b.bottom + 2, items: [{ key: 'edit', icon: 'pencil', label: t('web.edit'), onselect: onedit }] }; }}><Icon name="ellipsis" size={14} /></button>{/if}
{/snippet}

<div class="wpane">
  <ModeBar ctx={routeCtx} session={sessionTools} win={isAdmin() && r ? winTools : undefined} />
  {#if fail}
    <div class="pe">
      <div class="big"><Icon name={fail === 'offline' || fail === 'proxy_off' ? 'wifi-off' : 'circle-alert'} size={22} /></div>
      <h3>{t(`web.fail.${fail}.title`, { server: r?.server_name ?? '' })}</h3>
      <p>{t(`web.fail.${fail}.text`, { server: r?.server_name ?? '', why: whyText(r?.text ?? '') })}</p>
      <div class="row">
        <button class="btn" type="button" onclick={() => void start(false)}><Icon name="refresh-cw" size={14} />{t('web.retry')}</button>
        {#if isAdmin() && r}<button class="btn" type="button" onclick={onedit}><Icon name="pencil" size={14} />{t('web.edit')}</button>{/if}
      </div>
    </div>
  {:else if url}
    <!-- a scaled frame: it is made 1/zoom larger and shrunk back, so the page lays out as in a window of that size -->
    <div class="wfw" bind:this={box}>
      {#key key}
        <iframe bind:this={frame} class="wframe" class:ld={phase !== 'ready'} style="width:{100 / zoom}%;height:{100 / zoom}%;transform:scale({zoom})" title={r?.name ?? ''} src={url} referrerpolicy="no-referrer" allow="clipboard-read; clipboard-write; fullscreen" onload={loaded}></iframe>
      {/key}
    </div>
  {/if}
</div>
{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}

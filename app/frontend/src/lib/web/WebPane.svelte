<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { api, ApiError } from '../api';
  import Icon from '../Icon.svelte';
  import { isAdmin } from '../me.svelte';
  import { t } from '../i18n.svelte';
  import { native } from '../native';
  import KeyPicker from '../keys/KeyPicker.svelte';
  import { accountOf, type Entry } from '../keys/vault';
  import { getPref, setPref } from '../prefs';
  import { putWeb, resource } from './store.svelte';
  import { whyText, ZOOMS, zoomStep } from './web';

  // A web resource in a tab of the Console. Under the tab is the route of the connection: this computer, the server the resource is
  // opened through, the resource (the dashes move while it connects and while the page reloads, and break where the way is closed),
  // and the button "Refresh" at the right edge. The page itself is a frame on a loopback address: the proxy of the application behind it
  // carries every connection through the server and its agent.
  let { resId, onedit }: { resId: number; onedit: () => void } = $props();

  type Phase = 'conn' | 'ready' | 'reload';
  /** Why there is no page: the intermediary of the server is off, its agent is offline, the resource does not answer, it is gone. */
  type Fail = '' | 'proxy_off' | 'offline' | 'down' | 'gone' | 'failed';

  const r = $derived(resource(resId));
  let phase = $state<Phase>('conn');
  let fail = $state<Fail>('');
  let url = $state('');
  let key = $state(0);
  // the scale of the page, kept for each resource (a page of a small interface is easier to read larger)
  // svelte-ignore state_referenced_locally
  let zoom = $state(Number(getPref(`linager.webzoom.${resId}`)) || 1);
  function setZoom(z: number): void {
    zoom = z;
    setPref(`linager.webzoom.${resId}`, String(z));
  }
  // the script that the proxy puts into the page says whether a login form is there; a key is then picked for it
  let frame = $state<HTMLIFrameElement | null>(null);
  let form = $state({ found: false, user: false, submit: false });
  function onMessage(ev: MessageEvent): void {
    const d = ev.data as { lgr?: string; found?: boolean; user?: boolean; submit?: boolean } | null;
    if (!frame || ev.source !== frame.contentWindow || d?.lgr !== 'form') return;
    form = { found: !!d.found, user: !!d.user, submit: !!d.submit };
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
    if (fail === 'down') return ['go', 'bad'];
    if (fail) return ['bad', 'idle'];
    if (phase !== 'ready') return ['go warn fast', 'go warn fast'];
    return ['go', r?.state === 'warn' ? 'go warn' : 'go'];
  });
  const busy = $derived(!fail && phase !== 'ready');
  const serverDot = $derived(busy ? 'chk' : fail === 'proxy_off' || fail === 'offline' ? 'off' : 'ok');

  /** Connects: says to the server that the resource is opened (the journal), asks the agent whether it answers, starts the proxy. */
  async function start(reload: boolean): Promise<void> {
    phase = reload ? 'reload' : 'conn';
    fail = '';
    form = { found: false, user: false, submit: false };
    try {
      let cur = r;
      if (!reload || !cur) {
        cur = await api.webOpen(resId);
        putWeb(cur);
      }
      if (!cur.proxy_on) return void (fail = 'proxy_off');
      if (!cur.online) return void (fail = 'offline');
      cur = await api.webCheckOne(resId); // a fresh answer: the one of the last minute may be old
      putWeb(cur);
      if (!alive) return;
      if (cur.state === 'crit') return void (fail = 'down');
      if (!cur.online) return void (fail = 'offline');
      const o = await native.webOpen(resId, cur.address, reload);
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
    if (opened) void native.webClose(resId).catch(() => undefined);
  });

  function loaded(): void {
    if (url) phase = 'ready';
  }
</script>

<svelte:window onmessage={onMessage} />

<div class="wpane">
  <div class="route">
    <div class="rt" role="img" aria-label={t('web.route', { server: r?.server_name ?? '' })}>
      <span class="rt-end" class:ok={!fail} class:bad={fail === 'proxy_off' || fail === 'offline'} title={t('web.route.here')}><Icon name="monitor" size={16} /></span>
      <span class="ln {lines[0]}"></span>
      <span class="sb" title={t('web.route.via', { server: r?.server_name ?? '' })}><span class="dot {serverDot}"></span>{r?.server_name ?? ''}</span>
      <span class="ln {lines[1]}"></span>
      <span class="rt-end" class:ok={!fail && phase === 'ready'} class:bad={!!fail} title={r?.name ?? ''}><Icon name="globe" size={16} /></span>
    </div>
    <span class="grow"></span>
    {#if url && !fail}
      {#if form.found}<KeyPicker serverId={r?.server_id ?? ''} use="web" variant="icon" title={t('web.key')} onact={fillKey} />
      {:else}<button class="btn sm icon" type="button" disabled title={t('web.key.none')} aria-label={t('web.key.none')}><Icon name="key-round" size={14} /></button>{/if}
    {/if}
    <div class="wzoom" role="group" aria-label={t('web.zoom')}>
      <button class="btn icon sm" type="button" title={t('web.zoom.out')} aria-label={t('web.zoom.out')} disabled={zoom <= ZOOMS[0]} onclick={() => setZoom(zoomStep(zoom, -1))}><Icon name="minus" size={14} /></button>
      <button class="btn sm wz-v" type="button" title={t('web.zoom.reset')} aria-label={t('web.zoom.reset')} onclick={() => setZoom(1)}>{Math.round(zoom * 100)}%</button>
      <button class="btn icon sm" type="button" title={t('web.zoom.in')} aria-label={t('web.zoom.in')} disabled={zoom >= ZOOMS[ZOOMS.length - 1]} onclick={() => setZoom(zoomStep(zoom, 1))}><Icon name="plus" size={14} /></button>
    </div>
    <button class="btn icon sm" type="button" title={t('web.refresh')} aria-label={t('web.refresh')} onclick={() => void start(!!url && !fail)}><Icon name="refresh-cw" size={14} /></button>
    {#if busy}<span class="pbar" aria-hidden="true"></span>{/if}
  </div>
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
    <div class="wfw">
      {#key key}
        <iframe bind:this={frame} class="wframe" class:ld={phase !== 'ready'} style="width:{100 / zoom}%;height:{100 / zoom}%;transform:scale({zoom})" title={r?.name ?? ''} src={url} referrerpolicy="no-referrer" allow="clipboard-read; clipboard-write; fullscreen" onload={loaded}></iframe>
      {/key}
    </div>
  {/if}
</div>

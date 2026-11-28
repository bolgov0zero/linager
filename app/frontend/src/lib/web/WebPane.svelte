<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { api, ApiError } from '../api';
  import Icon from '../Icon.svelte';
  import { isAdmin } from '../me.svelte';
  import { t } from '../i18n.svelte';
  import { native } from '../native';
  import { putWeb, resource } from './store.svelte';
  import { whyText } from './web';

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
    {#key key}
      <iframe class="wframe" class:ld={phase !== 'ready'} title={r?.name ?? ''} src={url} referrerpolicy="no-referrer" allow="clipboard-read; clipboard-write; fullscreen" onload={loaded}></iframe>
    {/key}
  {/if}
</div>

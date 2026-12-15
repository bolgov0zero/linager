<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';
  import { i18n, setLocale, t } from './i18n.svelte';
  import KeysModal from './keys/KeysModal.svelte';
  import { checkVaultKnown, keyState, keysOpen } from './keys/store';
  import { nav, route as page, setSection } from './route.svelte';
  import { qs, unseenQS, watchQS } from './quicksupport/store.svelte';
  import { native } from './native';
  import { startAutoCheck, upd } from './update.svelte';
  import { onMount, untrack } from 'svelte';
  import { api, subscribeLive } from './api';
  import { showToast } from './toast';
  import { devs, hasModule, isAdmin, sections } from './me.svelte';
  import { currentTheme, setTheme } from './theme';

  import ServersMenu from './ServersMenu.svelte';
  import type { ServerEntry } from './servers.svelte';

  let { menu, flush = false, nativeWindows = false, children }: {
    /** What the button "Servers" does: open another server, sign in, sign out, add one. */
    menu: { onswitch: (id: string) => void; onsignin: (id: string) => void; onsignout: (id: string) => void; onsignoutall: () => void; onadd: () => void; onretry: (id: string) => void; oncheck: (e: ServerEntry) => void };
    flush?: boolean;
    nativeWindows?: boolean;
    children: Snippet;
  } = $props();

  /** Settings are a window of their own. */
  const openSettings = (): void => void native.openWindow('settings', devs.pending > 0 ? 'devices' : 'app', `${t('st.settings.window')} · Linager`, nativeWindows);

  let theme = $state(currentTheme());
  // an update of the Linager server is available (an administrator): a mark on the gear, like the one of the application
  let serverNew = $state(false);
  async function checkServer(): Promise<void> {
    if (!isAdmin()) return;
    try {
      const u = (await api.updates()).server;
      serverNew = !!u.available && u.available !== u.current;
    } catch {
      // optional
    }
  }
  // devices that wait for an approval (an administrator): a mark on the gear and a toast when a new one comes
  async function checkDevices(): Promise<void> {
    if (!isAdmin()) return;
    try {
      const n = (await api.devices()).pending;
      if (n > devs.pending) showToast(t('st.dev.newRequest', { n }));
      devs.pending = n;
    } catch {
      // optional
    }
  }
  // computers of Quick Support are marked on the button "Console" while the Console is not on the screen
  const qsMark = $derived(qs.computers.length > 0 && (nav.section !== 'console' || page.page === 'server'));
  const keyTitle = (base: string, state: string): string => (state === 'none' ? base : `${base} (${t('keys.state.' + state)})`);
  onMount(() => {
    void checkVaultKnown();
    const stop = startAutoCheck();
    void checkServer();
    const timer = setInterval(() => void checkServer(), 10 * 60_000);
    void checkDevices();
    const stopDevices = subscribeLive(() => void checkDevices(), ['devices']);
    return () => {
      stop();
      stopDevices();
      clearInterval(timer);
    };
  });

  // the right "Quick Support" may be given or taken while the application is open
  $effect(() => {
    if (hasModule('quicksupport')) return untrack(() => watchQS());
  });

  function flipTheme(): void {
    theme = theme === 'dark' ? 'light' : 'dark';
    setTheme(theme);
  }
</script>

<div class="app">
  <header class="topbar">
    <div class="brand"><img class="logo" src="icon.svg" alt="" /><b>Linager</b></div>
    <nav class="seg nav-tabs" aria-label="Sections">
      {#if sections().includes('console')}<button type="button" class:on={nav.section === 'console'} class:qs-pulse={qsMark && unseenQS()} aria-current={nav.section === 'console' ? 'page' : undefined} onclick={() => setSection('console')}><Icon name="terminal" size={15} />{t('nav.console')}{#if qsMark}<span class="qs-badge" role="img" aria-label="Quick Support">QS</span>{/if}</button>{/if}
      {#if sections().includes('dash')}<button type="button" class:on={nav.section === 'dash'} aria-current={nav.section === 'dash' ? 'page' : undefined} onclick={() => setSection('dash')}><Icon name="computer" size={15} />{t('nav.dashboard')}</button>{/if}
      {#if sections().includes('web')}<button type="button" class:on={nav.section === 'web'} aria-current={nav.section === 'web' ? 'page' : undefined} onclick={() => setSection('web')}><Icon name="waypoints" size={15} />{t('nav.web')}</button>{/if}
    </nav>
    <span class="grow"></span>
    <div class="top-actions">
      <ServersMenu {...menu} /><i class="mb-sepi"></i>
      <button class="btn ghost" type="button" onclick={() => setLocale(i18n.locale === 'ru' ? 'en' : 'ru')} title="Language">{i18n.locale === 'ru' ? 'RU' : 'EN'}</button>
      <button class="btn icon ghost" type="button" onclick={flipTheme} title={t('nav.theme')}><Icon name={theme === 'dark' ? 'sun' : 'moon'} size={16} /></button>
      <i class="mb-sepi"></i>
      <button class="btn icon ghost" type="button" data-keys={$keyState} title={keyTitle(t('keys.app.menu'), $keyState)} aria-label={keyTitle(t('keys.app.menu'), $keyState)} onclick={() => keysOpen.set(true)}><Icon name="key-round" size={16} /></button>
      <button class="btn icon ghost" class:has-mark={upd.info?.newer || serverNew || devs.pending > 0} type="button" title={devs.pending > 0 ? t('st.dev.mark', { n: devs.pending }) : upd.info?.newer ? t('set.upd.mark') : serverNew ? t('set.serverUpdate') : t('nav.settings')} aria-label={t('nav.settings')} onclick={openSettings}><Icon name="sliders-horizontal" size={16} /></button>
    </div>
  </header>
  <main class="view" class:has-sp={flush}>{@render children()}</main>
</div>
{#if $keysOpen}<KeysModal onclose={() => keysOpen.set(false)} />{/if}

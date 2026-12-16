<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from './Icon.svelte';
  import { t } from './i18n.svelte';
  import { servers, type ServerEntry, type ServerState } from './servers.svelte';

  // The button "Servers" of the top bar and its menu: every server the application knows, how it is doing, and what can be done with it.
  // With one server the button shows its name; with several, how many there are and how many of them have trouble.
  let { onswitch, onsignin, onsignout, onsignoutall, onadd, onretry, oncheck }: {
    onswitch: (id: string) => void;
    onsignin: (id: string) => void;
    onsignout: (id: string) => void;
    onsignoutall: () => void;
    onadd: () => void;
    onretry: (id: string) => void;
    oncheck: (e: ServerEntry) => void;
  } = $props();

  let open = $state(false);
  let root = $state<HTMLElement | null>(null);

  const list = $derived(servers.list);
  const trouble = $derived(list.filter((s) => s.state !== 'ok').length);
  const current = $derived(list.find((s) => s.id === servers.current));
  const dot: Record<ServerState, string> = { ok: '', login: 'warn', wait: 'warn', down: 'off', pin: 'crit' };

  function away(e: MouseEvent): void {
    if (open && root && !root.contains(e.target as Node)) open = false;
  }
  function key(e: KeyboardEvent): void {
    if (open && e.key === 'Escape') {
      e.stopPropagation();
      open = false;
    }
  }
  onMount(() => {
    document.addEventListener('mousedown', away);
    return () => document.removeEventListener('mousedown', away);
  });
  const run = (fn: () => void): void => {
    open = false;
    fn();
  };
</script>

<svelte:window onkeydown={key} />

<div class="sv-w" bind:this={root}>
  <button class="sv-pill" type="button" aria-expanded={open} aria-haspopup="menu" title={t('srv.menu.title')} onclick={() => (open = !open)}>
    <Icon name="server" size={14} />
    <span class="nm">{list.length > 1 ? t('srv.count', { n: list.length }) : (current?.title ?? t('srv.menu.title'))}</span>
    {#if list.length > 1 && trouble > 0}<span class="sv-bad" aria-label={t('srv.trouble', { n: trouble })}>{trouble}</span>{/if}
    <Icon name="chevron-down" size={13} />
  </button>
  {#if open}
    <div class="sv-menu" role="menu">
      <h4>{list.length > 1 ? t('srv.menu.title') : t('srv.menu.one')}</h4>
      {#each list as s (s.id)}
        <div class="sv-row" class:cur={s.id === servers.current} role="menuitem" tabindex="-1">
          <button class="sv-main" type="button" disabled={s.state === 'pin'} onclick={() => run(() => (s.state === 'ok' ? onswitch(s.id) : s.state === 'login' ? onsignin(s.id) : onretry(s.id)))}>
            <i class="dot {dot[s.state]}"></i>
            <span class="t1"><b>{s.title}</b><small>{s.address}</small></span>
            <span class="st {s.state === 'ok' ? '' : s.state === 'down' || s.state === 'pin' ? 'crit' : 'warn'}">{s.id === servers.current && s.state === 'ok' ? t('srv.state.current') : t(`srv.state.${s.state}`)}</span>
          </button>
          {#if s.state === 'login'}<button class="btn flat sm" type="button" onclick={() => run(() => onsignin(s.id))}>{t('srv.signin')}</button>
          {:else if s.state === 'down'}<button class="btn flat sm" type="button" onclick={() => run(() => onretry(s.id))}>{t('srv.retry')}</button>
          {:else if s.state === 'pin'}<button class="btn flat sm" type="button" onclick={() => run(() => oncheck(s))}>{t('srv.check')}</button>
          {:else}<button class="btn icon ghost sm" type="button" title={t('srv.signout')} aria-label={t('srv.signout')} onclick={() => run(() => onsignout(s.id))}><Icon name="log-out" size={14} /></button>{/if}
        </div>
      {/each}
      <hr />
      <button class="sv-foot" type="button" onclick={() => run(onadd)}><Icon name="plus" size={15} />{t('srv.add')}</button>
      {#if list.length > 1}<button class="sv-foot danger" type="button" onclick={() => run(onsignoutall)}><Icon name="log-out" size={15} />{t('srv.signoutAll')}</button>{/if}
    </div>
  {/if}
</div>

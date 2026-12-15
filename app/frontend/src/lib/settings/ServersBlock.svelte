<script lang="ts">
  import { onMount } from 'svelte';
  import { api, forServer } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { rightsOn } from '../me.svelte';
  import { native } from '../native';
  import { announceServers, servers, setServers, setServerState, type ServerState } from '../servers.svelte';
  import { sortable } from '../sortable';

  // Settings, Application: the Linager servers this computer knows, in the order of the lists (drag a row to move it), with how each one is
  // doing, and what can be done with it here: sign out, forget. Adding a server is in the main window, in the menu "Servers".
  let busy = $state(false);
  const dot: Record<ServerState, string> = { ok: '', login: 'warn', wait: 'warn', down: 'off', pin: 'crit' };

  async function refresh(): Promise<void> {
    try {
      setServers(await native.state());
    } catch {
      // the list stays as it was
    }
  }
  onMount(() => void refresh());

  async function reorder(from: number, to: number): Promise<void> {
    const ids = servers.list.map((s) => s.id);
    const [moved] = ids.splice(from, 1);
    ids.splice(to, 0, moved);
    try {
      setServers(await native.order(ids));
      announceServers();
    } catch {
      void refresh();
    }
  }
  async function signOut(id: string): Promise<void> {
    if (busy) return;
    busy = true;
    try {
      await forServer(id, api).logout();
    } catch {
      // the server did not answer: the connection is closed anyway
    }
    try {
      setServers(await native.disconnect(id));
      setServerState(id, 'login');
      announceServers();
    } finally {
      busy = false;
    }
  }
  async function forget(id: string, title: string): Promise<void> {
    if (busy || !(await confirmAsk({ title: t('srv.forget.title', { name: title }), text: t('srv.forget.text'), ok: t('login.forget'), danger: true }))) return;
    busy = true;
    try {
      setServers(await native.forget(id));
      announceServers();
    } finally {
      busy = false;
    }
  }
  const roleOf = (id: string): string => {
    const r = rightsOn(id)?.role;
    return r ? t(`st.users.role.${r}`) : '';
  };
</script>

<section>
  <h4 class="gr-t">{t('srv.block.title')}</h4>
  <div class="pf-list">
    <div class="srv-list" use:sortable={{ onreorder: (a, b) => void reorder(a, b) }}>
      {#each servers.list as s (s.id)}
        <div class="srv-r">
          <span class="gr" aria-hidden="true"><Icon name="grip-vertical" size={16} /></span>
          <i class="dot {dot[s.state]}"></i>
          <div class="t1"><b>{s.title}{#if roleOf(s.id)}<span class="role">{roleOf(s.id)}</span>{/if}</b><small>{s.address}</small></div>
          <span class="st">{t(`srv.state.${s.state}`)}</span>
          {#if s.open}<button class="btn icon ghost sm" type="button" disabled={busy} title={t('srv.signout')} aria-label={t('srv.signout')} onclick={() => void signOut(s.id)}><Icon name="log-out" size={14} /></button>{/if}
          <button class="btn icon ghost sm danger-t" type="button" disabled={busy} title={t('login.forget')} aria-label={t('login.forget')} onclick={() => void forget(s.id, s.title)}><Icon name="trash-2" size={14} /></button>
        </div>
      {/each}
    </div>
    <div class="pfr gr"><span class="gr-l"><small>{t('srv.block.hint')}</small></span></div>
  </div>
</section>

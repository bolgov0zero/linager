<script lang="ts">
  import { visibleInterval } from '../../live';
  import { assistantApi, ApiError, desktopApi, type AssistSas, type AssistSession, type DesktopState, type ServerDetail } from '../../api';
  import Icon from '../../Icon.svelte';
  import { t } from '../../i18n.svelte';
  import Modal from '../../Modal.svelte';
  import { native } from '../../native';
  import Switch from '../../Switch.svelte';
  import { showToast } from '../../toast';

  // Windows: the service of the remote desktop (turn it on or off), the sessions of the computer and the policy that lets the
  // agent send Ctrl+Alt+Del. The picture of the Assistant is set in the window of the Assistant, the number of operators per
  // session in Settings.
  let { s, canDesktop = true, nativeWindows = false, onchanged }: { s: ServerDetail; canDesktop?: boolean; nativeWindows?: boolean; /** The state of the remote desktop changed: the page reads the server again. */ onchanged?: () => void } = $props();

  const serverId = $derived(s.id);
  const online = $derived(s.online);
  const err = (e: unknown): string => (e instanceof ApiError && e.code ? e.code : t('common.genericError'));

  // ---- remote desktop (RDP) ----
  let rdp = $state<DesktopState | null>(null);
  let rdpError = $state('');
  let rdpBusy = $state(false);
  let confirmOff = $state(false);

  async function loadRdp(): Promise<void> {
    try {
      rdp = await desktopApi.state(serverId);
      rdpError = '';
    } catch (e) {
      rdp = null;
      rdpError = err(e);
    }
  }
  $effect(() => {
    void serverId;
    if (canDesktop && online) void loadRdp();
  });
  async function rdpEnable(): Promise<void> {
    rdpBusy = true;
    try {
      await desktopApi.enable(serverId);
      showToast(t('desk.enabled'));
      await loadRdp();
      onchanged?.();
    } catch (e) {
      showToast(err(e));
    } finally {
      rdpBusy = false;
    }
  }
  async function rdpDisable(): Promise<void> {
    rdpBusy = true;
    try {
      await desktopApi.disable(serverId);
      confirmOff = false;
      showToast(t('manage.rdpDisabled'));
      await loadRdp();
      onchanged?.();
    } catch (e) {
      confirmOff = false;
      showToast(err(e));
    } finally {
      rdpBusy = false;
    }
  }

  // ---- Windows sessions ----
  let sessions = $state<AssistSession[] | null>(null);
  let sessionsError = $state('');
  /** The Ctrl+Alt+Del policy of Windows; null while unknown or when the agent does not report it. */
  let sas = $state<AssistSas | null>(null);
  let sasBusy = $state(false);
  /** The dialog of the Ctrl+Alt+Del policy: the value it would set, null when closed. */
  let confirmSas = $state<boolean | null>(null);

  async function loadSessions(): Promise<void> {
    try {
      const res = await assistantApi.sessions(serverId);
      sessions = res.sessions;
      if (res.sas) sas = res.sas;
      sessionsError = '';
    } catch (e) {
      sessionsError = e instanceof ApiError && e.status === 501 ? t('manage.noModule') : t('common.genericError');
    }
  }
  $effect(() => {
    void serverId;
    if (!online) return;
    void loadSessions();
    const timer = visibleInterval(() => void loadSessions(), 15000);
    return () => clearInterval(timer);
  });
  async function setSas(enable: boolean): Promise<void> {
    sasBusy = true;
    try {
      sas = await assistantApi.setSas(serverId, enable);
      showToast(t(sas.enabled ? 'manage.sasAllowed' : 'manage.sasDenied'));
    } catch (e) {
      showToast(e instanceof ApiError && e.status === 501 ? t('manage.noModule') : err(e));
    } finally {
      confirmSas = null;
      sasBusy = false;
    }
  }

  const rdpSessions = $derived((sessions ?? []).filter((x) => x.type === 'rdp'));
  const rdpActive = $derived(rdpSessions.filter((x) => x.state === 'active').length);
  const rdpOn = $derived(!!rdp && rdp.enabled && rdp.listening);
  function stateText(x: AssistSession): string {
    const key = `manage.state.${x.state}`;
    const text = t(key);
    return text === key ? x.state : text;
  }
  const openSession = (): void => void native.openWindow('asst', serverId, s.name, nativeWindows);
</script>

<div class="manage">
  <div class="tiles2">
    {#if canDesktop}
      <section class="tile2">
        <div class="tile2-h"><Icon name="monitor" size={18} /><h4>{t('manage.rdp')}</h4>
          {#if online && rdp?.supported}<Switch checked={rdp.enabled} label={t('manage.rdp')} disabled={rdpBusy} onflip={() => (rdp?.enabled ? (confirmOff = true) : void rdpEnable())} />{/if}
        </div>
        {#if !online}<p class="dim">{t('manage.offline')}</p>
        {:else if rdpError}<div class="err" role="alert">{rdpError}</div>
        {:else if !rdp}<p class="dim">{t('dash.loading')}</p>
        {:else if !rdp.supported}
          <div><span class="badge b-warn">{t('manage.rdpUnavailable')}</span></div>
          <p class="dim">{t('manage.rdpHome', { edition: rdp.edition })}</p>
        {:else}
          <div class="tile2-state state"><span class="dot" class:warn={!rdpOn}></span><span class="cap">{rdp.enabled ? t('manage.rdpOn') : t('manage.rdpOff')}</span></div>
          <dl class="d-kv">
            <dt>{t('manage.rdpPort')}</dt><dd class="mono">{rdp.port}</dd>
            <dt>{t('manage.rdpService')}</dt><dd>{rdp.service || '—'}</dd>
            <dt>{t('manage.rdpListening')}</dt><dd>{rdp.listening ? t('win.yes') : t('win.no')}</dd>
            <dt>{t('manage.rdpSessions')}</dt><dd>{sessions ? t('manage.rdpSessionsValue', { n: rdpSessions.length, active: rdpActive }) : '—'}</dd>
          </dl>
          <p class="dim">{rdp.enabled ? t('manage.rdpOnNote') : t('manage.rdpOffNote')}</p>
        {/if}
      </section>
    {/if}

    {#if online && sas}
      <section class="tile2">
        <div class="tile2-h"><Icon name="keyboard" size={18} /><h4>{t('manage.sas')}</h4>
          <Switch checked={sas.enabled} label={t('manage.sas')} disabled={sasBusy} onflip={() => (confirmSas = !sas?.enabled)} />
        </div>
        <div class="tile2-state state"><span class="dot" class:warn={!sas.enabled}></span><span class="cap">{sas.enabled ? t('manage.sasOn') : t('manage.sasOff')}</span></div>
        <p class="dim">{t('manage.sasNote')}</p>
        <p class="dim">{t('manage.sasPolicy', { n: sas.policy })}</p>
      </section>
    {/if}
  </div>

  <section class="panel flush">
    <div class="box-h"><h4>{t('manage.sessions')}</h4><span class="grow"></span>
      <button class="btn flat sm icon" type="button" title={t('sp.refresh')} aria-label={t('sp.refresh')} disabled={!online} onclick={() => void loadSessions()}><Icon name="refresh-cw" size={14} /></button></div>
    {#if !online}<p class="dim box-p">{t('manage.offline')}</p>
    {:else if sessionsError}<div class="err box-p" role="alert">{sessionsError}</div>
    {:else if !sessions}<p class="dim box-p">{t('dash.loading')}</p>
    {:else if sessions.length === 0}<p class="dim box-p">{t('manage.noSessions')}</p>
    {:else}
      <table class="tbl rows tall">
        <thead><tr><th>{t('manage.col.user')}</th><th style="width:120px">{t('manage.col.type')}</th><th style="width:130px">{t('manage.col.state')}</th><th style="width:48px">{t('manage.col.id')}</th><th style="width:140px"></th></tr></thead>
        <tbody>
          {#each sessions as x (x.id)}
            <tr>
              <td><b>{x.user || t('assist.noUser')}</b></td>
              <td><span class="two-l"><span>{t(`assist.type.${x.type}`)}</span>{#if x.client}<small>{x.client}</small>{/if}</span></td>
              <td><span class="state"><span class="dot" class:off={x.state !== 'active'}></span>{stateText(x)}</span></td>
              <td class="mono dim">{x.id}</td>
              <td class="end">{#if x.screen}<button class="btn flat sm icon" type="button" title={t('assist.name')} aria-label={t('assist.name')} onclick={openSession}><Icon name="life-buoy" size={14} /></button>{:else}<span class="dim">{t('assist.noScreen')}</span>{/if}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </section>
</div>

{#if confirmSas !== null}
  <Modal title={confirmSas ? t('manage.sasAllowTitle') : t('manage.sasDenyTitle')} onclose={() => (confirmSas = null)}>
    <p>{confirmSas ? t('manage.sasAllowText') : t('manage.sasDenyText')}</p>
    <p class="dim">{t('manage.sasNote2')}</p>
    {#snippet foot()}
      <span class="spacer"></span>
      <button class="btn" type="button" onclick={() => (confirmSas = null)}>{t('win.cancel')}</button>
      <button class="btn danger" type="button" disabled={sasBusy} onclick={() => void setSas(confirmSas === true)}>{confirmSas ? t('manage.sasAllow') : t('manage.sasDeny')}</button>
    {/snippet}
  </Modal>
{/if}

{#if confirmOff}
  <Modal title={t('manage.rdpOffTitle')} onclose={() => (confirmOff = false)}>
    <p>{t('manage.rdpOffText')}</p>
    <p class="dim">{t('manage.rdpOffNote2')}</p>
    {#snippet foot()}
      <span class="spacer"></span>
      <button class="btn" type="button" onclick={() => (confirmOff = false)}>{t('win.cancel')}</button>
      <button class="btn danger" type="button" disabled={rdpBusy} onclick={() => void rdpDisable()}>{t('manage.rdpDisable')}</button>
    {/snippet}
  </Modal>
{/if}


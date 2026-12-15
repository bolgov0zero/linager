<script lang="ts">
  import { onMount } from 'svelte';
  import { api as rawApi, ApiError, forServer, getActiveServer, type Group, type ResourceKind, type TlsMode, type WebProbe } from '../api';
  import { plainNum, splitId } from '../fleet';
  import { webOf, type WebRes } from './store.svelte';
  import CustomSelect from '../CustomSelect.svelte';
  import { errorText } from '../errors';
  import { flatten, folderOptions } from '../folders';
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import Modal from '../Modal.svelte';
  import { joinHostPort, splitHostPort, WEB_ICONS, whyText } from './web';

  // The dialog of a resource (administrators): the kind (a web page or a TCP port), the name, the icon, the device it is opened through and
  // the address. The address is used from that device: 127.0.0.1 there is that device, not this computer, and any other host is one that the
  // device can reach. Who may open a resource is chosen in the window of a user.
  let { resource = null, onclose, onsaved, ondelete, linager = resource?.sid ?? getActiveServer() }: { resource?: WebRes | null; onclose: () => void; onsaved: (r: WebRes) => void; ondelete?: (r: WebRes) => void; /** The Linager server the resource is made on or is of (the profile). */ linager?: string } = $props();
  // svelte-ignore state_referenced_locally
  const api = forServer(linager, rawApi);

  const MAX_NAME = 40;
  // svelte-ignore state_referenced_locally
  let name = $state(resource?.name ?? '');
  // the kind of a resource is chosen when it is made and does not change
  // svelte-ignore state_referenced_locally
  let kind = $state<ResourceKind>(resource?.kind ?? 'web');
  // svelte-ignore state_referenced_locally
  let icon = $state(resource?.icon ?? 'globe');
  // svelte-ignore state_referenced_locally
  const parts = resource?.kind === 'tcp' ? splitHostPort(resource.address) : { host: '127.0.0.1', port: '' };
  let host = $state(parts.host);
  let port = $state(parts.port);
  // svelte-ignore state_referenced_locally
  let localPort = $state(resource?.local_port ? String(resource.local_port) : '');
  function setKind(k: ResourceKind): void {
    if (icon === 'globe' || icon === 'cable') icon = k === 'tcp' ? 'cable' : 'globe';
    kind = k;
    probe = null;
    touched = false;
  }
  // svelte-ignore state_referenced_locally
  let serverId = $state(resource ? splitId(resource.server_id).id : '');
  // svelte-ignore state_referenced_locally
  let address = $state(resource?.address ?? '');
  // the folder: '' is the folder of the server (the default), else the id of a folder
  // svelte-ignore state_referenced_locally
  let folder = $state(resource?.own_group_id != null ? String(plainNum(resource.own_group_id)) : '');
  let servers = $state<{ id: string; name: string; os: string; group_id: number | null; online: boolean; proxy_enabled: boolean }[]>([]);
  let groups = $state<Group[]>([]);
  let loaded = $state(false);
  let touched = $state(false);
  let busy = $state(false);
  let error = $state('');
  let probe = $state<WebProbe | 'busy' | null>(null);
  // How the certificate of an https address is judged. Nothing chosen yet means "pin": a resource that was not https starts safe.
  // svelte-ignore state_referenced_locally
  let tlsChoice = $state<TlsMode | ''>(resource && resource.address.toLowerCase().startsWith('https:') ? resource.tls_mode : '');
  const isHttps = $derived(address.trim().toLowerCase().startsWith('https://'));
  const tls = $derived<TlsMode>(tlsChoice || 'pin');
  /** What the agent read from the address in the last check of this dialog (https only). */
  const cert = $derived(probe && probe !== 'busy' ? probe.cert : null);
  /** The fingerprint that was pinned when the resource was saved last, while the address and the server are still the same. */
  const savedPin = $derived(resource && resource.tls_mode === 'pin' && resource.address === address.trim() && splitId(resource.server_id).id === serverId ? resource.tls_pin : '');
  /** The fingerprint that is sent: the certificate of the last check, else the one that was pinned (else the server reads it itself). */
  const pin = $derived(tls === 'pin' ? (cert?.pin ?? savedPin) : '');
  const tlsOptions = $derived([
    { v: 'pin', t: t('web.form.tls.pin'), i: 'shield-check' },
    { v: 'verify', t: t('web.form.tls.verify'), i: 'lock' },
    { v: 'off', t: t('web.form.tls.off'), i: 'shield' },
  ]);
  const until = (iso: string): string => new Date(iso).toLocaleDateString();

  onMount(async () => {
    try {
      const [s, g] = await Promise.all([api.serversAll(), api.groups()]);
      servers = s;
      groups = g;
    } catch (e) {
      error = errorText(e);
    } finally {
      loaded = true;
    }
  });

  /** The servers that can carry a resource: Linux, with the intermediary on (the one of this resource is kept even if it was turned off since). */
  const options = $derived.by(() => {
    const path = new Map(flatten(groups).map((f) => [f.id, f.path]));
    return servers
      .filter((s) => s.proxy_enabled || s.id === serverId)
      .map((s) => {
        const where = s.group_id != null ? path.get(s.group_id) : undefined;
        return { v: s.id, t: s.name, b: where ? `${s.name} · ${where}` : s.name, i: 'server' };
      })
      .sort((a, b) => a.b.localeCompare(b.b));
  });
  // the list shows its first item when nothing is chosen, so an empty choice has an item of its own; a single server is chosen at once
  /** The folders to choose from; the first entry is the folder of the server the resource is opened through. */
  const folderChoices = $derived(folderOptions(groups, t('web.form.folderServer'), ''));
  const choices = $derived(serverId ? options : [{ v: '', t: t('web.form.pickServer'), i: 'server' }, ...options]);
  $effect(() => {
    if (!serverId && options.length === 1) serverId = options[0].v;
  });
  const addressOk = $derived.by(() => {
    try {
      const u = new URL(address.trim());
      return (u.protocol === 'http:' || u.protocol === 'https:') && u.hostname !== '' && u.username === '' && !/\s/.test(address.trim());
    } catch {
      return false;
    }
  });
  const tcpAddress = $derived(joinHostPort(host, port));
  const localOk = $derived(localPort.trim() === '' || (/^\d+$/.test(localPort.trim()) && Number(localPort) >= 1 && Number(localPort) <= 65535));
  /** The address that is sent and checked; '' while it is not complete. */
  const target = $derived(kind === 'tcp' ? tcpAddress : addressOk ? address.trim() : '');
  const valid = $derived(name.trim() !== '' && name.trim().length <= MAX_NAME && serverId !== '' && target !== '' && (kind === 'web' || localOk));
  const addressErr = $derived(touched && address.trim() !== '' && !addressOk);

  async function check(): Promise<void> {
    if (!target || !serverId) return;
    probe = 'busy';
    try {
      probe = await api.webProbe(serverId, target, kind);
    } catch (e) {
      probe = null;
      error = e instanceof ApiError && e.status === 503 ? t('web.form.agentOffline') : e instanceof ApiError && e.code === 'proxy_off' ? t('web.form.proxyOff') : errorText(e);
    }
  }
  async function save(): Promise<void> {
    touched = true;
    if (!valid || busy) return;
    busy = true;
    error = '';
    const body = { name: name.trim(), kind, icon, server_id: serverId, folder: folder === '' ? null : Number(folder), address: target, ...(kind === 'tcp' ? { local_port: Number(localPort || 0) } : isHttps ? { tls_mode: tls, ...(pin ? { tls_pin: pin } : {}) } : {}) };
    try {
      onsaved(webOf(linager, resource ? await api.webUpdate(resource.rid, body) : await api.webCreate(body)));
    } catch (e) {
      error = e instanceof ApiError && e.code === 'proxy_off' ? t('web.form.proxyOff') : e instanceof ApiError && e.code === 'invalid address' ? t(kind === 'tcp' ? 'web.form.tcp.bad' : 'web.form.addressBad') : e instanceof ApiError && e.code === 'cert_unreadable' ? t('web.form.tls.unreadable') : errorText(e);
    } finally {
      busy = false;
    }
  }
</script>

<Modal title={resource ? t('web.form.edit') : t('web.form.add')} {onclose}>
  <form class="mdl-stack" onsubmit={(e) => { e.preventDefault(); void save(); }}>
    {#if !resource}
      <div class="fl"><span>{t('web.form.kind')}</span>
        <span class="seg sm" role="group" aria-label={t('web.form.kind')}>
          <button type="button" aria-pressed={kind === 'web'} onclick={() => setKind('web')}>{t('web.form.kind.web')}</button>
          <button type="button" aria-pressed={kind === 'tcp'} onclick={() => setKind('tcp')}>{t('web.form.kind.tcp')}</button>
        </span>
      </div>
    {/if}
    <label class="fl"><span>{t('web.form.name')}</span>
      <span class="field"><input bind:value={name} maxlength={MAX_NAME} placeholder={t('web.form.namePh')} autocomplete="off" /></span>
    </label>
    <div class="fl"><span class="split">{t('web.form.icon')}<i>Lucide</i></span>
      <div class="web-icons">
        <div role="group" aria-label={t('web.form.icon')}>
          {#each WEB_ICONS as n (n)}<button type="button" aria-pressed={icon === n} title={n} aria-label={n} onclick={() => (icon = n)}><Icon name={n} size={17} /></button>{/each}
        </div>
      </div>
    </div>
    <div class="fl"><span>{t('web.form.server')}</span>
      {#if loaded && options.length === 0}<small>{t('web.form.noServers')}</small>
      {:else}<CustomSelect value={serverId} options={choices} onchange={(v) => { serverId = v; probe = null; }} />{/if}
      <small>{t('web.form.serverHint')}</small>
    </div>
    <div class="fl"><span>{t('web.form.folder')}</span>
      <CustomSelect value={folder} options={folderChoices} onchange={(v) => (folder = v)} />
      <small>{t('web.form.folderHint')}</small>
    </div>
    {#if kind === 'tcp'}
      <div class="fl"><label for="tcp-host">{t('web.form.tcp.target')}</label>
        <span class="row">
          <span class="field grow"><input id="tcp-host" class="mono" bind:value={host} placeholder="127.0.0.1" autocomplete="off" spellcheck="false" oninput={() => (probe = null)} onblur={() => (touched = true)} /></span>
          <span class="field web-port"><input class="mono" bind:value={port} placeholder="5432" inputmode="numeric" aria-label={t('web.form.tcp.port')} oninput={() => (probe = null)} onblur={() => (touched = true)} /></span>
          <button class="btn" type="button" disabled={!target || !serverId || probe === 'busy'} onclick={() => void check()}><Icon name="activity" size={14} />{t('web.form.check')}</button>
        </span>
        {#if touched && port.trim() !== '' && !tcpAddress}<small class="bad-t">{t('web.form.tcp.bad')}</small>{:else}<small>{t('web.form.tcp.hint')}</small>{/if}
        {#if probe === 'busy'}<span class="web-test"><span class="dot chk"></span>{t('web.form.checking')}</span>
        {:else if probe}<span class="web-test"><span class="dot {probe.state === 'ok' ? '' : probe.state}"></span><b>{probe.state === 'ok' ? t('web.st.ok') : probe.text === 'proxy_denied' ? t('web.st.denied') : t('web.st.crit')}</b><code>{probe.state === 'ok' ? `${t('web.st.connected')} · ${probe.ms ?? 0} ${t('web.ms')}` : whyText(probe.text)}</code></span>{/if}
      </div>
      <div class="fl"><label for="tcp-local">{t('web.form.tcp.local')}</label>
        <span class="field web-port" class:bad={!localOk}><input id="tcp-local" class="mono" bind:value={localPort} placeholder={t('web.form.tcp.localPh')} inputmode="numeric" /></span>
        <small>{t('web.form.tcp.localHint')}</small>
      </div>
    {:else}
    <div class="fl"><label for="web-addr">{t('web.form.address')}</label>
      <span class="row">
        <span class="field grow" class:bad={addressErr}><input id="web-addr" class="mono" bind:value={address} placeholder="http://127.0.0.1:3000/" autocomplete="off" spellcheck="false" oninput={() => (probe = null)} onblur={() => (touched = true)} /></span>
        <button class="btn" type="button" disabled={!addressOk || !serverId || probe === 'busy'} onclick={() => void check()}><Icon name="activity" size={14} />{t('web.form.check')}</button>
      </span>
      {#if addressErr}<small class="bad-t">{t('web.form.addressBad')}</small>{:else}<small>{t('web.form.addressHint')}</small>{/if}
      {#if probe === 'busy'}<span class="web-test"><span class="dot chk"></span>{t('web.form.checking')}</span>
      {:else if probe}<span class="web-test"><span class="dot {probe.state === 'ok' ? '' : probe.state}"></span><b>{probe.state === 'ok' ? t('web.st.ok') : probe.text === 'proxy_denied' ? t('web.st.denied') : probe.state === 'warn' ? t('web.st.warn') : t('web.st.crit')}</b><code>{probe.state === 'ok' ? `${probe.text} · ${probe.ms ?? 0} ${t('web.ms')}` : whyText(probe.text)}</code></span>{/if}
    </div>
    {/if}
    {#if kind === 'web' && isHttps}
      <div class="fl"><span>{t('web.form.tls')}</span>
        <CustomSelect value={tls} options={tlsOptions} onchange={(v) => (tlsChoice = v as TlsMode)} />
        {#if tls === 'pin'}
          <small>{t('web.form.tls.hintPin')}</small>
          {#if pin}<span class="web-test"><b>{pin === savedPin ? t('web.form.tls.pinned') : t('web.form.tls.willPin')}</b><code>{pin}</code></span>
          {:else}<small>{t('web.form.tls.later')}</small>{/if}
        {:else if tls === 'verify'}
          <small>{t('web.form.tls.hintVerify')}</small>
          {#if cert}<small class:bad-t={!cert.valid}>{cert.valid ? t('web.form.tls.valid') : t('web.form.tls.invalid')}</small>{/if}
        {:else}<small class="bad-t">{t('web.form.tls.hintOff')}</small>{/if}
        {#if cert}
          <span class="web-test"><b>{t('web.form.tls.subject')}</b><code>{cert.subject}</code></span>
          <span class="web-test"><b>{t('web.form.tls.issuer')}</b><code>{cert.issuer}</code></span>
          <span class="web-test"><b>{t('web.form.tls.until')}</b><code>{until(cert.not_after)}</code></span>
        {/if}
      </div>
    {/if}
    {#if error}<div class="err" role="alert">{error}</div>{/if}
    <div class="row end">
      {#if resource && ondelete}<button class="btn ghost danger-t" type="button" disabled={busy} onclick={() => ondelete(resource)}><Icon name="trash-2" size={14} />{t('web.delete')}</button><span class="grow"></span>{/if}
      <button class="btn" type="button" disabled={busy} onclick={onclose}>{t('common.cancel')}</button>
      <button class="btn primary" type="submit" disabled={busy || !valid}>{resource ? t('common.save') : t('web.form.addBtn')}</button>
    </div>
  </form>
</Modal>

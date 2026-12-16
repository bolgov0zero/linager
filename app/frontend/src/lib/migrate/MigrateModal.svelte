<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { api, ApiError, forServer, type Group, type MigrationCheck, type MigrationManifest, type MigrationManifestDevice } from '../api';
  import { errorText } from '../errors';
  import type { FleetCard } from '../fleet.svelte';
  import { flatten } from '../folders';
  import { t } from '../i18n.svelte';
  import Icon from '../Icon.svelte';
  import { isAdminOn } from '../me.svelte';
  import Modal from '../Modal.svelte';
  import OsIcon from '../OsIcon.svelte';
  import { servers } from '../servers.svelte';
  import { fmtBytes } from '../status';

  // Where the chosen devices go and what goes with them. The application is the go-between: it takes the passports from
  // the server the devices are on, hands them to the target and then tells the source to send the agents there.
  let { devices, onclose, onstarted }: {
    /** The chosen devices, all of one server. */
    devices: FleetCard[];
    onclose: () => void;
    onstarted: () => void;
  } = $props();

  // svelte-ignore state_referenced_locally
  const sid = devices[0]?.sid ?? '';
  // svelte-ignore state_referenced_locally
  const ids = devices.map((d) => d.dev);
  const sourceName = servers.list.find((s) => s.id === sid)?.title ?? '';
  const others = $derived(servers.list.filter((s) => s.id !== sid && (s.state !== 'ok' || isAdminOn(s.id))));

  let manifest = $state<MigrationManifest | null>(null);
  let targetId = $state('');
  let check = $state<MigrationCheck | null>(null);
  let groups = $state<Group[]>([]);
  let address = $state<'external' | 'local'>('external');
  let folder = $state('same'); // "same", "" (none) or the id of a folder of the target
  let history = $state(true);
  let busy = $state(false);
  let error = $state('');
  let updating = $state<Record<string, boolean>>({});

  const targetName = $derived(servers.list.find((s) => s.id === targetId)?.title ?? '');
  const tooOld = (e: unknown, who: string): string => (e instanceof ApiError && e.status === 404 ? t('mig.serverOld', { name: who }) : errorText(e));

  async function loadManifest(): Promise<void> {
    try {
      manifest = await forServer(sid, api).migrationManifest(ids);
    } catch (e) {
      error = tooOld(e, sourceName);
    }
  }

  async function loadTarget(id: string): Promise<void> {
    check = null;
    groups = [];
    error = '';
    folder = 'same';
    if (!id || !manifest) return;
    try {
      const a = forServer(id, api);
      const asked = manifest.devices.map((d) => ({ pubkey: d.passport.pubkey, folder: d.passport.folder ?? [], tags: (d.passport.tags ?? []).map((x) => x.name) }));
      const [c, g] = await Promise.all([a.incomingCheck(asked), a.groups()]);
      if (id !== targetId) return;
      check = c;
      groups = g;
      if (!c.addresses.external) address = 'local';
      else if (!c.addresses.local) address = 'external';
    } catch (e) {
      if (id === targetId) error = tooOld(e, targetName);
    }
  }

  onMount(() => {
    void loadManifest().then(() => {
      targetId = others.find((s) => s.state === 'ok')?.id ?? '';
    });
    // an agent that is being updated becomes fit to move by itself
    const timer = setInterval(() => {
      if (Object.keys(updating).length > 0 && !busy) void loadManifest();
    }, 5000);
    return () => clearInterval(timer);
  });
  $effect(() => {
    const id = targetId;
    untrack(() => void loadTarget(id));
  });

  const here = $derived(new Set(check?.here ?? []));
  const why = (d: MigrationManifestDevice): string => (d.block ? t(`mig.block.${d.block}`) : here.has(d.passport.pubkey) ? t('mig.block.here') : '');
  const going = $derived((manifest?.devices ?? []).filter((d) => !why(d)));
  const need = $derived(going.reduce((a, d) => a + d.history_bytes, 0));
  const noRoom = $derived(history && !!check && (check.history_paused || (check.disk_free > 0 && need > check.disk_free)));
  const resources = $derived(going.flatMap((d) => (d.passport.resources ?? []).map((r) => r.name)));
  const shorter = $derived(!!check && !!manifest && history && Object.entries(manifest.retention).some(([k, v]) => (check?.retention[k] ?? v) < v));
  const chosenAddress = $derived(check?.addresses[address] ?? '');
  const folderNodes = $derived(flatten(groups));
  // the folders and tags of the target that are already open to somebody, where the devices are going to stand
  const shared = $derived([...(folder === 'same' ? (check?.shared_folders ?? []) : []), ...(check?.shared_tags ?? []).map((x) => `#${x}`)]);
  const ready = $derived(!busy && !!check && !!chosenAddress && going.length > 0 && !noRoom);

  async function update(d: MigrationManifestDevice): Promise<void> {
    updating[d.id] = true;
    try {
      await forServer(sid, api).updatesAgents([d.id], 'all', false);
    } catch (e) {
      delete updating[d.id];
      error = errorText(e);
    }
  }

  async function start(): Promise<void> {
    if (!ready || !check) return;
    busy = true;
    error = '';
    const target = forServer(targetId, api);
    try {
      const chosen = folder === 'same' || folder === '' ? null : Number(folder);
      const passports = going.map((d) => d.passport);
      const expected = await target.incomingExpect(passports, folder !== 'same', chosen);
      const accepted = new Set(expected.accepted);
      try {
        await forServer(sid, api).migrationsStart({
          target: targetName, target_id: check.id, address: chosenAddress, fingerprint: check.fingerprint, history,
          ids: going.filter((d) => accepted.has(d.passport.pubkey)).map((d) => d.id),
        });
      } catch (e) {
        await target.incomingDrop([...accepted]).catch(() => {});
        throw e;
      }
      onstarted();
    } catch (e) {
      error = errorText(e);
    } finally {
      busy = false;
    }
  }
</script>

<Modal title={t('mig.name')} {onclose} cls="mig-dlg">
  {#if !manifest}
    <p class="dim">{error || t('dash.loading')}</p>
  {:else if others.length === 0}
    <p>{t('mig.noTargets')}</p>
  {:else}
    <div class="mig-cols">
      <div class="mig-col">
        <div class="mig-h">{t('mig.to')}</div>
        <div class="mig-opts" role="radiogroup" aria-label={t('mig.to')}>
          {#each others as s (s.id)}
            <button type="button" role="radio" class="mig-opt" class:on={targetId === s.id} aria-checked={targetId === s.id} disabled={s.state !== 'ok'} onclick={() => (targetId = s.id)}>
              <span class="mig-rd"></span><span class="mig-t"><b>{s.title}</b><small>{s.address}</small></span>{#if s.state !== 'ok'}<em>{t(`srv.state.${s.state}`)}</em>{/if}
            </button>
          {/each}
        </div>
        <div class="mig-h">{t('mig.address')}</div>
        <div class="mig-two" role="radiogroup" aria-label={t('mig.address')}>
          {#each ['external', 'local'] as const as k (k)}
            <button type="button" role="radio" class="mig-opt" class:on={address === k && !!check?.addresses[k]} aria-checked={address === k} disabled={!check?.addresses[k]} onclick={() => (address = k)}>
              <span class="mig-rd"></span><span class="mig-t"><b>{t(`mig.address.${k}`)}</b><small>{check?.addresses[k] || '—'}</small></span>
            </button>
          {/each}
        </div>
        {#if address === 'local' && chosenAddress}<div class="warnbox">{t('mig.localWarn', { name: targetName })}</div>{/if}
        <label class="fl"><span>{t('mig.folder', { name: targetName })}</span>
          <select class="mig-sel" bind:value={folder}>
            <option value="same">{t('mig.folder.same', { name: sourceName })}</option>
            <option value="">{t('dash.group.none')}</option>
            {#each folderNodes as n (n.id)}<option value={String(n.id)}>{'  '.repeat(n.depth)}{n.name}</option>{/each}
          </select>
        </label>
        <label class="mig-hist">
          <input type="checkbox" bind:checked={history} />
          <span class="mig-t"><b>{t('mig.history')}</b>
            <span class="mig-kv"><span>{t('mig.history.size')}</span><span>≈ {fmtBytes(need)}</span></span>
            <span class="mig-kv" class:mig-bad={noRoom}><span>{t('mig.history.free', { name: targetName })}</span><span>{check && check.disk_free > 0 ? fmtBytes(check.disk_free) : '—'}</span></span>
          </span>
        </label>
        {#if noRoom}<div class="warnbox">{t(check?.history_paused ? 'mig.paused' : 'mig.noRoom', { name: targetName })}</div>{/if}
        {#if shorter}<div class="warnbox">{t('mig.shorter', { name: targetName })}</div>{/if}
      </div>
      <div class="mig-col">
        <div class="mig-h">{t('mig.devices', { n: manifest.devices.length })}</div>
        <div class="mig-list">
          {#each manifest.devices as d (d.id)}
            <div class="mig-row" class:off={!!why(d)}>
              <OsIcon os={d.os} /><b>{d.name}</b>
              <small>{(d.passport.folder ?? []).join(' / ') || t('dash.group.none')}</small>
              {#if d.passport.resources?.length}<small class="mig-res" title={d.passport.resources.map((r) => r.name).join(', ')}><Icon name="waypoints" size={12} />{d.passport.resources.length}</small>{/if}
              <span class="mig-st" class:warn={!!why(d) || !d.online}>
                <span>{why(d) || (d.online ? t('mig.online') : t('mig.later'))}</span>
                {#if d.block === 'agent_old'}<button class="btn flat sm icon" type="button" title={t('mig.updateAgent')} aria-label={t('mig.updateAgent')} disabled={updating[d.id]} onclick={() => void update(d)}><Icon name={updating[d.id] ? 'refresh-cw' : 'circle-arrow-up'} size={14} /></button>{/if}
              </span>
            </div>
          {/each}
        </div>
        {#if shared.length > 0}<div class="warnbox">{t('mig.shared', { name: targetName, places: shared.join(', ') })}</div>{/if}
        <p class="mig-note">{[t('mig.carries'), resources.length ? t('mig.carries.resources', { n: resources.length, names: resources.join(', '), target: targetName }) : '', t('mig.stays', { name: sourceName })].filter(Boolean).join(' ')}</p>
      </div>
    </div>
    {#if error}<div class="err" role="alert">{error}</div>{/if}
  {/if}
  {#snippet foot()}
    <span class="spacer"></span>
    <button class="btn" type="button" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" type="button" disabled={!ready} onclick={() => void start()}>{t('mig.start', { n: going.length })}</button>
  {/snippet}
</Modal>

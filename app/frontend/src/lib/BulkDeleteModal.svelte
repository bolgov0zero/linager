<script lang="ts">
  import { forServer, serverApi } from './api';
  import { errorText } from './errors';
  import { t } from './i18n.svelte';
  import Modal from './Modal.svelte';

  // Delete several devices at once: the same question as for one (uninstall the agents too), confirmed by typing how many.
  let { devices, onclose, ondeleted }: {
    devices: { sid: string; id: string; name: string; online: boolean }[];
    onclose: () => void;
    /** Called after the run, also when some could not be deleted. */
    ondeleted: () => void;
  } = $props();

  let uninstall = $state(true);
  let typed = $state('');
  let busy = $state(false);
  let failed = $state<string[]>([]);
  let error = $state('');
  const can = $derived(!busy && typed.trim() === String(devices.length));

  async function run(): Promise<void> {
    if (!can) return;
    busy = true;
    error = '';
    failed = [];
    for (const d of devices) {
      try {
        await forServer(d.sid, serverApi).deleteServer(d.id, d.name, uninstall);
      } catch (e) {
        failed = [...failed, d.name];
        error = errorText(e);
      }
    }
    busy = false;
    if (failed.length === 0) onclose();
    ondeleted();
  }
</script>

<Modal title={t('sel.deleteTitle', { n: devices.length })} {onclose}>
  <form class="mdl-stack" onsubmit={(e) => { e.preventDefault(); void run(); }}>
    <p>{t('sel.deleteText')}</p>
    <ul class="sel-names">{#each devices as d (d.sid + d.id)}<li>{d.name}{#if !d.online} <span class="dim">{t('tag.s.offline')}</span>{/if}</li>{/each}</ul>
    <label class="ck"><input type="checkbox" bind:checked={uninstall} />{t('delete.uninstall')}</label>
    {#if devices.some((d) => !d.online)}<p class="dim">{t('delete.uninstallOffline')}</p>{/if}
    <label class="fl"><span>{t('sel.typeCount', { n: devices.length })}</span><span class="field"><input autocomplete="off" spellcheck="false" inputmode="numeric" bind:value={typed} /></span></label>
    {#if failed.length > 0}<div class="err" role="alert">{t('sel.deleteFailed', { names: failed.join(', ') })} {error}</div>{/if}
    <div class="row end">
      <button class="btn" type="button" disabled={busy} onclick={onclose}>{t('common.cancel')}</button>
      <button class="btn danger" type="submit" disabled={!can}>{busy ? t('delete.deleting') : t('delete.confirm')}</button>
    </div>
  </form>
</Modal>

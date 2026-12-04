<script lang="ts">
  import { onMount } from 'svelte';
  import { qsApi, type QSFile, type QSLogEntry } from '../api';
  import { isUnauthorized } from '../errors';
  import { i18n, t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import { fmtUptime } from '../status';

  // The log of a Quick Support file: one row for a run of its program, the newest first.
  let { file, onclose, onauthlost }: { file: QSFile; onclose: () => void; onauthlost: () => void } = $props();

  let entries = $state<QSLogEntry[] | null>(null);
  let failed = $state(false);

  const units = $derived({ d: t('unit.d'), h: t('unit.h'), min: t('unit.min') });
  const when = (iso: string): string => new Date(iso).toLocaleString(i18n.locale, { dateStyle: 'short', timeStyle: 'short' });
  const lasted = (seconds: number): string => (seconds < 60 ? t('qs.log.seconds', { n: seconds }) : fmtUptime(seconds, units));

  async function load(): Promise<void> {
    failed = false;
    try {
      entries = (await qsApi.fileLog(file.id)).entries;
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
      else failed = true;
    }
  }
  onMount(() => void load());
</script>

<Modal title={t('qs.log.title', { name: file.label })} wide {onclose}>
  <div class="qs-log">
    {#if failed}<div class="err" role="alert">{t('common.genericError')}</div>
    {:else if entries === null}<p class="dim">{t('dash.loading')}</p>
    {:else if entries.length === 0}<p class="dim">{t('qs.log.empty')}</p>
    {:else}
      <div class="tbl-wrap">
        <table class="tbl">
          <thead><tr><th>{t('qs.log.time')}</th><th>{t('qs.log.computer')}</th><th>{t('qs.log.address')}</th><th class="r">{t('qs.log.duration')}</th></tr></thead>
          <tbody>
            {#each entries as e, i (i)}
              <tr>
                <td>{when(e.started_at)}</td>
                <td class="who"><span class="two-l"><b>{e.host}</b>{#if e.user}<small class="dim">{e.user}</small>{/if}</span></td>
                <td class="mono">{e.address}</td>
                <td class="r">{#if e.live}<span class="badge b-ok">{t('qs.log.live')}</span> {/if}{lasted(e.seconds)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </div>
  {#snippet foot()}
    <span class="spacer"></span>
    <button class="btn" type="button" onclick={onclose}>{t('common.close')}</button>
  {/snippet}
</Modal>

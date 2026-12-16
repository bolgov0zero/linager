<script lang="ts">
  import { winCall, type MacUpdate, type ServerDetail } from '../../api';
  import { errorText } from '../../errors';
  import Icon from '../../Icon.svelte';
  import { t } from '../../i18n.svelte';
  import { fmtBytes } from '../../status';

  // The updates of macOS are listed, not installed: macOS asks for the password of the owner of the disk for that.
  let { s }: { s: ServerDetail } = $props();
  const sid = $derived(s.id);

  let list = $state<MacUpdate[] | null>(null);
  let checkedAt = $state<Date | null>(null);
  let searching = $state(false);
  let error = $state('');

  async function check(force: boolean): Promise<void> {
    searching = true;
    error = '';
    try {
      const r = await winCall<{ updates: MacUpdate[]; checked: number }>(sid, 'macupdate', 'list', force ? { force: true } : {});
      list = r.updates;
      checkedAt = new Date(r.checked * 1000);
    } catch (e) {
      error = errorText(e);
    } finally {
      searching = false;
    }
  }

  const about = (u: MacUpdate): string => [u.version, u.size > 0 ? fmtBytes(u.size) : ''].filter(Boolean).join(' · ');
  const hasReboot = $derived((list ?? []).some((u) => u.restart));
</script>

<div class="sp-fill">
  <div class="sp-tools">
    <button class="btn flat sm" type="button" disabled={searching || !s.online} onclick={() => void check(list !== null)}><Icon name="refresh-cw" size={14} />{t('sp.upd.check')}</button>
    <span class="grow"></span>
    {#if list}<span class="dim">{t('sp.upd.count', { n: list.length })}{#if checkedAt}{' · '}{t('sp.upd.checked', { v: checkedAt.toLocaleString() })}{/if}</span>{/if}
  </div>
  {#if error}<div class="err" role="alert">{error}</div>{/if}
  <div class="banner">{t('mup.byHand')}</div>
  {#if searching}<div class="run-line"><span class="dim">{t('mup.checking')}</span><span class="bar busy"><i></i></span></div>{/if}
  <div class="panel flush fill"><table class="tbl compact fixed">
    <thead><tr><th>{t('wup.colTitle')}</th><th style="width:210px">{t('wup.colAbout')}</th><th style="width:70px"></th></tr></thead>
    <tbody>
      {#each list ?? [] as u (u.label)}
        <tr>
          <td class="mono" title={u.label}><b>{u.title}</b></td>
          <td class="mono dim">{about(u)}</td>
          <td class="r"><span class="pk-marks">
            {#if u.restart}<span class="badge b-mute" role="img" title={t('sp.upd.mark.reboot')} aria-label={t('sp.upd.mark.reboot')}><Icon name="power" size={13} /></span>{:else if hasReboot}<span class="pk-gap"></span>{/if}
          </span></td>
        </tr>
      {:else}
        <tr><td colspan="3" class="dim">{list === null ? (searching ? t('mup.checking') : t('wup.first')) : t('sp.upd.none')}</td></tr>
      {/each}
    </tbody>
  </table></div>
</div>

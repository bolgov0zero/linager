<script lang="ts">
  import type { ServerDetail } from '../api';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import { isHybrid, kexName } from '../kex';
  import { fmtBytes, fmtRate, fmtUptime, meter, sparkPath, isMacOs, isWindows } from '../status';

  let { s }: { s: ServerDetail } = $props();
  const sm = $derived(s.sample);
  const off = $derived(!s.online || !sm);
  const units = $derived({ d: t('unit.d'), h: t('unit.h'), min: t('unit.min') });
  const sp = (a: number[]) => sparkPath(a, 120, 34);
  const cpu = $derived(sp(s.recent.map((r) => r.cpu)));
  const mem = $derived(sp(s.recent.map((r) => r.mem)));
  const rx = $derived(sp((() => { const m = Math.max(1, ...s.recent.map((r) => r.rx)); return s.recent.map((r) => (r.rx / m) * 100); })()));
  const ifaces = $derived(sm?.net ?? []);
</script>

{#if !s.online}<p class="warnbox warn" style="margin-bottom:12px">{t('srv.offlineNotice')}</p>{/if}
<section class="passport" aria-label={t('sp.system')}>
  <div class="pp-head">
    <span class="pp-os"><Icon name={isWindows(s.os) || isMacOs(s.os) ? 'monitor' : 'server'} size={20} /></span>
    <span class="two-l"><h3>{s.system?.os ?? s.os}</h3><small class="mono">{[s.hostname, s.system?.kernel, s.system?.arch].filter(Boolean).join(' · ')}</small></span>
    <span class="grow"></span>
    <span class="two-l pp-link">
      <span class="state"><span class="dot" class:off={!s.online}></span>{s.online ? t('srv.ov.online') : t('srv.ov.offline')}</span>
      {#if !s.online && s.last_seen_at}<small>{t('srv.sys.lastSeen')}: {new Date(s.last_seen_at).toLocaleString()}</small>{/if}
    </span>
  </div>
  <div class="pp-facts">
    <div><Icon name="cpu" size={16} /><span class="pp-f"><small>{t('sp.sys.cpu')}</small><span>{s.system?.cpu_model ?? '—'}</span>{#if s.system}<small>{t('srv.ov.cores', { n: s.system.cpu_cores })}</small>{/if}</span></div>
    <div><Icon name="microchip" size={16} /><span class="pp-f"><small>{t('sp.sys.mem')}</small><span>{fmtBytes(s.system?.mem_total)}</span></span></div>
    <div><Icon name="clock" size={16} /><span class="pp-f"><small>{t('srv.sys.uptime')}</small><span>{sm ? fmtUptime(sm.uptime, units) : '—'}</span>{#if sm?.boot_time}<small>{t('srv.ov.since', { date: new Date(sm.boot_time * 1000).toLocaleString() })}</small>{/if}</span></div>
    <div><Icon name="plug" size={16} /><span class="pp-f"><small>{t('sp.sys.agent')}</small><span>{s.agent_version}</span><small>{t('srv.ov.enrolled', { date: new Date(s.enrolled_at).toLocaleDateString() })}</small>{#if s.online && s.kex}<small class:warnt={!isHybrid(s.kex)}>{isHybrid(s.kex) ? t('srv.ov.kexHybrid') : t('srv.ov.kexClassic', { name: kexName(s.kex) })}</small>{/if}</span></div>
  </div>
</section>

<div class="mcs">
  <div class="mc lv-{off ? 'ok' : meter(sm!.cpu)}">
    <div class="mc-h">CPU</div><div class="mc-v">{off ? '—' : Math.round(sm!.cpu)}{#if !off}<small>%</small>{/if}</div>
    <div class="mc-s">{#if sm?.load}{t(sm.host_load ? 'srv.ov.hostLoad' : 'srv.ov.load', { values: sm.load.map((x) => x.toFixed(2)).join(' · ') })}{/if}</div>
    {#if cpu.line}<svg class="spark" viewBox="0 0 120 34" preserveAspectRatio="none" aria-hidden="true"><path class="sa" d={cpu.area} /><path class="sl" d={cpu.line} vector-effect="non-scaling-stroke" /></svg>{/if}
  </div>
  <div class="mc lv-{off ? 'ok' : meter(sm!.mem_pct)}">
    <div class="mc-h">RAM</div><div class="mc-v">{off ? '—' : Math.round(sm!.mem_pct)}{#if !off}<small>%</small>{/if}</div>
    <div class="mc-s">{#if sm?.mem_total}{t('srv.ov.memTotal', { total: fmtBytes(sm.mem_total), swap: sm.swap_total ? `${fmtBytes(sm.swap_used ?? 0)} / ${fmtBytes(sm.swap_total)}` : '—' })}{/if}</div>
    {#if mem.line}<svg class="spark" viewBox="0 0 120 34" preserveAspectRatio="none" aria-hidden="true"><path class="sa" d={mem.area} /><path class="sl" d={mem.line} vector-effect="non-scaling-stroke" /></svg>{/if}
  </div>
  <div class="mc">
    <div class="mc-h">{t('sp.net.rx')}</div><div class="mc-v">{off ? '—' : fmtRate(sm!.rx_bps)}</div>
    <div class="mc-s">{#if !off}↑ {fmtRate(sm!.tx_bps)}{/if}</div>
    {#if rx.line}<svg class="spark" viewBox="0 0 120 34" preserveAspectRatio="none" aria-hidden="true"><path class="sa" d={rx.area} /><path class="sl" d={rx.line} vector-effect="non-scaling-stroke" /></svg>{/if}
  </div>
  <div class="mc disks">
    <div class="mc-h">{t('sp.disks')}</div>
    <div class="dk-list">
      {#each sm?.disks ?? [] as d (d.mount)}
        <div class="dk"><div><span class="mono">{d.mount}</span><b class="mono">{Math.round(d.pct)}%</b></div><span class="bar lv-{meter(d.pct)}"><i style="width:{Math.min(100, d.pct)}%"></i></span><small>{fmtBytes(d.used)} / {fmtBytes(d.total)}</small></div>
      {/each}
    </div>
  </div>
</div>

<section class="panel flush">
  <h4 class="ph">{t('sp.ifaces')}</h4>
  <table class="tbl compact">
    <thead><tr><th>{t('sp.if.name')}</th><th>{t('sp.if.state')}</th><th>IP</th><th>MAC</th><th class="r">{t('sp.if.rx')}</th><th class="r">{t('sp.if.tx')}</th><th class="r">{t('sp.if.rxTotal')}</th><th class="r">{t('sp.if.txTotal')}</th></tr></thead>
    <tbody>
      {#each ifaces as i (i.iface)}
        <tr><td class="mono"><b>{i.iface}</b></td><td><span class="badge {i.up ? 'b-ok' : 'b-mute'}">{i.up ? 'UP' : 'DOWN'}</span></td><td class="mono">{i.ip}</td><td class="mono dim">{i.mac}</td>
          <td class="mono r">{fmtRate(i.rx_bps)}</td><td class="mono r">{fmtRate(i.tx_bps)}</td><td class="mono r">{fmtBytes(i.rx_total)}</td><td class="mono r">{fmtBytes(i.tx_total)}</td></tr>
      {:else}
        <tr><td colspan="8" class="dim">{t('card.nodata')}</td></tr>
      {/each}
    </tbody>
  </table>
</section>

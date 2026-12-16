<script lang="ts">
  import { visibleInterval } from '../live';
  import { onMount } from 'svelte';
  import { at, serverApi, type History, type MetricKey, type Period, type ServerDetail } from '../api';
  import Icon from '../Icon.svelte';
  import { i18n, t } from '../i18n.svelte';
  import { startDownload } from '../files-clip.svelte';
  import Fold from '../settings/Fold.svelte';
  import { fmtRate } from '../status';
  import { niceTop } from './metrics-scale';
  import { showToast } from '../toast';

  let { s }: { s: ServerDetail } = $props();

  const PERIODS: Period[] = ['1h', '24h', '7d', '30d', '90d', '180d', '360d'];
  let period = $state<Period>('24h');
  let h = $state<History | null>(null);
  let failed = $state(false);
  let evOpen = $state(false);
  let polOpen = $state(false);

  async function load(): Promise<void> {
    try {
      h = await serverApi.history(s.id, period);
      failed = false;
    } catch {
      failed = true;
    }
  }
  $effect(() => {
    void period;
    void load();
  });
  onMount(() => {
    const i = visibleInterval(() => void load(), 30_000);
    return () => clearInterval(i);
  });

  async function exportCsv(): Promise<void> {
    try {
      await startDownload(at(`api/servers/${encodeURIComponent(s.id)}/metrics.csv?period=${period}`), `${s.name}-${period}.csv`);
    } catch {
      showToast(t('common.genericError'));
    }
  }

  const fmtStatKey = (key: MetricKey, v: number): string => (key === 'rx' || key === 'tx' ? fmtRate(v) : `${Math.round(v)}%`);
  /** The marks of the events on a chart: where in the period (0..1) and of what kind. */
  const marks = $derived(h ? h.events.map((e) => ({ x: (e.ts - h!.from) / Math.max(1, h!.to - h!.from), kind: e.kind })).filter((m) => m.x >= 0 && m.x <= 1) : []);
  const evTime = (ts: number): string => new Date(ts * 1000).toLocaleString(i18n.locale);
  const stepText = (sec: number): string => (sec < 60 ? t('st.upd.dur.s', { n: sec }) : sec < 3600 ? `${sec / 60} ${t('unit.min')}` : `${sec / 3600} ${t('unit.h')}`);
  /** What the server keeps decides the periods; an older server says nothing and keeps the usual ones. */
  const kept = $derived(h?.periods ?? [
    { id: '1h' as Period, step: 5 }, { id: '24h' as Period, step: 60 }, { id: '7d' as Period, step: 60 }, { id: '30d' as Period, step: 300 },
    { id: '90d' as Period, step: 300 }, { id: '180d' as Period, step: 900 }, { id: '360d' as Period, step: 3600 },
  ]);
  const shown = $derived(PERIODS.filter((p) => kept.some((k) => k.id === p)));
  const policy = $derived([...new Set(kept.map((k) => k.step))].map((step) => ({ step, periods: kept.filter((k) => k.step === step).map((k) => k.id) })));
  $effect(() => {
    if (shown.length > 0 && !shown.includes(period)) period = shown[shown.length - 1];
  });

  const CHARTS: { key: MetricKey; title: string; pct: boolean }[] = [
    { key: 'cpu', title: 'CPU', pct: true },
    { key: 'mem', title: 'RAM', pct: true },
    { key: 'disk', title: t('card.disk'), pct: true },
    { key: 'rx', title: t('srv.chart.net'), pct: false },
  ];

  /** The top of the scale of a chart: 100 for the percents, for the network a round number (1, 2, 5 times a power of ten) above the highest value. */
  function topOf(key: MetricKey, pct: boolean): number {
    if (pct) return 100;
    const a = h?.points ?? [];
    const top = Math.max(1, ...a.map((p) => p.rx_avg), ...a.map((p) => p.tx_avg));
    return niceTop(top);
  }
  /** The points of a chart on the scale `max` (0 is the bottom, `max` the top); the net chart draws the sent line on the scale of the received one. */
  function pts(key: MetricKey, max: number): { line: string; area: string } {
    const a = h?.points ?? [];
    if (a.length === 0) return { line: '', area: '' };
    const get = (p: (typeof a)[number]): number => p[`${key}_avg` as 'cpu_avg'];
    const w = 640, ht = 100;
    const step = a.length > 1 ? w / (a.length - 1) : w;
    const line = 'M' + a.map((p, i) => `${(i * step).toFixed(1)},${(ht - Math.min(1, Math.max(0, get(p) / max)) * ht).toFixed(1)}`).join(' L');
    return { line, area: `${line} L${w},${ht} L0,${ht}Z` };
  }
  /** The marks of the vertical scale: where (from the bottom, 0..1) and what is written. */
  function yMarks(key: MetricKey, pct: boolean, max: number): { f: number; text: string }[] {
    const fr = pct ? [0, 0.25, 0.5, 0.75, 1] : [0, 0.5, 1];
    return fr.map((f) => ({ f, text: pct ? `${Math.round(f * 100)}%` : f === 0 ? '0' : fmtRate(max * f) }));
  }
  const fmt = (key: MetricKey, v: number | undefined): string => (v === undefined ? '—' : key === 'rx' || key === 'tx' ? fmtRate(v) : `${Math.round(v)}%`);

  // the pointer over a chart: the marker and the tooltip; with "sync" every chart follows the pointer
  let sync = $state(true);
  let hov = $state<{ key: MetricKey; frac: number } | null>(null);
  function move(e: PointerEvent, key: MetricKey): void {
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    hov = { key, frac: Math.min(1, Math.max(0, (e.clientX - r.left) / r.width)) };
  }
  const idxOf = (frac: number): number => (h && h.points.length > 0 ? Math.round(frac * (h.points.length - 1)) : -1);
  function tip(key: MetricKey): { frac: number; time: string; avg: string; max: string } | null {
    if (!h || !hov || (!sync && hov.key !== key)) return null;
    const i = idxOf(hov.frac);
    const p = h.points[i];
    if (!p) return null;
    const d = new Date(p.ts * 1000);
    const time = period === '1h' || period === '24h' ? d.toTimeString().slice(0, 8) : d.toLocaleString(undefined, { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
    return { frac: h.points.length > 1 ? i / (h.points.length - 1) : 0, time, avg: fmt(key, p[`${key}_avg` as 'cpu_avg']), max: fmt(key, p[`${key}_max` as 'cpu_max']) };
  }
  const ticks = $derived.by(() => {
    if (!h) return [];
    const n = 4;
    return Array.from({ length: n }, (_, i) => {
      const ts = (h!.from + ((h!.to - h!.from) * i) / (n - 1)) * 1000;
      const d = new Date(ts);
      return period === '1h' || period === '24h' ? d.toTimeString().slice(0, 5) : d.toLocaleDateString(undefined, { day: '2-digit', month: '2-digit' });
    });
  });
</script>

<div class="sp-tools">
  <div class="seg sm">{#each shown as p (p)}<button type="button" class:on={period === p} aria-pressed={period === p} onclick={() => (period = p)}>{t(`srv.period.${p}`)}</button>{/each}</div>
  <label class="ck"><input type="checkbox" bind:checked={sync} />{t('sp.metrics.sync')}</label>
  <span class="dim">{t('sp.metrics.hint')}</span>
  <span class="grow"></span>
  {#if h}<span class="dim">{t('srv.metrics.precision', { step: stepText(h.step_seconds) })}</span>{/if}
  <button class="btn flat sm" type="button" onclick={() => void exportCsv()}><Icon name="download" size={14} />{t('srv.metrics.csv')}</button>
</div>

{#if failed && !h}
  <p class="dim">{t('sp.err.load')}</p>
{:else}
  <div class="charts">
    {#each CHARTS as c (c.key)}
      {@const top = topOf(c.key, c.pct)}
      {@const p = pts(c.key, top)}
      {@const tp = tip(c.key)}
      <section class="panel">
        <div class="ch-h"><h4>{c.title}{#if c.key === 'rx'} <span class="dim">↓ {t('srv.chart.rx')} · <i class="tx-key">↑ {t('srv.chart.tx')}</i></span>{/if}</h4><b class="mono">{fmt(c.key, h?.stats[c.key]?.avg)} <span class="dim">{t('srv.stat.avg')}</span> · {fmt(c.key, h?.stats[c.key]?.max)} <span class="dim">{t('srv.stat.peak')}</span></b></div>
        <div class="mt-body">
        <div class="mt-y mono" aria-hidden="true">{#each yMarks(c.key, c.pct, top) as m (m.f)}<span style="bottom:{m.f * 100}%">{m.text}</span>{/each}</div>
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="ch-wrap" onpointermove={(e) => move(e, c.key)} onpointerleave={() => (hov = null)}>
        <svg class="chart" viewBox="0 0 640 100" preserveAspectRatio="none" aria-hidden="true">
          {#each yMarks(c.key, c.pct, top) as m (m.f)}<line class="gl" x1="0" x2="640" y1={100 - m.f * 100} y2={100 - m.f * 100} vector-effect="non-scaling-stroke" />{/each}
          {#if p.line}<path class="sa" d={p.area} /><path class="sl" d={p.line} vector-effect="non-scaling-stroke" />{/if}
          {#if c.key === 'rx'}{@const q = pts('tx', top)}{#if q.line}<path class="sl tx" d={q.line} vector-effect="non-scaling-stroke" />{/if}{/if}
          {#each marks as mk, i (i)}<line class="evm" class:rb={mk.kind === 'reboot'} x1={mk.x * 640} x2={mk.x * 640} y1="0" y2="100" vector-effect="non-scaling-stroke" />{/each}
        </svg>
        {#if tp}
          <i class="ch-cur" style="left:{tp.frac * 100}%"></i>
          <div class="ch-tip" style="{tp.frac > 0.6 ? `right:${(1 - tp.frac) * 100}%;margin-right:8px` : `left:${tp.frac * 100}%;margin-left:8px`}"><small>{tp.time}</small><span>{tp.avg} <small>avg</small> · {tp.max} <small>max</small></span></div>
        {/if}
        </div>
        </div>
        <div class="ch-x mt-x mono dim">{#each ticks as tk, i (i)}<span>{tk}</span>{/each}</div>
        {#if h}
          {@const st = h.stats[c.key]}
          {#if st}<p class="stats">{#if c.key === 'rx'}<span class="dim">↓ {t('srv.chart.rx')}</span>{/if}<span>{t('srv.stat.min')} <b>{fmtStatKey(c.key, st.min)}</b></span><span>{t('srv.stat.avg')} <b>{fmtStatKey(c.key, st.avg)}</b></span><span>{t('srv.stat.p95')} <b>{fmtStatKey(c.key, st.p95)}</b></span><span>{t('srv.stat.peak')} <b>{fmtStatKey(c.key, st.max)}</b></span></p>{/if}
          {#if c.key === 'rx' && h.stats.tx}<p class="stats"><span class="dim">↑ {t('srv.chart.tx')}</span><span>{t('srv.stat.min')} <b>{fmtStatKey('tx', h.stats.tx.min)}</b></span><span>{t('srv.stat.avg')} <b>{fmtStatKey('tx', h.stats.tx.avg)}</b></span><span>{t('srv.stat.p95')} <b>{fmtStatKey('tx', h.stats.tx.p95)}</b></span><span>{t('srv.stat.peak')} <b>{fmtStatKey('tx', h.stats.tx.max)}</b></span></p>{/if}
        {/if}
      </section>
    {/each}
  </div>
{/if}

{#if h}
  <div class="extras">
    <Fold title={t('srv.events.title')} meta={h.events.length > 0 ? String(h.events.length) : ''} bind:open={evOpen}>
      {#if h.events.length === 0}<p class="dim">{t('srv.events.none')}</p>
      {:else}
        <ul class="evlist">{#each h.events as ev, i (i)}<li><time class="mono">{evTime(ev.ts)}</time><span class="badge {ev.kind === 'reboot' ? 'b-crit' : ev.kind === 'service_failed' ? 'b-warn' : 'b-mute'}">{t(`srv.event.${ev.kind}`)}</span><span class="dim">{ev.message}</span></li>{/each}</ul>
      {/if}
      <p class="dim">{t('srv.events.legend')}</p>
    </Fold>
    <Fold title={t('srv.policy.title')} bind:open={polOpen}>
      <table class="tbl compact"><thead><tr><th>{t('srv.policy.period')}</th><th>{t('srv.policy.precision')}</th></tr></thead>
        <tbody>{#each policy as row (row.step)}<tr><td>{row.periods.map((p) => t(`srv.period.${p}`)).join(', ')}</td><td>{stepText(row.step)}</td></tr>{/each}</tbody></table>
      <p class="dim">{t('srv.policy.note')}</p>
    </Fold>
  </div>
{/if}

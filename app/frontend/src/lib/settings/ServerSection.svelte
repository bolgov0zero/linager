<script lang="ts">
  import SetHead from './SetHead.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetBar from './SetBar.svelte';
  import Stepper from './Stepper.svelte';
  import { onMount } from 'svelte';
  import { api, ApiError, type Health, type HealthThresholds } from '../api';
  import { isUnauthorized } from '../errors';
  import Icon from '../Icon.svelte';
  import { i18n, t } from '../i18n.svelte';
  import { fmtBytes, fmtUptime } from '../status';
  import Switch from '../Switch.svelte';
  import { showToast } from '../toast';
  import { chartPath, issueText, poolShort, stats, threshold, ticks } from './health-util';

  let { onauthlost }: { onauthlost: () => void } = $props();

  let h = $state<Health | null>(null);
  let period = $state<'1h' | '24h'>('1h');
  let error = $state('');
  let busy = $state(false);
  let sync = $state(true);
  let hov = $state<{ key: string; frac: number } | null>(null);
  // the limits as they are typed; null while nothing was changed
  let draft = $state<Record<'disk_free' | 'memory' | 'cpu' | 'cpu_minutes' | 'pool_waits', string> | null>(null);

  const units = $derived({ d: t('unit.d'), h: t('unit.h'), min: t('unit.min') });
  const num = (v: number, digits = 0): string => v.toLocaleString(i18n.locale, { maximumFractionDigits: digits });
  const clock = (sec: number): string => new Date(sec * 1000).toLocaleTimeString(i18n.locale);

  function fail(e: unknown): void {
    if (isUnauthorized(e)) return onauthlost();
    error = e instanceof ApiError && e.code ? e.code : t('common.genericError');
  }

  let seq = 0;
  async function load(): Promise<void> {
    const my = ++seq;
    try {
      const next = await api.serverHealth(period);
      if (my !== seq) return;
      h = next;
      error = '';
    } catch (e) {
      if (my === seq) fail(e);
    }
  }
  onMount(() => {
    const timer = setInterval(() => void load(), 30_000);
    return () => clearInterval(timer);
  });
  $effect(() => {
    void period; // another period is asked at once
    void load();
  });

  const level = (v: number, warn: number, crit: number): '' | 'lv-warn' | 'lv-crit' => (v >= crit ? 'lv-crit' : v >= warn ? 'lv-warn' : '');
  const tone = (l: string): string => (l === 'lv-crit' ? 'var(--crit)' : l === 'lv-warn' ? 'var(--warn)' : 'var(--accent)');
  const cpuLevel = $derived(h ? level(h.host.cpu, h.thresholds.cpu, 101) : '');
  const memLevel = $derived(h ? level(h.host.mem_pct, h.thresholds.memory, 95) : '');
  const freePct = (d: { free: number; total: number }): number => (d.total ? (d.free / d.total) * 100 : 100);
  const diskLevel = (d: { free: number; total: number }): '' | 'lv-warn' | 'lv-crit' => (!h ? '' : freePct(d) < 5 ? 'lv-crit' : freePct(d) < h.thresholds.disk_free ? 'lv-warn' : '');
  const dbDisk = $derived(h?.disks?.find((d) => d.key === 'database') ?? null);

  type Chart = { key: string; title: string; avg: number[]; max: number[]; top: number; fmt: (v: number) => string; limit: number; low?: boolean; tone: string };
  const charts = $derived.by((): Chart[] => {
    if (!h) return [];
    const pct = (v: number): string => `${num(v)}%`;
    const out: Chart[] = [
      { key: 'cpu', title: t('health.cpu'), avg: h.history.cpu, max: h.history.cpu_max, top: 100, fmt: pct, limit: h.thresholds.cpu, tone: tone(cpuLevel) },
      { key: 'mem', title: t('health.memory'), avg: h.history.mem, max: h.history.mem_max, top: 100, fmt: pct, limit: h.thresholds.memory, tone: tone(memLevel) },
      { key: 'conn', title: t('health.chart.conn', { n: h.database.max_connections }), avg: h.history.conn, max: h.history.conn_max, top: Math.max(20, ...h.history.conn_max.map((v) => v * 1.3)), fmt: (v) => num(v), limit: 0, tone: 'var(--accent)' },
    ];
    if (dbDisk) out.push({ key: 'disk', title: t('health.chart.disk'), avg: h.history.disk, max: h.history.disk, top: 100, fmt: (v) => `${num(v, 1)}%`, limit: h.thresholds.disk_free, low: true, tone: tone(diskLevel(dbDisk)) });
    return out;
  });

  function move(e: PointerEvent, key: string): void {
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    hov = { key, frac: Math.min(1, Math.max(0, (e.clientX - r.left) / r.width)) };
  }
  function tip(c: Chart): { frac: number; time: string; avg: string; peak: string } | null {
    if (!h || !hov || (!sync && hov.key !== c.key) || c.avg.length < 2) return null;
    const i = Math.round(hov.frac * (c.avg.length - 1));
    const ts = h.history.ts[i];
    if (ts === undefined) return null;
    return { frac: i / (c.avg.length - 1), time: period === '1h' ? clock(ts) : clock(ts).slice(0, 5), avg: c.fmt(c.avg[i]), peak: c.fmt(c.max[i]) };
  }

  // ---- the database ----
  const parts = $derived.by(() => {
    if (!h) return [];
    const other = Math.max(0, h.database.size - h.database.metrics - h.database.audit);
    return [
      { name: t('health.db.metrics'), size: h.database.metrics, color: 'var(--accent)' },
      { name: t('health.db.audit'), size: h.database.audit, color: 'color-mix(in srgb,var(--accent) 45%,transparent)' },
      { name: t('health.db.other'), size: other, color: 'var(--off)' },
    ];
  });
  const growth = (g: number | null): string => (g === null ? t('health.db.growUnknown') : t('health.db.grow', { size: `${g >= 0 ? '+' : '−'}${fmtBytes(Math.abs(g))}` }));

  const facts = $derived.by((): { name: string; value: string; hot?: boolean }[] => {
    if (!h) return [];
    return [
      { name: t('health.proc.version'), value: h.process.version },
      { name: t('health.proc.uptime'), value: fmtUptime(h.process.uptime, units) },
      { name: t('health.proc.cpu'), value: `${num(h.process.cpu, 1)}%` },
      { name: t('health.proc.rss'), value: fmtBytes(h.process.rss) },
      { name: t('health.proc.goroutines'), value: num(h.process.goroutines) },
      { name: t('health.proc.files'), value: t('health.of', { n: num(h.process.files), max: num(h.process.files_max) }) },
      { name: t('health.proc.agents'), value: t('health.of', { n: h.agents.online, max: h.agents.total }) },
      { name: t('health.proc.windows'), value: num(h.windows) },
      { name: t('health.proc.longest'), value: t('health.seconds', { n: num(h.database.longest_query, 1) }), hot: h.database.longest_query > 30 },
      { name: t('health.proc.writing'), value: t(h.database.writing ? 'health.writing.on' : 'health.writing.off'), hot: !h.database.writing },
    ];
  });

  // ---- the limits ----
  const LIMITS = [
    { key: 'disk_free', unit: '%' },
    { key: 'memory', unit: '%' },
    { key: 'cpu', unit: '%' },
    { key: 'cpu_minutes', unit: 'min' },
    { key: 'pool_waits', unit: 'times' },
  ] as const;
  const RANGE: Record<(typeof LIMITS)[number]['key'], [number, number]> = { disk_free: [1, 50], memory: [50, 99], cpu: [50, 99], cpu_minutes: [1, 60], pool_waits: [1, 100] };
  const typed = (key: (typeof LIMITS)[number]['key']): string => draft?.[key] ?? String(h?.thresholds[key] ?? '');
  function type(key: (typeof LIMITS)[number]['key'], v: string): void {
    if (!h) return;
    draft ??= { disk_free: String(h.thresholds.disk_free), memory: String(h.thresholds.memory), cpu: String(h.thresholds.cpu), cpu_minutes: String(h.thresholds.cpu_minutes), pool_waits: String(h.thresholds.pool_waits) };
    draft[key] = v;
  }
  async function put(v: HealthThresholds): Promise<void> {
    busy = true;
    try {
      await api.setHealthThresholds(v);
      draft = null;
      showToast(t('health.limits.saved'));
      await load();
    } catch (e) {
      fail(e);
    } finally {
      busy = false;
    }
  }
  function saveLimits(): void {
    if (!h || !draft) return;
    void put({ ...h.thresholds, disk_free: Number(draft.disk_free), memory: Number(draft.memory), cpu: Number(draft.cpu), cpu_minutes: Number(draft.cpu_minutes), pool_waits: Number(draft.pool_waits) });
  }
  const flip = (key: 'problems' | 'audit'): void => {
    if (h) void put({ ...h.thresholds, [key]: !h.thresholds[key] });
  };
</script>

{#snippet spark(pts: number[], color: string)}
  {@const p = chartPath(pts, 100)}
  {#if p.line}<svg class="mc-spk" viewBox="0 0 640 150" preserveAspectRatio="none" style="--sc:{color}" aria-hidden="true"><path class="sa" d={p.area} /><path class="sl" d={p.line} vector-effect="non-scaling-stroke" /></svg>{/if}
{/snippet}

<div class="set-sec hl">
  <SetHead title={t('st.settings.section.server')} lead={t('st.settings.lead.server')}>
    {#if h}<span class="badge {h.level === 'ok' ? 'b-ok' : h.level === 'warn' ? 'b-warn' : 'b-crit'}">{t(`health.level.${h.level}`)}</span><span class="hl-upd"><span class="dot {h.level === 'ok' ? '' : h.level}"></span>{t('health.updated', { time: clock(h.updated) })}</span>{/if}
  </SetHead>
  {#if error}<div class="err" role="alert">{error}</div>{/if}
  {#if !h}
    {#if !error}<p class="dim">{t('dash.loading')}</p>{/if}
  {:else}
    {#if h.issues.length}
      <div class="hl-issues" class:crit={h.level === 'crit'}>
        {#each h.issues as i, n (n)}
          {@const text = issueText(i, t)}
          <div class="hl-issue {i.level}"><Icon name={i.level === 'crit' ? 'triangle-alert' : 'circle-alert'} size={15} /><b>{text.title}</b><span>{text.detail}</span></div>
        {/each}
      </div>
    {/if}

    <div class="hl-tiles">
      <div class="mc {cpuLevel}">
        {@render spark(h.history.cpu, tone(cpuLevel))}
        <div class="mc-h">{t('health.cpu')}</div><div class="mc-v">{num(h.host.cpu)}%</div><div class="mc-s">{t('health.cpu.sub', { load: num(h.host.load1, 2), cores: h.host.cores })}</div>
      </div>
      <div class="mc {memLevel}">
        {@render spark(h.history.mem, tone(memLevel))}
        <div class="mc-h">{t('health.memory')}</div><div class="mc-v">{num(h.host.mem_pct)}%</div><div class="mc-s">{t('health.of', { n: fmtBytes(h.host.mem_used), max: fmtBytes(h.host.mem_total) })}</div>
      </div>
      <div class="mc {dbDisk ? diskLevel(dbDisk) : ''}">
        <div class="mc-h">{t('health.disk.database')}</div><div class="mc-v">{dbDisk ? fmtBytes(dbDisk.free) : '—'}</div>
        <div class="mc-s">{dbDisk ? t('health.disk.free', { n: num(freePct(dbDisk)), total: fmtBytes(dbDisk.total) }) : t('health.disk.unknown')}</div>
      </div>
      <div class="mc">
        <div class="mc-h">{t('health.database')}</div><div class="mc-v">{fmtBytes(h.database.size)}</div><div class="mc-s">{growth(h.database.grow_day)}</div>
      </div>
    </div>

    <div class="sp-tools">
      <div class="seg sm">
        <button type="button" class:on={period === '1h'} aria-pressed={period === '1h'} onclick={() => (period = '1h')}>{t('health.period.1h')}</button>
        <button type="button" class:on={period === '24h'} aria-pressed={period === '24h'} onclick={() => (period = '24h')}>{t('health.period.24h')}</button>
      </div>
      <label class="ck"><input type="checkbox" bind:checked={sync} />{t('sp.metrics.sync')}</label>
      <span class="grow"></span>
      <span class="dim">{t(period === '1h' ? 'health.precision.1h' : 'health.precision.24h')}</span>
    </div>

    <div class="charts">
      {#each charts as c (c.key)}
        {@const path = chartPath(c.avg, c.top)}
        {@const st = stats(c.avg, c.max)}
        {@const tp = tip(c)}
        <section class="panel" style="--sc:{c.tone}">
          <div class="ch-h"><h4>{c.title}</h4>{#if st}<b class="mono">{c.fmt(st.avg)} <span class="dim">{t('srv.stat.avg')}</span></b>{/if}</div>
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div class="ch-wrap" onpointermove={(e) => move(e, c.key)} onpointerleave={() => (hov = null)}>
            <svg class="chart" viewBox="0 0 640 150" preserveAspectRatio="none" aria-hidden="true">
              {#each [0.25, 0.5, 0.75] as k (k)}<line class="gl" x1="0" x2="640" y1={150 * k} y2={150 * k} vector-effect="non-scaling-stroke" />{/each}
              {#if c.limit}<line class="hl-limit" x1="0" x2="640" y1={threshold(c.limit, c.top)} y2={threshold(c.limit, c.top)} vector-effect="non-scaling-stroke" />{/if}
              {#if path.line}<path class="sa" d={path.area} /><path class="sl" d={path.line} vector-effect="non-scaling-stroke" />{/if}
            </svg>
            {#if tp}
              <i class="ch-cur" style="left:{tp.frac * 100}%"></i>
              <div class="ch-tip" style={tp.frac > 0.6 ? `right:${(1 - tp.frac) * 100}%;margin-right:8px` : `left:${tp.frac * 100}%;margin-left:8px`}><small>{tp.time}</small><span>{tp.avg} <small>avg</small> · {tp.peak} <small>max</small></span></div>
            {/if}
          </div>
          <div class="ch-x mono dim">{#each ticks(h.history) as tk, i (i)}<span>{tk}</span>{/each}</div>
          {#if st}
            <p class="stats">
              <span>{t('srv.stat.min')} <b>{c.fmt(st.min)}</b></span><span>{t('srv.stat.p95')} <b>{c.fmt(st.p95)}</b></span><span>{t('srv.stat.peak')} <b>{c.fmt(st.peak)}</b></span>
              {#if c.limit}<span class="hl-lim">{t('health.threshold')} <b>{c.low ? '<' : '>'} {c.limit}%</b></span>{/if}
            </p>
          {:else}<p class="stats"><span>{t('health.collecting')}</span></p>{/if}
        </section>
      {/each}
    </div>

    {#if h.disks?.length}
      <section class="panel">
        <h4>{t('health.disks')}</h4>
        <div class="hl-disks">
          {#each h.disks as d (d.key)}
            {@const used = 100 - freePct(d)}
            <div class="hl-disk {diskLevel(d)}">
              <div class="t"><b>{t(`health.disk.${d.key}`)}</b><span>{num(used)}%</span></div>
              <div class="p" title={d.path}>{d.path}</div>
              <span class="bar {diskLevel(d) || 'lv-ok'}"><i style="width:{used}%"></i></span>
              <div class="f"><span>{t('health.disk.used', { size: fmtBytes(d.total - d.free) })}</span><b>{t('health.disk.left', { size: fmtBytes(d.free) })}</b></div>
            </div>
          {/each}
        </div>
      </section>
    {/if}

    <div class="hl-pair">
      <section class="panel">
        <h4>{t('health.database')} <small>PostgreSQL {h.database.version}</small></h4>
        <div class="hl-big"><b>{fmtBytes(h.database.size)}</b><span>{growth(h.database.grow_day)}</span></div>
        <div class="hl-comp">{#each parts as p (p.name)}<i style="width:{h.database.size ? (p.size / h.database.size) * 100 : 0}%;background:{p.color}"></i>{/each}</div>
        <ul class="hl-leg">
          {#each parts as p (p.name)}<li><i style="background:{p.color}"></i><span>{p.name}</span><span>{fmtBytes(p.size)}</span><span>{h.database.size ? num((p.size / h.database.size) * 100) : 0}%</span></li>{/each}
        </ul>
        <div class="hl-sub"><span>{t('health.connections')}</span><b>{t('health.of', { n: h.database.connections, max: h.database.max_connections })}</b></div>
        <div class="hl-pools">
          {#each h.pools as p (p.name)}
            <div class="hl-pool">
              <div class="nm"><b>{p.name}</b><small>{t(`health.pool.${poolShort(p.name)}`)}</small></div>
              <span class="bar {p.used >= p.max ? 'lv-warn' : 'lv-ok'}"><i style="width:{p.max ? (p.used / p.max) * 100 : 0}%"></i></span>
              <span class="n">{t('health.of', { n: p.used, max: p.max })}</span>
              <span class="w">{#if p.waits_day > 0}<span class="badge {p.waits_hour > h.thresholds.pool_waits ? 'b-warn' : 'b-mute'}" title={t('health.pool.waitsHint')}>{t('health.pool.waits', { n: p.waits_day })}</span>{:else}<span class="dim">{t('health.pool.noWaits')}</span>{/if}</span>
            </div>
          {/each}
        </div>
      </section>
      <section class="panel">
        <h4>{t('health.process')} <small class="mono">linager</small></h4>
        <div class="hl-facts">{#each facts as f (f.name)}<div class:hot={f.hot}><small>{f.name}</small><b>{f.value}</b></div>{/each}</div>
      </section>
    </div>


    <SetGroup title={t('health.limits')}>
      {#each LIMITS as l (l.key)}
        <div class="cfg-row">
          <span class="cfg-name"><b>{t(`health.limit.${l.key}`)}</b><small>{t(`health.limit.${l.key}.hint`)}</small></span>
          <Stepper value={Number(typed(l.key)) || RANGE[l.key][0]} min={RANGE[l.key][0]} max={RANGE[l.key][1]} unit={l.unit === '%' ? '%' : t(`health.unit.${l.unit}`)} label={t(`health.limit.${l.key}`)} onchange={(v) => type(l.key, String(v))} />
        </div>
      {/each}
      <div class="cfg-row"><span class="cfg-name"><b>{t('health.limit.problems')}</b><small>{t('health.limit.problems.hint')}</small></span><Switch checked={h.thresholds.problems} label={t('health.limit.problems')} disabled={busy} onflip={() => flip('problems')} /></div>
      <div class="cfg-row"><span class="cfg-name"><b>{t('health.limit.audit')}</b><small>{t('health.limit.audit.hint')}</small></span><Switch checked={h.thresholds.audit} label={t('health.limit.audit')} disabled={busy} onflip={() => flip('audit')} /></div>
      <div class="cfg-foot"><small>{t('health.history.note')}</small></div>
    </SetGroup>
    {#if draft}
      <SetBar>
        {t('health.bar')}
        {#snippet actions()}
          <button class="btn" type="button" onclick={() => (draft = null)}>{t('common.cancel')}</button>
          <button class="btn primary" type="button" disabled={busy} onclick={saveLimits}>{t('common.save')}</button>
        {/snippet}
      </SetBar>
    {/if}
  {/if}
</div>

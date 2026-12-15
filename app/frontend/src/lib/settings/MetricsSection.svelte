<script lang="ts">
  import SetHead from './SetHead.svelte';
  import SetGroup from './SetGroup.svelte';
  import SetBar from './SetBar.svelte';
  import Stepper from './Stepper.svelte';
  import { onMount } from 'svelte';
  import { api, ApiError, type MetricsState, type MetricsValues } from '../api';
  import { confirmAsk } from '../dialogs.svelte';
  import { isUnauthorized } from '../errors';
  import { i18n, t } from '../i18n.svelte';
  import { fmtBytes } from '../status';
  import Switch from '../Switch.svelte';
  import { showToast } from '../toast';
  import { daysOf, forecast, LAYERS, layerFor, PERIODS, presetOf, PRESETS, problems, RAW_DAYS, tierBytes, type Preset } from './metrics-util';

  let { onauthlost }: { onauthlost: () => void } = $props();

  let st = $state<MetricsState | null>(null);
  let draft = $state<string[]>(['', '', '', '']);
  let warn = $state('');
  let error = $state('');
  let busy = $state(false);

  const days = $derived(draft.map((v) => (/^\d+$/.test(v.trim()) ? Number(v) : NaN)));
  const saved = $derived(st ? daysOf(st) : []);
  const dirty = $derived(!!st && days.join() !== saved.join());
  const bad = $derived(st ? problems(days, st.limits) : []);
  const preset = $derived(presetOf(days));

  const tier = (id: string) => st?.tiers.find((x) => x.id === id);
  const now = $derived(st ? st.tiers.reduce((n, x) => n + x.bytes, 0) : 0);
  const then = $derived(st ? forecast(st.tiers, days) : 0);
  const grow = $derived(Math.max(0, then - now));
  const disk = $derived(st?.disk ?? null);
  const short = $derived(!!disk && grow > disk.avail * 0.85);
  const low = $derived(!!disk && !!st && disk.avail < (disk.total * st.warn_pct) / 100);
  const pct = (v: number): string => (disk ? `${Math.min(100, (v / disk.total) * 100)}%` : '0%');

  const when = (sec: number): string => new Date(sec * 1000).toLocaleString(i18n.locale, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
  const date = (sec: number): string => new Date(sec * 1000).toLocaleDateString(i18n.locale, { day: 'numeric', month: 'short', year: 'numeric' });
  const layerName = (tierId: string): string => t(`st.metrics.layer.${LAYERS.find((l) => l.tier === tierId)?.key ?? 'm1'}`);
  // an event older than a week is no news
  const dropped = $derived(st?.guard.last && Date.now() / 1000 - st.guard.last.at < 7 * 86400 ? st.guard.last : null);

  function fail(e: unknown): void {
    if (isUnauthorized(e)) return onauthlost();
    error = e instanceof ApiError && e.code ? e.code : t('common.genericError');
  }
  function fill(s: MetricsState): void {
    st = s;
    draft = daysOf(s).map(String);
    warn = String(s.warn_pct);
  }
  async function load(): Promise<void> {
    try {
      const s = await api.metricsSettings();
      if (!dirty) fill(s);
      else st = s; // keep what is being typed
      error = '';
    } catch (e) {
      fail(e);
    }
  }
  const values = (): MetricsValues => ({ m1: st!.m1, m5: st!.m5, m15: st!.m15, h1: st!.h1, warn_pct: st!.warn_pct, drop_oldest: st!.drop_oldest });

  async function put(v: MetricsValues, confirmed: boolean): Promise<boolean> {
    busy = true;
    error = '';
    try {
      fill(await api.setMetricsSettings({ ...v, confirm: confirmed }));
      showToast(t('st.metrics.saved'));
      return true;
    } catch (e) {
      fail(e);
      return false;
    } finally {
      busy = false;
    }
  }

  async function save(): Promise<void> {
    if (!st || busy || !dirty || bad.length > 0) return;
    const lost = LAYERS.map((l, i) => (days[i] < saved[i]
      ? t('st.metrics.lost.line', { layer: t(`st.metrics.layer.${l.key}`), n: days[i], size: fmtBytes(tierBytes(tier(l.tier), saved[i] - days[i])) })
      : '')).filter(Boolean);
    if (lost.length > 0) {
      const ok = await confirmAsk({ title: t('st.metrics.lost.title'), text: `${t('st.metrics.lost.text')}\n\n${lost.join('\n')}\n\n${t('st.metrics.lost.note')}`, ok: t('st.metrics.lost.ok'), danger: true });
      if (!ok) return;
    }
    const [m1, m5, m15, h1] = days;
    await put({ ...values(), m1, m5, m15, h1 }, lost.length > 0);
  }

  async function saveWarn(): Promise<void> {
    const n = Number(warn);
    if (!st || busy || n === st.warn_pct) return;
    if (!Number.isInteger(n) || n < 8 || n > 50) {
      error = t('st.metrics.warn.range');
      return;
    }
    const keep = [...draft];
    if (await put({ ...values(), warn_pct: n }, false)) draft = keep;
  }
  async function flipDrop(): Promise<void> {
    if (!st || busy) return;
    const keep = [...draft];
    if (await put({ ...values(), drop_oldest: !st.drop_oldest }, false)) draft = keep;
  }
  const usePreset = (p: Preset): void => void (draft = PRESETS[p].map(String));

  onMount(() => {
    void load();
    const timer = setInterval(() => void load(), 30_000);
    return () => clearInterval(timer);
  });
</script>

<div class="set-sec mx">
  <SetHead title={t('st.settings.section.metrics')} lead={t('st.settings.lead.metrics')} />
  {#if error}<div class="err" role="alert">{error}</div>{/if}

  {#if !st}
    {#if !error}<p class="dim">{t('dash.loading')}</p>{/if}
  {:else}
    <SetGroup title={t('st.metrics.disk')}>
      <div class="mx-body">
      <div class="mx-tri">
        <div class="mc"><div class="mc-h">{t('st.metrics.now')}</div><div class="mc-v">{fmtBytes(now)}</div><div class="mc-s">{t('st.metrics.now.note')}</div></div>
        <div class="mc"><div class="mc-h">{t('st.metrics.then')}</div><div class="mc-v">{bad.length > 0 ? '—' : fmtBytes(then)}</div><div class="mc-s">{t('st.metrics.then.note', { n: st.servers })}</div></div>
        <div class="mc"><div class="mc-h">{t('st.metrics.free')}</div><div class="mc-v">{disk ? fmtBytes(disk.avail) : '—'}</div><div class="mc-s">{disk ? t('st.metrics.free.of', { size: fmtBytes(disk.total) }) : ''}</div></div>
      </div>
      {#if disk}
        <div class="mx-disk">
          <div class="mx-track">
            <i class="k-other" style:width={pct(Math.max(0, disk.total - disk.avail - now))}></i>
            <i class="k-met" style:width={pct(now)}></i>
            <i class="k-grow" style:width={pct(Math.min(grow, disk.avail))}></i>
          </div>
          <div class="mx-keys"><span class="k-other">{t('st.metrics.key.other')}</span><span class="k-met">{t('st.metrics.key.metrics')}</span><span class="k-grow">{t('st.metrics.key.grow')}</span><span class="k-free">{t('st.metrics.key.free')}</span></div>
        </div>
      {:else}
        <p class="warnbox warn" role="status">{t('st.metrics.noDisk')}</p>
      {/if}
      {#if st.guard.paused_since > 0}
        <div class="err" role="alert">{t('st.metrics.paused', { time: when(st.guard.paused_since) })}</div>
      {:else if dropped}
        <p class="warnbox warn" role="status">{t('st.metrics.dropped', { time: when(dropped.at), what: dropped.dropped.map((d) => t('st.metrics.dropped.part', { layer: layerName(d.tier), date: date(d.until) })).join(', '), size: fmtBytes(dropped.bytes) })}</p>
      {/if}
      {#if short}
        <p class="warnbox warn" role="status">{t('st.metrics.short', { grow: fmtBytes(grow), free: fmtBytes(disk!.avail) })}</p>
      {:else if low}
        <p class="warnbox warn" role="status">{t('st.metrics.low', { n: st.warn_pct })}</p>
      {/if}
      </div>
    </SetGroup>

    <SetGroup title={t('st.metrics.retention')}>
      {#snippet act()}
        <div class="seg sm" role="group" aria-label={t('st.metrics.preset')}>
          {#each ['eco', 'std', 'max'] as const as p (p)}<button type="button" aria-pressed={preset === p} disabled={busy} onclick={() => usePreset(p)}>{t(`st.metrics.preset.${p}`)}</button>{/each}
          <button type="button" aria-pressed={preset === 'own'} disabled>{t('st.metrics.preset.own')}</button>
        </div>
      {/snippet}
      <div class="mx-layer">
        <span class="cfg-name"><b>{t('st.metrics.layer.raw')}</b><small>{t('st.metrics.hint.raw')}</small></span>
        <span class="mx-size">≈ {fmtBytes(tierBytes(tier('raw'), RAW_DAYS))}</span>
        <span class="mx-fixed">{t('st.metrics.fixed')}</span>
      </div>
      {#each LAYERS as l, i (l.key)}
        <label class="mx-layer">
          <span class="cfg-name"><b>{t(`st.metrics.layer.${l.key}`)}</b><small>{t(`st.metrics.hint.${l.key}`, { min: st.limits[l.tier].min, max: st.limits[l.tier].max })}</small></span>
          <span class="mx-size">≈ {fmtBytes(tierBytes(tier(l.tier), days[i] || 0))}</span>
          <Stepper value={days[i] || 0} min={st.limits[l.tier].min} max={st.limits[l.tier].max} unit={t('st.metrics.days')} label={t(`st.metrics.layer.${l.key}`)} disabled={busy} onchange={(v) => (draft[i] = String(v))} />
        </label>
      {/each}
      {#if bad.length > 0}
        <div class="err" role="alert">
          {#each bad as b (b.index)}
            <p>{b.kind === 'range'
              ? t('st.metrics.bad.range', { layer: t(`st.metrics.layer.${LAYERS[b.index].key}`), min: st.limits[LAYERS[b.index].tier].min, max: st.limits[LAYERS[b.index].tier].max })
              : t('st.metrics.bad.order', { layer: t(`st.metrics.layer.${LAYERS[b.index].key}`), other: t(`st.metrics.layer.${LAYERS[b.index - 1].key}`) })}</p>
          {/each}
        </div>
      {/if}
      <div class="cfg-foot">
        <small>{t('st.metrics.foot')}</small>
      </div>
    </SetGroup>

    <SetGroup title={t('st.metrics.charts')}>
      <table class="tbl compact">
        <thead><tr><th>{t('srv.policy.period')}</th><th>{t('st.metrics.point')}</th><th></th></tr></thead>
        <tbody>
          {#each PERIODS as p (p.id)}
            {@const layer = layerFor(p, days)}
            <tr class:mx-gone={layer === null}>
              <td>{t(`srv.period.${p.id}`)}</td>
              <td>{layer === null ? t('st.metrics.nodata') : t(`st.metrics.step.${layer < 0 ? 'raw' : LAYERS[layer].key}`)}</td>
              <td>{#if layer === null}{t('st.metrics.hidden')}{:else if layer > p.base}<span class="badge b-warn">{t('st.metrics.coarser')}</span>{/if}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </SetGroup>

    <SetGroup title={t('st.metrics.guard')}>
      <label class="cfg-row">
        <span class="cfg-name"><b>{t('st.metrics.warn')}</b><small>{t('st.metrics.warn.note')}</small></span>
        <Stepper value={Number(warn) || 15} min={8} max={50} unit="%" label={t('st.metrics.warn')} disabled={busy} onchange={(v) => { warn = String(v); void saveWarn(); }} />
      </label>
      <div class="cfg-row">
        <span class="cfg-name"><b>{t('st.metrics.drop')}</b><small>{t('st.metrics.drop.note')}</small></span>
        <Switch checked={st.drop_oldest} label={t('st.metrics.drop')} disabled={busy} onflip={() => void flipDrop()} />
      </div>
      <div class="cfg-foot"><small>{t('st.metrics.drop.foot')}</small></div>
    </SetGroup>
  {#if dirty}
    <SetBar>
      {t('st.metrics.bar')}
      {#snippet actions()}
        <button class="btn" type="button" disabled={busy} onclick={() => { if (st) fill(st); error = ''; }}>{t('common.cancel')}</button>
        <button class="btn primary" type="button" disabled={busy || bad.length > 0} onclick={() => void save()}>{t('common.save')}</button>
      {/snippet}
    </SetBar>
  {/if}
  {/if}
</div>

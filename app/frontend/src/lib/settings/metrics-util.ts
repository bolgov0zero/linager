// The sums of Settings, Metrics: what the retention takes on the disk and what the charts will show. The server does the
// same choice of a tier for a period (server/api_metrics.go, tierFor).
import type { MetricsLimit, MetricsTier, MetricsValues } from '../api';

export type LayerKey = 'm1' | 'm5' | 'm15' | 'h1';
export const LAYERS: { key: LayerKey; tier: '1m' | '5m' | '15m' | '1h' }[] = [
  { key: 'm1', tier: '1m' }, { key: 'm5', tier: '5m' }, { key: 'm15', tier: '15m' }, { key: 'h1', tier: '1h' },
];

export type Preset = 'eco' | 'std' | 'max';
export const PRESETS: Record<Preset, number[]> = { eco: [2, 14, 30, 90], std: [7, 90, 180, 360], max: [30, 180, 360, 1080] };

export const daysOf = (v: MetricsValues): number[] => LAYERS.map((l) => v[l.key]);
export const presetOf = (days: number[]): Preset | 'own' => (Object.keys(PRESETS) as Preset[]).find((p) => PRESETS[p].join() === days.join()) ?? 'own';

/** What a tier takes when it is full: the retention and, on average, half a partition more (whole partitions are dropped). */
export function tierBytes(tier: MetricsTier | undefined, days: number): number {
  return tier && days > 0 ? tier.bytes_per_day * (days + tier.partition_days / 2) : 0;
}

/** The raw tier is always one hour. */
export const RAW_DAYS = 1 / 24;

export function forecast(tiers: MetricsTier[], days: number[]): number {
  const by = (id: string): MetricsTier | undefined => tiers.find((t) => t.id === id);
  return LAYERS.reduce((n, l, i) => n + tierBytes(by(l.tier), days[i]), tierBytes(by('raw'), RAW_DAYS));
}

export interface Problem { index: number; kind: 'range' | 'order' }

export function problems(days: number[], limits: Record<string, MetricsLimit>): Problem[] {
  const out: Problem[] = [];
  days.forEach((d, index) => {
    const l = limits[LAYERS[index].tier];
    if (!Number.isInteger(d) || !l || d < l.min || d > l.max) out.push({ index, kind: 'range' });
    else if (index > 0 && d < days[index - 1]) out.push({ index, kind: 'order' });
  });
  return out;
}

/** The periods of the charts: the span in days and the layer each is usually read from (-1: the raw samples). */
export const PERIODS: { id: '1h' | '24h' | '7d' | '30d' | '90d' | '180d' | '360d'; days: number; base: number }[] = [
  { id: '1h', days: RAW_DAYS, base: -1 }, { id: '24h', days: 1, base: 0 }, { id: '7d', days: 7, base: 0 }, { id: '30d', days: 30, base: 1 },
  { id: '90d', days: 90, base: 1 }, { id: '180d', days: 180, base: 2 }, { id: '360d', days: 360, base: 3 },
];

/** The layer a period is read from (-1: raw), or null when no layer is kept long enough and the period is hidden. */
export function layerFor(period: (typeof PERIODS)[number], days: number[]): number | null {
  if (period.base < 0) return -1;
  for (let i = period.base; i < LAYERS.length; i++) if (days[i] >= period.days) return i;
  return null;
}

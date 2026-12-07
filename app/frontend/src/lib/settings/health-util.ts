import type { HealthHistory, HealthIssue } from '../api';

/** Translates a key with its values; the same shape as t() of i18n. */
export type Tr = (key: string, vars?: Record<string, string | number>) => string;

export const poolShort = (name: string): string => name.replace(/^linager-/, '');

/** The title and the small line of an issue of the Linager server. */
export function issueText(i: HealthIssue, t: Tr): { title: string; detail: string } {
  const value = Math.round(i.value);
  const limit = Math.round(i.limit);
  switch (i.key) {
    case 'disk':
      return { title: t('health.issue.disk', { what: t(`health.disk.${i.subject}`), n: value }), detail: t('health.issue.disk.limit', { n: limit }) };
    case 'memory':
      return { title: t('health.issue.memory', { n: value }), detail: t('health.issue.limit', { n: limit }) };
    case 'cpu':
      return { title: t('health.issue.cpu', { n: value }), detail: t('health.issue.limit', { n: limit }) };
    case 'pool':
      return { title: t('health.issue.pool', { pool: poolShort(i.subject ?? ''), n: value }), detail: t('health.issue.pool.limit', { n: limit }) };
    default:
      return { title: t('health.issue.paused'), detail: t('health.issue.paused.detail') };
  }
}

/** The points of a series scaled into a box, as a line and the area under it. */
export function chartPath(values: number[], max: number, width = 640, height = 150): { line: string; area: string } {
  if (values.length < 2) return { line: '', area: '' };
  const step = width / (values.length - 1);
  const line = 'M' + values.map((v, i) => `${(i * step).toFixed(1)},${(height - (Math.min(Math.max(v, 0), max) / max) * (height - 14) - 7).toFixed(1)}`).join(' L');
  return { line, area: `${line} L${width},${height} L0,${height}Z` };
}

export const threshold = (value: number, max: number, height = 150): number => height - (value / max) * (height - 14) - 7;

export interface SeriesStats { min: number; avg: number; p95: number; peak: number }

export function stats(avg: number[], max: number[]): SeriesStats | null {
  if (!avg.length) return null;
  const sorted = [...avg].sort((a, b) => a - b);
  return { min: sorted[0], avg: avg.reduce((a, b) => a + b, 0) / avg.length, p95: sorted[Math.floor((sorted.length - 1) * 0.95)], peak: Math.max(...max) };
}

/** Four labels of the time under a chart. */
export function ticks(h: HealthHistory): string[] {
  if (!h.ts.length) return [];
  const from = h.ts[0];
  const to = h.ts[h.ts.length - 1];
  return Array.from({ length: 4 }, (_, i) => new Date((from + ((to - from) * i) / 3) * 1000).toTimeString().slice(0, 5));
}

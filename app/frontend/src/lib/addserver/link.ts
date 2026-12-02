import { t } from '../i18n.svelte';

/** "5 h 12 min", "3 d 4 h", "7 min" for a number of seconds left (always at least a minute). */
export function fmtIn(seconds: number): string {
  const total = Math.max(Math.round(seconds / 60), 1);
  const d = Math.floor(total / 1440);
  const h = Math.floor((total % 1440) / 60);
  const m = total % 60;
  if (d > 0) return t('asv.link.dur.dh', { d, h });
  if (h > 0) return t('asv.link.dur.hm', { h, m });
  return t('asv.link.dur.m', { m });
}

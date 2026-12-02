/** The running clock of a link: "59:58", "5:11:59". Null from a day on, where the clock gives way to "3 d 4 h". */
export function fmtClock(seconds: number): string | null {
  const total = Math.max(Math.floor(seconds), 0);
  if (total >= 86400) return null;
  const h = Math.floor(total / 3600);
  const mm = Math.floor((total % 3600) / 60);
  const ss = String(total % 60).padStart(2, '0');
  return h > 0 ? `${h}:${String(mm).padStart(2, '0')}:${ss}` : `${mm}:${ss}`;
}

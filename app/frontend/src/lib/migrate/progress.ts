// The words and counts of the moves (apart from the windows, so that they can be tested without the interface).
import type { MigrationJob } from '../api';

export function moveCounts(list: readonly MigrationJob[]): { total: number; done: number; failed: number; waiting: number; active: number } {
  const live = list.filter((m) => m.state !== 'canceled');
  return {
    total: live.length,
    done: live.filter((m) => m.state === 'done').length,
    failed: live.filter((m) => m.state === 'failed').length,
    waiting: live.filter((m) => m.state === 'waiting' && !m.online).length,
    active: live.filter((m) => m.state !== 'done' && m.state !== 'failed').length,
  };
}

type Tr = (key: string, vars?: Record<string, string | number>) => string;

export function moveLabel(m: MigrationJob, t: Tr): string {
  if (m.state === 'waiting' && !m.online) return t('mig.state.offline');
  if (m.state === 'history') return t('mig.state.history', { n: m.progress });
  if (m.state === 'failed') return t(`mig.error.${['address', 'pin', 'refused', 'history', 'expired'].includes(m.error) ? m.error : 'internal'}`);
  return t(`mig.state.${m.state}`);
}

export function moveTone(m: MigrationJob): '' | 'ok' | 'warn' | 'crit' | 'run' {
  if (m.state === 'done') return 'ok';
  if (m.state === 'failed') return 'crit';
  if (m.state === 'canceled') return '';
  return m.state === 'waiting' && !m.online ? 'warn' : 'run';
}

/** The mark on the card of a device that is moving; null: nothing to say. */
export function moveChip(m: MigrationJob | undefined, t: Tr): { tone: 'info' | 'crit'; text: string; title: string } | null {
  if (!m || m.state === 'done' || m.state === 'canceled') return null;
  if (m.state === 'failed') return { tone: 'crit', text: t('mig.chip.failed'), title: moveLabel(m, t) };
  const text = m.state === 'history' ? t('mig.chip.history', { n: m.progress }) : t('mig.chip');
  return { tone: 'info', text, title: moveLabel(m, t) };
}

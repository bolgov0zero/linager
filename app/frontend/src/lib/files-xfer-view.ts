import type { XferJob } from './native';

/**
 * The transfers a window of files shows: those of its own machine only (the application runs the transfers of all the windows).
 * One that ended well or was stopped before the window was opened is old news and is not shown; a failed one stays until it is
 * removed, so that it is not missed. `since` is when the window was opened, seconds.
 */
export function jobsFor(jobs: readonly XferJob[], here: { id: string; server: string }, since: number): XferJob[] {
  return jobs.filter((j) => (j.ends ?? []).some((e) => e.id === here.id && (e.server ?? '') === here.server)
    && ((j.state !== 'done' && j.state !== 'cancelled') || (j.finished ?? 0) >= since));
}

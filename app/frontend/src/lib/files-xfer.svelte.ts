import { getCsrf } from './api';
import { native, type XferEndpoint, type XferJob } from './native';

// The transfers between the two panels of the file manager. The application moves the files (internal/xfer); this keeps what the
// page shows of the jobs: it asks for the list while a job is going, and tells whoever wants to know when a job is over.

export const xfer = $state<{ jobs: XferJob[] }>({ jobs: [] });

const FINAL = new Set(['done', 'failed', 'cancelled']);
export const isFinal = (j: XferJob): boolean => FINAL.has(j.state);

let timer: ReturnType<typeof setTimeout> | undefined;
let known = new Map<number, string>();
const listeners = new Set<(job: XferJob) => void>();

/** Calls back for every job that has just ended (to read the folders again). Returns the way to stop. */
export function onXferEnd(cb: (job: XferJob) => void): () => void {
  listeners.add(cb);
  return () => listeners.delete(cb);
}

async function poll(): Promise<void> {
  timer = undefined;
  try {
    const { jobs } = await native.xferList();
    for (const j of jobs) {
      const was = known.get(j.id);
      if (isFinal(j) && was !== undefined && !FINAL.has(was)) for (const cb of listeners) cb(j);
    }
    known = new Map(jobs.map((j) => [j.id, j.state]));
    xfer.jobs = jobs;
  } catch {
    // the application is going away: the list stays as it was
  }
  if (xfer.jobs.some((j) => !isFinal(j))) timer = setTimeout(() => void poll(), 600);
}

/** Starts to ask for the jobs (and goes on while one is not over). */
export function watchXfer(): void {
  if (timer === undefined) void poll();
}

export interface Move {
  from: XferEndpoint;
  fromDir: string;
  to: XferEndpoint;
  toDir: string;
  names: string[];
}

/** Starts a job; a name that is already at the destination is asked about while it goes. */
export async function startMove(m: Move): Promise<XferJob> {
  const job = await native.xferStart({ from: m.from, from_dir: m.fromDir, to: m.to, to_dir: m.toDir, names: m.names, csrf: m.from.csrf ?? m.to.csrf ?? getCsrf(), policy: 'ask' });
  known.set(job.id, job.state);
  watchXfer();
  return job;
}

export async function cancelJob(id: number): Promise<void> {
  await native.xferCancel(id).catch(() => undefined);
  watchXfer();
}

export async function answerJob(id: number, action: 'replace' | 'skip' | 'both', all: boolean): Promise<void> {
  await native.xferResolve(id, action, all).catch(() => undefined);
  watchXfer();
}

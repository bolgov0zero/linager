// A file dropped on the window of the Assistant: what is sent, in which order, and what the answers add up to.

import type { AssistDropAnswer, AssistDropDirs } from '../api';
import type { Dropped } from '../server/upload-tree';

/** The folders of the person at the computer; the computer finds the paths itself. */
export type DropFolderId = 'desk' | 'docs' | 'down';
export const DROP_FOLDERS: DropFolderId[] = ['desk', 'docs', 'down'];

export type { AssistDropAnswer as DropAnswer, AssistDropDirs as DropDirs };

/** One entry to send: a folder (made, nothing in it yet) or a file. */
export interface DropStep {
  /** Under the folder of the drop, with slashes: "photos/2026/a.jpg". */
  path: string;
  dir: boolean;
  file?: File;
  size: number;
}

/** Folders first, a parent before its children (so they exist and keep their names), then the files. */
export function dropSteps(d: Dropped): DropStep[] {
  const out: DropStep[] = d.dirs.map((path) => ({ path, dir: true, size: 0 }));
  for (const f of d.files) out.push({ path: f.path, dir: false, file: f.file, size: f.file.size });
  return out;
}

/** The mark of one drop: all its entries carry it, so the files of a folder that got another name go into that folder. */
export function newBatch(): string {
  const b = new Uint8Array(12);
  crypto.getRandomValues(b);
  return [...b].map((x) => x.toString(16).padStart(2, '0')).join('');
}

/** How much of the whole drop is sent, 0 to 1: by bytes, or by entries when there are no bytes (empty folders and files). */
export function dropFraction(steps: DropStep[], done: number, current: number): number {
  const total = steps.reduce((n, s) => n + s.size, 0);
  if (total === 0) return steps.length === 0 ? 1 : Math.min(1, done / steps.length);
  let sent = 0;
  for (let i = 0; i < done; i++) sent += steps[i].size;
  return Math.min(1, (sent + current * (steps[done]?.size ?? 0)) / total);
}

/** What the answers add up to: the entries at the top (a folder is one), and whether any got another name. */
export interface DropSummary {
  /** The names at the top, as the computer saved them. */
  names: string[];
  renamed: boolean;
  /** Where the only entry is; empty for several. */
  path: string;
  user: string;
}

export function summarize(answers: { a: AssistDropAnswer }[]): DropSummary {
  const seen = new Set<string>();
  const names: string[] = [];
  let renamed = false;
  let path = '';
  let user = '';
  for (const { a } of answers) {
    user = a.user || user;
    if (seen.has(a.name)) continue; // the files of a folder name it again
    seen.add(a.name);
    names.push(a.name);
    renamed ||= a.renamed;
    path = a.path;
  }
  return { names, renamed, path: names.length === 1 ? path : '', user };
}

/** What the user is told when the transfer failed: the key of the text for the status of the answer. */
export function dropErrorKey(status: number, code?: string): string {
  if (code === 'cancelled') return 'assist.drop.err.cancelled';
  if (status === 501) return 'assist.drop.err.oldAgent';
  if (status === 403) return 'assist.drop.err.forbidden';
  if (status === 413 || code === 'too_large') return 'assist.drop.err.tooLarge';
  if (status === 507) return 'assist.drop.err.noSpace';
  if (status === 503 || status === 0) return 'assist.drop.err.offline';
  if (code === 'permission denied') return 'assist.drop.err.denied';
  return 'assist.drop.err.failed';
}

/** The mark a terminal is opened with: the server and the agent know the terminal by it, and a drop names it. */
export function newTermMark(): string {
  const b = new Uint8Array(16);
  crypto.getRandomValues(b);
  return [...b].map((x) => x.toString(16).padStart(2, '0')).join('');
}

/** What the user is told when a drop on a terminal failed: as for the Assistant, with the texts that differ for a shell. */
export function termDropErrorKey(status: number, code?: string): string {
  if (status === 404) return 'term.drop.err.closed';
  if (code === 'permission denied') return 'term.drop.err.denied';
  const key = dropErrorKey(status, code);
  return key === 'assist.drop.err.failed' ? 'term.drop.err.failed' : key;
}

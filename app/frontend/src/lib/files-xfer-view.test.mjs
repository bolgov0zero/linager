// Run with: node --test src/lib/files-xfer-view.test.mjs
// The application runs the transfers of all the windows of files; a window shows those of its own machine and no old news.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { jobsFor } from './files-xfer-view.ts';

const job = (id, state, ends, finished) => ({ id, state, ends, finished });
const a = { id: 'a', server: 's1' };
const b = { id: 'b', server: 's1' };

test('a window shows the transfers of its machine, not those of another one', () => {
  const jobs = [job(1, 'running', [a]), job(2, 'running', [b]), job(3, 'waiting', [a, b]), job(4, 'running', [{ id: 'a', server: 's2' }])];
  assert.deepEqual(jobsFor(jobs, a, 100).map((j) => j.id), [1, 3]);
  assert.deepEqual(jobsFor(jobs, b, 100).map((j) => j.id), [2, 3]);
});

test('what ended before the window was opened is not shown, but a failure stays', () => {
  const jobs = [job(1, 'done', [a], 90), job(2, 'done', [a], 120), job(3, 'cancelled', [a], 90), job(4, 'failed', [a], 90)];
  assert.deepEqual(jobsFor(jobs, a, 100).map((j) => j.id), [2, 4]);
});

test('the bar of the transfers is told the machine of its window', () => {
  const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
  assert.match(read('./server/FilesDual.svelte'), /<TransferBar \{id\} server=\{linager\} \/>/);
  assert.match(read('./server/TransferBar.svelte'), /jobsFor\(xfer\.jobs, \{ id, server \}, since\)/);
});

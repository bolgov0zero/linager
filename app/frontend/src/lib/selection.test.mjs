// Run with: node --test src/lib/selection.test.mjs
// The choice of several devices and the words of a migration.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { pick, pickAll, picks } from './selection.ts';
import { moveChip, moveCounts, moveLabel, moveTone } from './migrate/progress.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const order = ['a', 'b', 'c', 'd'];

test('a plain click opens a device until something is chosen', () => {
  assert.equal(picks({}, 0), false);
  assert.equal(picks({ metaKey: true }, 0), true);
  assert.equal(picks({ ctrlKey: true }, 0), true);
  assert.equal(picks({}, 2), true);
});

test('Cmd adds and takes one, Shift everything from the last one, a folder all or nothing', () => {
  let at = pick({ picked: new Set(), anchor: null }, order, 'b', { metaKey: true });
  assert.deepEqual([...at.picked], ['b']);
  at = pick(at, order, 'd', { shiftKey: true });
  assert.deepEqual([...at.picked].sort(), ['b', 'c', 'd']);
  at = pick(at, order, 'c', {});
  assert.deepEqual([...at.picked].sort(), ['b', 'd']);
  assert.deepEqual([...pickAll(new Set(['a']), ['a', 'b'])].sort(), ['a', 'b']);
  assert.deepEqual([...pickAll(new Set(['a', 'b', 'c']), ['a', 'b'])], ['c']);
});

test('the counts, words and marks of the moves', () => {
  const t = (k, v) => (v ? `${k}:${Object.values(v).join(',')}` : k);
  const m = (state, extra = {}) => ({ state, progress: 0, error: '', online: true, ...extra });
  const list = [m('done'), m('history', { progress: 40 }), m('waiting', { online: false }), m('failed', { error: 'address' }), m('canceled')];
  assert.deepEqual(moveCounts(list), { total: 4, done: 1, failed: 1, waiting: 1, active: 2 });
  assert.equal(moveLabel(list[1], t), 'mig.state.history:40');
  assert.equal(moveLabel(list[2], t), 'mig.state.offline');
  assert.equal(moveLabel(list[3], t), 'mig.error.address');
  assert.equal(moveLabel(m('failed', { error: 'something' }), t), 'mig.error.internal');
  assert.equal(moveTone(list[2]), 'warn');
  assert.equal(moveChip(list[0], t), null);
  assert.equal(moveChip(undefined, t), null);
  assert.equal(moveChip(list[3], t).tone, 'crit');
});

test('the bar of the selection and the rows of a migration have the flat buttons of the standard', () => {
  const bar = read('./SelectionBar.svelte');
  assert.match(bar, /class="fb selbar"/);
  for (const b of bar.match(/<button[^>]*>/g)) assert.match(b, /class="btn sm icon[^"]*"[^>]*title=/, b);
  const prog = read('./migrate/MigrateProgress.svelte');
  const rows = prog.slice(prog.indexOf('class="mig-list tall"'), prog.indexOf('class="mig-note"'));
  for (const b of rows.match(/<button[^\n]*?>/g)) assert.match(b, /btn flat/, b);
});

test('a choice of a folder reads its devices before the window is closed (the constant of the block is null after)', () => {
  const s = read('./Dashboard.svelte');
  assert.doesNotMatch(s, /onpick=\{\(id\) => \{ (pickFolderFor|bulkFolder) = null;/);
});

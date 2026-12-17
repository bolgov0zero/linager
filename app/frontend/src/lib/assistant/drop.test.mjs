// Run with: node --test src/lib/assistant/drop.test.mjs (Node 22.18 or newer strips the types by itself).
import test from 'node:test';
import assert from 'node:assert/strict';
import { DROP_FOLDERS, dropErrorKey, dropFraction, dropSteps, newBatch, newTermMark, summarize, termDropErrorKey } from './drop.ts';

const file = (name, size) => ({ name, size });

test('folders are sent first, a parent before its children, then the files', () => {
  const steps = dropSteps({ dirs: ['photos', 'photos/2026'], files: [{ file: file('a.jpg', 10), path: 'photos/2026/a.jpg' }, { file: file('b.txt', 5), path: 'b.txt' }] });
  assert.deepEqual(steps.map((s) => [s.path, s.dir, s.size]), [['photos', true, 0], ['photos/2026', true, 0], ['photos/2026/a.jpg', false, 10], ['b.txt', false, 5]]);
});

test('the batch mark is the one the server takes', () => {
  const b = newBatch();
  assert.match(b, /^[A-Za-z0-9_-]{6,64}$/);
  assert.notEqual(b, newBatch());
});

test('progress by bytes, and by entries when there are none', () => {
  const steps = dropSteps({ dirs: [], files: [{ file: file('a', 100), path: 'a' }, { file: file('b', 300), path: 'b' }] });
  assert.equal(dropFraction(steps, 0, 0), 0);
  assert.equal(dropFraction(steps, 0, 1), 0.25);
  assert.equal(dropFraction(steps, 1, 0.5), 0.25 + 0.375);
  assert.equal(dropFraction(steps, 2, 0), 1);
  const empty = dropSteps({ dirs: ['x', 'y'], files: [] });
  assert.equal(dropFraction(empty, 1, 0), 0.5);
  assert.equal(dropFraction([], 0, 0), 1);
});

test('the answers add up to the entries at the top', () => {
  const a = (name, renamed, path) => ({ a: { ok: true, name, path, renamed, size: 1, user: 'ACME\\ivan' } });
  // a folder with three files names itself three times
  const folder = summarize([a('photos (1)', true, 'C:\\d\\photos (1)'), a('photos (1)', true, 'C:\\d\\photos (1)'), a('photos (1)', true, 'C:\\d\\photos (1)')]);
  assert.deepEqual(folder, { names: ['photos (1)'], renamed: true, path: 'C:\\d\\photos (1)', user: 'ACME\\ivan' });
  const two = summarize([a('a.txt', false, 'C:\\d\\a.txt'), a('b.txt', false, 'C:\\d\\b.txt')]);
  assert.deepEqual(two, { names: ['a.txt', 'b.txt'], renamed: false, path: '', user: 'ACME\\ivan' });
});

test('every refusal has its own text', () => {
  assert.equal(dropErrorKey(501), 'assist.drop.err.oldAgent');
  assert.equal(dropErrorKey(403), 'assist.drop.err.forbidden');
  assert.equal(dropErrorKey(413), 'assist.drop.err.tooLarge');
  assert.equal(dropErrorKey(507), 'assist.drop.err.noSpace');
  assert.equal(dropErrorKey(503), 'assist.drop.err.offline');
  assert.equal(dropErrorKey(0, 'cancelled'), 'assist.drop.err.cancelled');
  assert.equal(dropErrorKey(502, 'whatever'), 'assist.drop.err.failed');
});

test('the three folders and their texts exist', () => {
  assert.deepEqual(DROP_FOLDERS, ['desk', 'docs', 'down']);
});

test('the texts exist in both languages', async () => {
  const { readFileSync } = await import('node:fs');
  const ru = JSON.parse(readFileSync(new URL('../locales/ru.json', import.meta.url), 'utf8'));
  const en = JSON.parse(readFileSync(new URL('../locales/en.json', import.meta.url), 'utf8'));
  const src = readFileSync(new URL('./AssistantDrop.svelte', import.meta.url), 'utf8') + readFileSync(new URL('./drop.ts', import.meta.url), 'utf8');
  const keys = new Set([...src.matchAll(/'(assist\.drop\.[A-Za-z.]+)'/g)].map((m) => m[1]));
  for (const id of ['desk', 'docs', 'down']) keys.add(`assist.drop.${id}`);
  for (const k of keys) {
    assert.ok(ru[k], `ru: ${k}`);
    assert.ok(en[k], `en: ${k}`);
  }
  assert.ok(keys.size > 10);
});

test('the mark of a terminal is the one the server and the agent take', () => {
  const m = newTermMark();
  assert.match(m, /^[A-Za-z0-9_-]{16,64}$/);
  assert.notEqual(m, newTermMark());
});

test('a drop on a terminal says what is wrong with a terminal, and keeps the rest of the texts', () => {
  assert.equal(termDropErrorKey(404), 'term.drop.err.closed');
  assert.equal(termDropErrorKey(500, 'permission denied'), 'term.drop.err.denied');
  assert.equal(termDropErrorKey(500), 'term.drop.err.failed');
  assert.equal(termDropErrorKey(501), 'assist.drop.err.oldAgent');
  assert.equal(termDropErrorKey(403), 'assist.drop.err.forbidden');
  assert.equal(termDropErrorKey(413), 'assist.drop.err.tooLarge');
  assert.equal(termDropErrorKey(507), 'assist.drop.err.noSpace');
  assert.equal(termDropErrorKey(0, 'cancelled'), 'assist.drop.err.cancelled');
});

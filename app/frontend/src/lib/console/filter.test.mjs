// Run with: node --test src/lib/console/filter.test.mjs
// The filter of the side list of the Console: the logic, the old saved choice, and the wiring in the Console.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { activeCount, countOf, emptyFilter, osOf, passes, passesQS, pruneTags, readFilter, toggled } from './filter.ts';

const read = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');
const S = (os, online, tags = [], open = false) => ({ os, online, tags, open });
const fleet = [S('linux', true, [1, 2]), S('linux', false, [1]), S('windows', true, [3]), S('windows', true, [2, 3], true), S('macos', false, [])];

test('between the groups it is "and", inside a group "or"', () => {
  const f = { ...emptyFilter(), os: ['linux', 'windows'], status: ['online'] };
  assert.deepEqual(fleet.map((s) => passes(f, s)), [true, false, true, true, false]);
  assert.ok(fleet.every((s) => passes(emptyFilter(), s)));
});

test('several tags: any of them, or all at once', () => {
  const any = { ...emptyFilter(), tags: [2, 3] };
  const all = { ...any, tagMode: 'all' };
  assert.deepEqual(fleet.map((s) => passes(any, s)), [true, false, true, true, false]);
  assert.deepEqual(fleet.map((s) => passes(all, s)), [false, false, false, true, false]);
});

test('only the open ones', () => {
  assert.deepEqual(fleet.map((s) => passes({ ...emptyFilter(), open: true }, s)), [false, false, false, true, false]);
});

test('the number beside a choice leaves its own group out and keeps the others', () => {
  const f = { ...emptyFilter(), os: ['linux'], status: ['online'] };
  assert.equal(countOf(f, fleet, 'os', 'windows'), 2); // online ones whatever the system
  assert.equal(countOf(f, fleet, 'os', 'linux'), 1);
  assert.equal(countOf(f, fleet, 'status', 'offline'), 1); // Linux ones whatever the state
  assert.equal(countOf(f, fleet, 'tags', 1), 1);
  assert.equal(countOf(emptyFilter(), fleet, 'open'), 1);
});

test('the system of a server: a Mac is not a Linux', () => {
  assert.equal(osOf(true, false), 'windows');
  assert.equal(osOf(false, true), 'macos');
  assert.equal(osOf(false, false), 'linux');
});

test('the old kept choice (one word each) is read, bad values are dropped', () => {
  assert.deepEqual(readFilter({ os: 'windows', status: 'all' }), { os: ['windows'], status: [], tags: [], tagMode: 'any', open: false });
  assert.deepEqual(readFilter({ os: 'all', status: 'offline' }), { ...emptyFilter(), status: ['offline'] });
  assert.deepEqual(readFilter({ os: ['linux', 'linux', 'beos'], status: ['online'], tags: [3, 3, 'x', 1.5], tagMode: 'all', open: true }), { os: ['linux'], status: ['online'], tags: [3], tagMode: 'all', open: true });
  assert.deepEqual(readFilter(undefined), emptyFilter());
  assert.deepEqual(readFilter('x'), emptyFilter());
});

test('a deleted tag drops out of the choice', () => {
  const f = { ...emptyFilter(), tags: [1, 9] };
  assert.deepEqual(pruneTags(f, new Set([1, 2])).tags, [1]);
  assert.equal(pruneTags(f, new Set([1, 9])), f);
  assert.equal(activeCount({ ...f, os: ['linux'], open: true }), 4);
});

test('a computer of Quick Support: always online, no tags, Windows or a phone', () => {
  assert.equal(passesQS(emptyFilter(), true, false), true);
  assert.equal(passesQS({ ...emptyFilter(), status: ['offline'] }, true, false), false);
  assert.equal(passesQS({ ...emptyFilter(), tags: [1] }, true, false), false);
  assert.equal(passesQS({ ...emptyFilter(), os: ['linux'] }, true, false), false);
  assert.equal(passesQS({ ...emptyFilter(), os: ['windows'] }, false, false), false); // a phone is not a Windows
  assert.equal(passesQS({ ...emptyFilter(), open: true }, true, false), false);
  assert.equal(passesQS({ ...emptyFilter(), open: true }, true, true), true);
});

test('toggled turns a choice on and off', () => {
  assert.deepEqual(toggled(['a'], 'b'), ['a', 'b']);
  assert.deepEqual(toggled(['a', 'b'], 'a'), ['b']);
});

test('the Console shows the panel with the funnel, marks the open rows, and the store reads the filter through filter.ts', () => {
  const c = read('./Console.svelte');
  assert.match(c, /<Icon name="funnel" size=\{14\} \/>/);
  assert.doesNotMatch(c, /sliders-horizontal/);
  assert.match(c, /class:mo=\{om !== undefined\}/);
  assert.match(c, /class:mo=\{wo\}/);
  assert.match(c, /open=\{qsOpen\.has\(c\.id\)\}/);
  assert.match(c, /passesQS\(flt, /);
  const st = read('./store.svelte.ts');
  assert.match(st, /filter: readFilter\(v\.filter\)/);
  assert.match(read('./../quicksupport/QSRow.svelte'), /class:mo=\{open\}/);
  const css = read('../../app.css');
  assert.match(css, /\.con-srv\.mo::before\{[^}]*background:var\(--mo\)/);
  for (const m of ['term', 'rdp', 'asst', 'web']) assert.match(css, new RegExp(`\\.con-srv\\[data-om=${m}\\]\\{--mo:var\\(--m-${m}\\)\\}`));
});

test('every key of the filter is in both languages and the funnel is in the table of icons', () => {
  const ru = JSON.parse(read('../locales/ru.json'));
  const en = JSON.parse(read('../locales/en.json'));
  for (const k of ['pult.filters', 'pult.filter.conn', 'pult.filter.open', 'pult.filter.status', 'pult.filter.status.online', 'pult.filter.status.offline', 'pult.filter.os', 'pult.filter.os.linux', 'pult.filter.os.windows', 'pult.filter.os.macos', 'pult.filter.tags', 'pult.filter.tags.any', 'pult.filter.tags.all', 'pult.filter.tagsMode', 'pult.filter.reset']) {
    assert.ok(ru[k], `ru ${k}`);
    assert.ok(en[k], `en ${k}`);
  }
  assert.match(read('../icons.ts'), /"funnel": "<path/);
});

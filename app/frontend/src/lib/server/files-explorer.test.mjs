// Run with: node --test src/lib/server/files-explorer.test.mjs
// The helpers of the window of the files in the manner of the Explorer: the order, the type, the address line, the way back and forward.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { clickSort, sortEntries } from './files-sort.ts';
import { typeLabel, typeOf } from './files-type.ts';
import { foldCrumbs, serverCrumbs } from './path-crumbs.ts';
import { Walk } from './files-nav.ts';

const cols = { name: (e) => e.name, dir: (e) => e.dir, mtime: (e) => e.mtime, size: (e) => e.size, type: (e) => e.type ?? '' };
const E = (name, dir, size = 0, mtime = 0, type = '') => ({ name, dir, size, mtime, type });
const names = (l) => l.map((e) => e.name);

test('folders stay on top whatever the column, and a second click turns the order round', () => {
  const list = [E('b.txt', false, 5, 30), E('zeta', true, 0, 10), E('a.txt', false, 9, 20), E('alpha', true, 0, 40)];
  assert.deepEqual(names(sortEntries(list, 'name', 1, cols)), ['alpha', 'zeta', 'a.txt', 'b.txt']);
  assert.deepEqual(names(sortEntries(list, 'name', -1, cols)), ['zeta', 'alpha', 'b.txt', 'a.txt']);
  assert.deepEqual(names(sortEntries(list, 'size', 1, cols)), ['alpha', 'zeta', 'b.txt', 'a.txt']); // the folders have no size: by name
  assert.deepEqual(names(sortEntries(list, 'size', -1, cols)), ['zeta', 'alpha', 'a.txt', 'b.txt']);
  assert.deepEqual(names(sortEntries(list, 'date', 1, cols)), ['zeta', 'alpha', 'a.txt', 'b.txt']);
  assert.deepEqual(clickSort({ key: 'name', dir: 1 }, 'name'), { key: 'name', dir: -1 });
  assert.deepEqual(clickSort({ key: 'name', dir: -1 }, 'name'), { key: 'name', dir: 1 });
  assert.deepEqual(clickSort({ key: 'name', dir: -1 }, 'size'), { key: 'size', dir: 1 });
});

test('names with numbers go in the order of the numbers, and the list itself is not changed', () => {
  const list = [E('f10', false), E('f2', false), E('F1', false)];
  assert.deepEqual(names(sortEntries(list, 'name', 1, cols)), ['F1', 'f2', 'f10']);
  assert.deepEqual(names(list), ['f10', 'f2', 'F1']);
});

test('the type is a folder, a text document, an archive or the extension in capitals', () => {
  assert.deepEqual(typeOf('site', 'dir'), { kind: 'dir', ext: '' });
  assert.deepEqual(typeOf('notes.txt', 'file'), { kind: 'text', ext: 'TXT' });
  assert.deepEqual(typeOf('dump.sql.gz', 'file'), { kind: 'archive', ext: 'GZ' });
  assert.deepEqual(typeOf('index.php', 'file'), { kind: 'ext', ext: 'PHP' });
  assert.deepEqual(typeOf('.env', 'file'), { kind: 'ext', ext: 'ENV' });
  assert.deepEqual(typeOf('Makefile', 'file'), { kind: 'file', ext: '' });
  assert.deepEqual(typeOf('weird.', 'file'), { kind: 'file', ext: '' });
  assert.deepEqual(typeOf('current', 'link'), { kind: 'link', ext: '' });
  const t = (k, p) => (p ? `${k}:${p.ext}` : k);
  assert.equal(typeLabel('a.zip', 'file', t), 'files.type.archive:ZIP');
  assert.equal(typeLabel('a.php', 'file', t), 'files.type.ext:PHP');
  assert.equal(typeLabel('a', 'dir', t), 'files.type.dir');
});

test('the address line keeps the last steps and folds the earlier ones', () => {
  const c = serverCrumbs('/var/www/site');
  assert.deepEqual(c.map((x) => x.path), ['/var', '/var/www', '/var/www/site']);
  assert.deepEqual(serverCrumbs('/'), []);
  const f = foldCrumbs(c, 2);
  assert.deepEqual(f.hidden.map((x) => x.name), ['var']);
  assert.deepEqual(f.shown.map((x) => x.name), ['www', 'site']);
  assert.deepEqual(foldCrumbs(c, 8), { hidden: [], shown: c });
  assert.deepEqual(foldCrumbs([], 2), { hidden: [], shown: [] });
  assert.deepEqual(foldCrumbs(c, 0).shown.map((x) => x.name), ['site'], 'at least the last step stays');
});

test('back and forward walk the way, a new folder cuts off what lay forward', () => {
  const w = new Walk();
  assert.equal(w.canBack, false);
  w.go('/a', '/a/b');
  w.go('/a/b', '/a/b/c');
  assert.equal(w.prev('/a/b/c'), '/a/b');
  assert.equal(w.canForward, true);
  assert.equal(w.next('/a/b'), '/a/b/c');
  assert.equal(w.prev('/a/b/c'), '/a/b');
  w.go('/a/b', '/x'); // another way: the old forward is gone
  assert.equal(w.canForward, false);
  assert.equal(w.prev('/x'), '/a/b');
  assert.equal(w.prev('/a/b'), '/a');
  assert.equal(w.prev('/a'), null);
  w.go('/a', '/a'); // the same folder is not a step
  assert.equal(w.canBack, false);
});

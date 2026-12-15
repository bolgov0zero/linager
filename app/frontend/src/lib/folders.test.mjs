// Run with: node --test src/lib/folders.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { buildTree, flatten, subtreeIds, subtreesOf, chainOf, pathOf, heightOf, moveProblem, folderOptions, foldersWith } from './folders.ts';

const g = (id, name, parent_id = null) => ({ id, name, parent_id });
// Prod { Web { Front }, DB }, Test { Web }, Ops
const L = [g(1, 'Prod'), g(2, 'Web', 1), g(3, 'Front', 2), g(4, 'DB', 1), g(5, 'Test'), g(6, 'Web', 5), g(7, 'Ops')];

test('the tree is in display order with depth and path', () => {
  const f = flatten(L);
  assert.deepEqual(f.map((n) => `${'-'.repeat(n.depth)}${n.name}`), ['Prod', '-Web', '--Front', '-DB', 'Test', '-Web', 'Ops']);
  assert.equal(f[2].path, 'Prod / Web / Front');
  assert.equal(buildTree(L).length, 3);
});

test('the order of the list decides the order inside a parent', () => {
  const l = [g(1, 'A'), g(2, 'x', 1), g(3, 'y', 1), g(4, 'B')];
  assert.deepEqual(flatten(l).map((n) => n.name), ['A', 'x', 'y', 'B']);
  assert.deepEqual(flatten([l[0], l[2], l[1], l[3]]).map((n) => n.name), ['A', 'y', 'x', 'B']);
});

test('a folder with an unknown parent is not lost, a loop does not hang', () => {
  assert.deepEqual(flatten([g(1, 'A'), g(2, 'lost', 99)]).map((n) => n.name), ['A', 'lost']);
  assert.ok(flatten([g(1, 'a', 2), g(2, 'b', 1)]).length <= 2);
});

test('subtrees and chains', () => {
  assert.deepEqual([...subtreeIds(L, 1)].sort(), [1, 2, 3, 4]);
  assert.deepEqual([...subtreesOf(L, [2, 5])].sort(), [2, 3, 5, 6]);
  assert.deepEqual(chainOf(L, 3), [3, 2, 1]);
  assert.deepEqual(chainOf(L, null), []);
  assert.equal(pathOf(L, 6), 'Test / Web');
  assert.equal(heightOf(L, 1), 3);
});

test('what stops a move: itself, depth, a name in the way', () => {
  assert.equal(moveProblem(L, 1, 3), 'self');
  assert.equal(moveProblem(L, 1, 1), 'self');
  assert.equal(moveProblem(L, 2, 5), 'name'); // Web under Test: Test has a Web
  assert.equal(moveProblem(L, 3, 7), '');
  assert.equal(moveProblem(L, 3, null), '');
  const deep = Array.from({ length: 8 }, (_, i) => g(i + 1, 'n' + i, i ? i : null));
  assert.equal(moveProblem([...deep, g(9, 'x')], 9, 8), 'depth');
  assert.equal(moveProblem([...deep, g(9, 'x')], 9, 7), '');
});

test('the options of a select carry the depth, the path and the icon (an open folder when something lies in it)', () => {
  const o = folderOptions(L, 'No folder');
  assert.deepEqual(o[0], { v: '0', t: 'No folder', i: 'folders' });
  assert.deepEqual(o[3], { v: '3', t: 'Front', d: 2, b: 'Prod / Web / Front', i: 'folder' });
  assert.equal(o[1].i, 'folder-open'); // "Prod" has folders under it
});

test('the folders of a list of devices are the ones with a device under them, and the ones above', () => {
  assert.deepEqual(foldersWith(L, [{ group_id: 3 }, { group_id: null }]).map((x) => x.id), [1, 2, 3]);
  assert.deepEqual(foldersWith(L, []), []);
});

// ---- several Linager servers in one list
import { cardId, isOf, mapNum, plainNum, splitId } from './fleet.ts';
import { sectionsOfServers, serverNode } from './folders.ts';

test('the ids of the lists carry their server and come apart again', () => {
  const a = '0123456789abcdef';
  const b = 'fedcba9876543210';
  assert.equal(cardId(a, 'dev-1'), '0123456789abcdef~dev-1');
  assert.equal(cardId('', 'dev-1'), 'dev-1');
  assert.deepEqual(splitId('0123456789abcdef~dev-1'), { server: a, id: 'dev-1' });
  assert.deepEqual(splitId('dev-1'), { server: '', id: 'dev-1' });
  assert.notEqual(mapNum(a, 7), mapNum(b, 7), 'folder 7 of two servers is two folders');
  assert.equal(plainNum(mapNum(a, 7)), 7);
  assert.ok(isOf(a, mapNum(a, 7)) && !isOf(b, mapNum(a, 7)));
});

test('with several servers each one is a header with its folders and devices under it', () => {
  const a = '0123456789abcdef';
  const b = 'fedcba9876543210';
  const heads = [{ sid: a, title: 'Office' }, { sid: b, title: 'Home' }];
  const groups = [
    { id: mapNum(a, 1), name: 'Prod', parent_id: null, sid: a },
    { id: mapNum(a, 2), name: 'Web', parent_id: mapNum(a, 1), sid: a },
    { id: mapNum(b, 1), name: 'Lab', parent_id: null, sid: b },
  ];
  const card = (sid, id, g) => ({ id: cardId(sid, id), name: id, group_id: g === null ? null : mapNum(sid, g), sid });
  const cards = [card(a, 'w1', 2), card(a, 'w2', null), card(b, 'n1', 1), card(b, 'n2', null)];
  const secs = sectionsOfServers(heads, groups, cards, 'all', new Set(), 'No folder');
  const shape = secs.map((s) => (s.server ? `#${s.server.title}(${s.server.count})` : s.folder ? `${' '.repeat(s.folder.depth)}${s.folder.name}` : `.${s.cards.map((c) => c.name).join(',')}@${s.indent}`));
  assert.deepEqual(shape, ['#Office(2)', ' Prod', '  Web', '.w1@3', ' No folder', '#Home(2)', ' Lab', '.n1@2', ' No folder']);
  // a folder of one server leaves the other server out; a server node shows that server only
  assert.deepEqual(sectionsOfServers(heads, groups, cards, String(mapNum(b, 1)), new Set(), 'No folder').map((s) => s.server?.title ?? '-'), ['Home', '-']);
  assert.deepEqual(sectionsOfServers(heads, groups, cards, serverNode(a), new Set(), 'No folder').filter((s) => s.server).map((s) => s.server.title), ['Office']);
  // a folded server shows its header only
  const shut = sectionsOfServers(heads, groups, cards, 'all', new Set([`srv:${a}`]), 'No folder');
  assert.deepEqual(shut.filter((s) => s.sid === undefined && s.server).map((s) => s.server.title), ['Office', 'Home']);
  assert.equal(shut.filter((s) => s.key.startsWith(`${a}|`)).length, 0);
});

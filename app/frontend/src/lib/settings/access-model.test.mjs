// The rules of the window "Role and access": what is sent, the connection that is required, and the tree of the devices.
import assert from 'node:assert/strict';
import test from 'node:test';
import { accessOfDraft, draftOf, effectiveModules, folderState, LOOSE, needsConnection, toggleFolder, treeRows, visibleDevices } from './access-model.ts';

const g = (id, name, parent_id = null) => ({ id, name, parent_id });
const s = (id, group_id, tags = []) => ({ id, name: id, address: `10.0.0.${id.length}`, group_id, tag_items: tags.map((t) => ({ id: t, name: `t${t}` })) });
const groups = [g(1, 'Office'), g(2, 'Books', 1), g(3, 'Racks', 1), g(4, 'Branch')];
const servers = [s('a', 2), s('b', 2), s('c', 1), s('d', 3, [7]), s('e', null)];

test('an operator needs a way to connect; files alone are not one, watching is', () => {
  const d = draftOf('operator');
  assert.ok(needsConnection(d));
  assert.ok(needsConnection({ ...d, modules: ['files', 'services'] }));
  assert.ok(!needsConnection({ ...d, modules: ['assistant_view'] }));
  assert.ok(!needsConnection(draftOf('auditor')));
});

test('without the Devices section the modules of the page are not sent, Quick Support is', () => {
  const d = { ...draftOf('operator', { servers: [], groups: [], tags: [], web: [], qs_tags: [5], modules: ['terminal', 'disk', 'quicksupport', 'programs'], devices: true }) };
  assert.deepEqual(d.modules, ['terminal', 'disk', 'programs']);
  assert.deepEqual(accessOfDraft(d).modules, ['terminal', 'disk', 'programs', 'quicksupport']);
  const off = { ...d, devices: false };
  assert.deepEqual(effectiveModules(off), ['terminal']);
  assert.deepEqual(accessOfDraft(off).modules, ['terminal', 'quicksupport']);
  assert.equal(accessOfDraft(off).devices, false);
  assert.deepEqual(accessOfDraft(off).qs_tags, [5]);
});

test('an auditor sends only what is seen', () => {
  const a = accessOfDraft({ ...draftOf('auditor'), groups: [1], modules: ['terminal'], web: [1], qs: true, qsTags: [2] });
  assert.deepEqual(a, { servers: [], groups: [1], tags: [], modules: [], web: [], qs_tags: [] });
});

test('the folders are folded at first; open ones list the subfolders before the devices, the loose ones last', () => {
  const shut = treeRows(groups, servers, new Set(), '', 'none');
  assert.deepEqual(shut.map((r) => r.key), [1, 4, LOOSE]);
  const open = treeRows(groups, servers, new Set([1]), '', 'none');
  assert.deepEqual(open.map((r) => (r.kind === 'folder' ? r.key : r.server.id)), [1, 2, 3, 'c', 4, LOOSE]);
  const found = treeRows(groups, servers, new Set(), 'books', 'none');
  assert.deepEqual(found.map((r) => (r.kind === 'folder' ? r.key : r.server.id)), [1, 2, 'a', 'b']);
});

test('a folder covers what is under it and drops the single choices there; tags add up', () => {
  const d = { ...draftOf('operator'), groups: [2], servers: ['c'] };
  const next = { ...d, ...toggleFolder(d, groups, servers, 1) };
  assert.deepEqual([next.groups, next.servers], [[1], []]);
  assert.equal(folderState(next, groups, servers, 2).inherited, true);
  const part = folderState({ ...draftOf('operator'), tags: [7] }, groups, servers, 1);
  assert.deepEqual([part.visible, part.total, part.whole, part.mix], [1, 4, false, true]);
  const loose = { ...d, ...toggleFolder(d, groups, servers, LOOSE) };
  assert.deepEqual(loose.servers, ['c', 'e']);
  assert.deepEqual(visibleDevices(loose, groups, servers).map((x) => x.id), ['a', 'b', 'c', 'e']);
});

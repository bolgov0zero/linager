// Run with: node --test src/lib/dash-groups.test.mjs
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { sectionsOf } from './folders.ts';

const groups = [{ id: 1, name: 'VPN', parent_id: null }, { id: 2, name: 'Sites', parent_id: 1 }, { id: 3, name: 'Home', parent_id: null }, { id: 4, name: 'Empty', parent_id: null }];
const card = (id, group_id) => ({ id, name: id, group_id });
const cards = [card('a', 2), card('b', 1), card('c', null), card('d', 3)];
// a header and the devices under it as one word each: "VPN(2)" opens a folder, ":b" are the devices that follow
const show = (list) => list.map((s) => (s.folder ? `${'>'.repeat(s.folder.depth)}${s.folder.name}(${s.folder.count})` : '') + (s.cards.length > 0 ? `:${s.cards.map((c) => c.id).join('')}` : ''));

test('all devices: every folder with something under it, the subfolders before the devices of their folder, the rest last', () => {
  assert.deepEqual(show(sectionsOf(groups, cards, 'all', new Set(), 'No folder')), ['VPN(2)', '>Sites(1)', ':a', ':b', 'Home(1)', ':d', 'No folder(1):c']);
});

test('a closed folder keeps its header and count and hides what is under it', () => {
  assert.deepEqual(show(sectionsOf(groups, cards, 'all', new Set(['1', 'none']), 'No folder')), ['VPN(2)', 'Home(1)', ':d', 'No folder(1)']);
});

test('a chosen folder with subfolders is split the same way; one without them is a plain list', () => {
  assert.deepEqual(show(sectionsOf(groups, [card('a', 2), card('b', 1)], '1', new Set(), 'No folder')), ['VPN(2)', '>Sites(1)', ':a', ':b']);
  assert.deepEqual(show(sectionsOf(groups, [card('d', 3)], '3', new Set(), 'No folder')), [':d']);
  assert.deepEqual(show(sectionsOf([], cards, 'all', new Set(), 'No folder')), [':abcd']);
  assert.deepEqual(sectionsOf(groups, [], 'all', new Set(), 'No folder'), []);
});

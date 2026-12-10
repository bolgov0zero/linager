// Run with: node --test src/lib/dash-folders.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, existsSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');

test('the dashboard has the sidebar of the folders and no select of a folder above the servers', () => {
  const d = src('./Dashboard.svelte');
  assert.match(d, /<DashFolders \{groups\} \{cards\} value=\{group\} onselect=\{setGroup\} \/>/);
  assert.match(d, /\{#if groups\.length > 0\}<DashFolders/); // no folders, no sidebar
  assert.doesNotMatch(d, /CustomSelect|folderOptions/);
  const f = src('./DashFolders.svelte');
  assert.match(f, /buildTree\(isAdmin\(\) \? groups : foldersWith\(groups, cards\)\)/); // empty folders are the administrator's alone
  assert.match(f, /subtreeIds\(groups, node\.id\)/); // the number of a folder counts everything under it
  assert.match(f, /onselect\('none'\)/); // the servers outside any folder
  assert.match(f, /linager\.dashboard\.folded/); // the folded folders are remembered
});

test('the dashboard has two views, compact cards and rows; the old choice "cards" opens the compact ones', () => {
  const d = src('./Dashboard.svelte');
  assert.match(d, /type Layout = 'mini' \| 'rows'/);
  assert.match(d, /return 'mini'/);
  assert.doesNotMatch(d, /setLayout\('cards'\)|<Card /);
  assert.equal(existsSync(new URL('./Card.svelte', import.meta.url)), false);
  assert.doesNotMatch(src('./locales/ru.json'), /dash\.layout\.cards/);
});

test('the folder "none" and the folder of the list filter the servers', () => {
  const d = src('./Dashboard.svelte');
  assert.match(d, /group === 'none' \? c\.group_id !== null && knownGroups\.has\(c\.group_id\)/);
  assert.match(d, /group !== 'all' && group !== 'none' && !g\.some/);
});

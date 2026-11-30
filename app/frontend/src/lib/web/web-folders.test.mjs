import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('a web resource has a folder: the form asks for it, the settings of the folders show it as a row that moves', () => {
  const form = read('./WebForm.svelte');
  assert.match(form, /folder: folder === '' \? null : Number\(folder\)/, 'an empty choice is the folder of the server');
  assert.match(form, /folderOptions\(groups, t\('web\.form\.folderServer'\), ''\)/);
  const fld = read('../settings/FoldersSection.svelte');
  assert.match(fld, /api\.webList\(\)/);
  assert.match(fld, /async function moveWeb\(/);
  assert.match(fld, /api\.webMove\(id, folder\)/);
  assert.match(fld, /data-k="w"/);
  assert.match(fld, /d\.k === 'w'\) void moveWeb/);
  const api = read('../api.ts');
  assert.match(api, /own_group_id: number \| null/);
  assert.match(api, /api\/web\/resources\/\$\{id\}\/folder/);
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['web.form.folder', 'web.form.folderServer', 'web.form.folderHint', 'fld.menu.asServer', 'fld.asServer', 'fld.web.badge', 'fld.web.byServer']) assert.ok(j[k], `${l} ${k}`);
  }
});

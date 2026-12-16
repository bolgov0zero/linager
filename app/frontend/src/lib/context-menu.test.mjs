// Run with: node --test src/lib/context-menu.test.mjs
// The column of the icons of a menu: a menu of actions has an icon on every row, a list of choices or of keys has none and no
// empty place for them.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const rows = (file, keys) => {
  const src = read(file);
  for (const k of keys) assert.match(src, new RegExp(`\\{ key: '${k}', icon: '[a-z0-9-]+'`), `${file}: the row "${k}" has an icon`);
};

test('a menu with no icons has no column for them', () => {
  const m = read('./ContextMenu.svelte');
  assert.match(m, /const hasIcons = \(list: CtxItem\[\]\): boolean => list\.some\(\(it\) => !!it\.icon\)/);
  assert.match(m, /\{#if column\}<span class="ci">/);
  assert.match(m, /class="pop ctx" class:bare=\{!hasIcons\(items\)\}/);
  assert.match(read('../app.css'), /\.ctx\.bare button\{padding-left:10px\}/);
});

test('the rows of the menus of actions have their icons', () => {
  rows('./desktop/DesktopPane.svelte', ['send', 'save', 'files']);
  rows('./assistant/AssistantPane.svelte', ['send', 'save', 'info', 'quality']);
  rows('./web/TcpPane.svelte', ['edit']);
  rows('./web/WebPane.svelte', ['edit']);
  rows('./server/FilesBar.svelte', ['sort', 'view', 'copyto', 'moveto']);
});

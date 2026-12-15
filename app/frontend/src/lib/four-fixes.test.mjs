// Run with: node --test src/lib/four-fixes.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const css = read('../app.css');

test('the page of the updates scrolls as a whole: the tabs on top, the cards under them', () => {
  assert.match(read('./settings/UpdatesSection.svelte'), /class="set-sec wide updtab"/);
  assert.doesNotMatch(read('./settings/UpdatesSection.svelte'), /sp-fill/);
  for (const f of ['UpdCachePanel', 'UpdHistory']) assert.match(read(`./settings/${f}.svelte`), /class="panel flush fill"/, f);
  assert.match(read('./settings/UpdAgentsPanel.svelte'), /class="pf-list"/);
});

test('the icons of a web resource scroll as a block, the grid lies inside it', () => {
  assert.match(read('./web/WebForm.svelte'), /<div class="web-icons">\s*<div role="group"/);
  assert.match(css, /\.web-icons>div\{display:grid;grid-template-columns:repeat\(8,minmax\(0,1fr\)\);gap:4px\}/);
});

test('the tables of Windows are framed as those of Linux', () => {
  assert.match(read('./server/win/WinSessionsTab.svelte'), /class="panel flush fill"><table/);
  // the updates are laid out as the packages of Linux: the same filling table
  for (const f of ['./server/UpdatesTab.svelte', './server/win/WinUpdatesTab.svelte']) assert.match(read(f), /<div class="sp-fill">[\s\S]*class="panel flush fill"><table class="tbl compact fixed">/, f);
});

test('the bar of a terminal takes the colours of the theme', () => {
  assert.match(css, /\.mbar\{[^}]*background:var\(--bg2\);border-bottom:1px solid var\(--border\)/);
  assert.match(css, /\.mbar \.btn\.sm\.icon\[aria-pressed=true\][^{]*\{background:var\(--accent-soft\)/);
});

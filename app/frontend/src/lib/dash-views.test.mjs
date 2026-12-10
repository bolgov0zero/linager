// Run with: node --test src/lib/dash-views.test.mjs
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');
const css = src('../app.css');

test('the rows of the dashboard have a class of their own, not the one of the fixed tables of a server', () => {
  const rows = src('./Rows.svelte');
  assert.match(rows, /<table class="tbl dlist">/);
  assert.doesNotMatch(rows, /class="tbl rows/);
  assert.doesNotMatch(css, /\.dlist[^{]*\{[^}]*table-layout:fixed/);
  assert.match(css, /\.tbl\.dlist th,\.tbl\.dlist td\{[^}]*white-space:nowrap\}/); // nothing is cut or wrapped
  assert.match(src('./Dashboard.svelte'), /<div class="tbl-wrap fill dash-list"><Rows /);
  assert.match(css, /\.dash-list\{container-type:inline-size\}/);
  assert.match(css, /\.dlist \.m\{flex-direction:column-reverse/); // narrow: the value over the bar
});

test('the devices are not arranged by hand or by a column: by name, split by folders', () => {
  const rows = src('./Rows.svelte');
  assert.doesNotMatch(rows, /setSort|draggable|editing/);
  assert.match(rows, /<tr class="dl-fold">/);
  assert.match(src('./Dashboard.svelte'), /sectionsOf\(groups, shown, group,/);
  assert.doesNotMatch(src('./Dashboard.svelte'), /dashboardOrder|dashboardRemove|toggleEdit/);
});

test('the buttons of a row keep their places: a server without the desktop or the Assistant leaves it empty', () => {
  const rows = src('./Rows.svelte');
  assert.match(rows, /\{#if rdpOffered\(c\)\}<button[^\n]*\{:else\}<span><\/span>\{\/if\}/);
  assert.match(rows, /\{#if assistantOffered\(c\.os, c\.sample\)\}<button[^\n]*\{:else\}<span><\/span>\{\/if\}/);
  assert.match(css, /\.dl-btns\{display:grid;grid-auto-flow:column;grid-auto-columns:26px/);
});

test('a compact card shows the three loads as rings, with the name, the badges, the address and the state at their left', () => {
  const mini = src('./Mini.svelte');
  assert.match(mini, /class="mini-rings"/);
  assert.match(mini, /stroke-dasharray="\{\(RING \* Math\.min\(100, c\.v\)\) \/ 100\} \{RING\}"/);
  assert.match(mini, /class="mini-ip mono"[^>]*>\{card\.address\}/);
  assert.match(mini, /tag\.clean/); // "OK" where there is nothing to show; the address has its own place
  assert.doesNotMatch(mini, /class="bar"/);
  assert.match(css, /\.mini-grid\{grid-template-columns:repeat\(auto-fill,minmax\(min\(320px,100%\),1fr\)\)/);
});

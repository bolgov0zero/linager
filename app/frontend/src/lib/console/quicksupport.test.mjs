// Run with: node --test src/lib/console/quicksupport.test.mjs
// Quick Support in the application: its computers stand on top of the mode "Assistant", their tabs are not kept between starts,
// the files and the terminal open only when the person allowed the connection, and the right of an operator is not lost when the
// modules are edited.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the group of Quick Support is the first of the list, in the Assistant and the favourites, by the name of the computer', () => {
  const c = read('./Console.svelte');
  assert.match(c, /const qsOnTop = \$derived\(con\.mode === 'asst' \|\| con\.mode === 'fav' \? qsShown : \[\]\)/);
  assert.match(c, /mark=\{con\.mode === 'fav'\}/);
  assert.ok(c.indexOf('{#if qsOnTop.length > 0}') < c.indexOf('{#each entries as e'), 'above the folders');
  assert.match(read('../quicksupport/store.svelte.ts'), /a\.name\.localeCompare\(b\.name/);
  const row = read('../quicksupport/QSRow.svelte');
  assert.match(row, /\{#if computer\.elevated\}<ElevatedBadge \/>\{\/if\}<TagBadges tags=\{computer\.tags\}/);
});

test('a tab of Quick Support is not saved and closes with its computer', () => {
  const s = read('./store.svelte.ts');
  assert.match(s, /tabs: con\.tabs\.filter\(\(x\) => !x\.qs\)/);
  assert.match(s, /export function dropGoneQS\(/);
});

test('the terminal, the files and the task manager of Quick Support need an open session that controls', () => {
  const pane = read('../assistant/AssistantPane.svelte');
  assert.match(pane, /\{#if !quickSupport \|\| \(live && !watching\)\}/);
  assert.match(pane, /\{#if quickSupport\}<button[^\n]*native\.openWindow\('terminal'/);
});

test('editing the modules keeps the right of Quick Support, which has a row of its own', () => {
  assert.match(read('../settings/AccessModulesModal.svelte'), /selected\.filter\(\(m\) => !\(MODULES as readonly string\[\]\)\.includes\(m\)\)/);
  assert.match(read('../settings/AccessEditor.svelte'), /<AccessQSModal/);
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['st.settings.section.quicksupport', 'qs.elevated', 'qs.waiting', 'qs.files.revokeText', 'qs.access.warn']) assert.ok(j[k], `${l} ${k}`);
  }
});

test('a revoked file can be deleted, and the Assistant connects again when the computer gets full access', () => {
  assert.match(read('../settings/QuickSupportSection.svelte'), /qsApi\.fileDelete\(f\.id\)/);
  const pane = read('../assistant/AssistantPane.svelte');
  assert.match(pane, /wasElevated === false && now/);
  assert.match(pane, /qs\.limited/);
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['qs.files.delete', 'qs.files.antivirus', 'qs.limited', 'qs.switching']) assert.ok(j[k], `${l} ${k}`);
  }
});

test('the mark of Quick Support stands inside its button and blinks until the list was looked at', () => {
  const rail = read('./Console.svelte');
  assert.match(rail, /class:qs-pulse=\{marked && con\.mode !== 'asst' && unseenQS\(\)\}/);
  assert.match(rail, /markQSSeen\(\)/);
  assert.match(read('../Shell.svelte'), /class:qs-pulse=\{qsMark && unseenQS\(\)\}/);
  const css = read('../../app.css');
  assert.match(css, /\.qs-badge\{position:absolute;top:1px;right:1px/);
  assert.match(css, /@keyframes qs-pulse\{[^@]*inset/);
});

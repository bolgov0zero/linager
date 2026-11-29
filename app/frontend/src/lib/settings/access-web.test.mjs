// The form of an operator has the web resources next to the servers, the tags and the modules: a button with a window of choice.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const ru = JSON.parse(read('../locales/ru.json'));
const en = JSON.parse(read('../locales/en.json'));

test('the form of a user has the button "Web resources" for an operator, next to the modules', () => {
  const e = read('./AccessEditor.svelte');
  assert.match(e, /\{#if role === 'operator'\}<button class="btn" type="button" onclick=\{\(\) => void openWeb\(\)\}>\{t\('st\.acc\.web\.button'\)\} <span class="dim">\{access\.web\.length\}/);
  assert.match(e, /api\.webList\(\)/);
  assert.match(e, /<AccessWebModal resources=\{webList\} selected=\{access\.web\}/);
});

test('the window lists every resource with its server and keeps the choice as ids', () => {
  const m = read('./AccessWebModal.svelte');
  assert.match(m, /type="checkbox" checked=\{picked\.includes\(r\.id\)\}/);
  assert.match(m, /\{r\.server_name\}/);
  assert.match(m, /onsave\(picked\)/);
});

test('the access of a user carries the list, and a user without it gets an empty one', () => {
  assert.match(read('../api.ts'), /export interface UserAccess \{[^}]*web: number\[\]/);
  const u = read('./UsersSection.svelte');
  assert.match(u, /modules: \[\], web: \[\]/);
  assert.match(u, /web: \[\.\.\.\(user\.access\.web \?\? \[\]\)\]/);
});

test('the texts of the window are in both languages', () => {
  for (const k of ['st.acc.web.button', 'st.acc.web.title', 'st.acc.web.hint', 'st.acc.web.search', 'st.acc.web.none', 'st.acc.web.total']) assert.ok(ru[k] && en[k], k);
});

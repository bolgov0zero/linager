// The window of the role and the access has the web resources of an operator as a step of its own.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { accessOfDraft, draftOf, FLOW } from './access-model.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const ru = JSON.parse(read('../locales/ru.json'));
const en = JSON.parse(read('../locales/en.json'));

test('an operator has the step of the resources, which lists every resource with its server', () => {
  assert.ok(FLOW.operator.includes('web'));
  assert.ok(!FLOW.auditor.includes('web'));
  const w = read('./AccessWizard.svelte');
  assert.match(w, /api\.webList\(\)/);
  assert.match(w, /type="checkbox" checked=\{draft\.web\.includes\(r\.id\)\}/);
  assert.match(w, /\{r\.server_name\}/);
});

test('the access of a user carries the list, and a user without it gets an empty one', () => {
  assert.match(read('../api.ts'), /export interface UserAccess \{[^}]*web: number\[\]/);
  assert.deepEqual(draftOf('operator').web, []);
  assert.deepEqual(accessOfDraft({ ...draftOf('operator'), web: [3] }).web, [3]);
});

test('the texts of the step are in both languages', () => {
  for (const k of ['st.acc.web.button', 'st.acc.web.hint', 'st.acc.web.search', 'st.acc.web.none', 'st.ax.step.web', 'st.ax.head.web']) assert.ok(ru[k] && en[k], k);
});

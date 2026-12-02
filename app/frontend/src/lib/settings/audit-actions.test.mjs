import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const known = new Set([...read('./audit-actions.ts').split('KNOWN_ACTIONS')[1].split(']);')[0].matchAll(/'([a-z0-9_.]+)'/g)].map((m) => m[1]));

test('every action that the server writes to the journal by name has a readable text', () => {
  const dir = new URL('../../../../../server/', import.meta.url);
  const written = new Set();
  for (const f of readdirSync(dir)) {
    if (!f.endsWith('.go') || f.endsWith('_test.go')) continue;
    for (const m of readFileSync(new URL(f, dir), 'utf8').matchAll(/\.audit\(r, [A-Za-z.]+, "([a-z0-9_.]+)",/g)) written.add(m[1]);
  }
  assert.ok(written.has('web.open'), 'the scan finds the calls');
  assert.deepEqual([...written].filter((a) => !known.has(a)), []);
});

test('every known action and group of the filter is translated in both languages', () => {
  const groups = [...read('./audit-actions.ts').matchAll(/key: '(st\.audit\.[a-z0-9_.]+)'/g)].map((m) => m[1]);
  for (const l of ['ru', 'en']) {
    const d = JSON.parse(read(`../locales/${l}.json`));
    assert.deepEqual([...known].filter((a) => !d[`st.audit.action.${a}`]), [], l);
    assert.deepEqual(groups.filter((k) => !d[k]), [], l);
  }
});

// Run with: node --test src/lib/settings/tag-list.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the tags of the servers and of Quick Support are one list, with no dialog', () => {
  const list = read('./TagList.svelte');
  for (const f of ['./TagsSection.svelte', './QuickSupportSection.svelte']) {
    const s = read(f);
    assert.match(s, /<TagList /, f);
    assert.doesNotMatch(s, /confirmAsk\(\{ title: t\('(st|qs)\.tags/, f);
  }
  assert.doesNotMatch(list, /confirmAsk|Modal/);
});

test('a tag is removed only after a question asked in its line', () => {
  const list = read('./TagList.svelte');
  assert.match(list, /class="tgl-ask" role="alertdialog"/);
  assert.match(list, /\{deleteText\(tag\)\}/);
  // the button of the line only asks; the removal is the button of the question
  assert.match(list, /asking = tag\.id; \}\}><Icon name="trash-2"/);
  assert.match(list, /onclick=\{\(\) => void remove\(tag\)\}>\{t\('st\.tags\.delete'\)\}/);
});

test('every word of the list is translated in both languages', () => {
  const keys = ['find', 'newPh', 'col.tag', 'col.servers', 'col.users', 'edit', 'done', 'nothing'].map((k) => `st.tags.${k}`).concat('qs.tags.col.files', 'qs.tags.col.operators');
  for (const l of ['ru', 'en']) {
    const d = JSON.parse(read(`../locales/${l}.json`));
    for (const k of keys) assert.ok(d[k], `${l} ${k}`);
  }
});

// Run with: node --test src/lib/interface-edits.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const css = read('../app.css');

test('a panel of a server page that hides its overflow is not squeezed: the page scrolls', () => {
  assert.match(css, /\.sp-body>\.panel:not\(\.fill\)\{flex-shrink:0\}/);
});

test('the list of the tag field lies over its dialog and says when there is nothing left to add', () => {
  assert.match(css, /\.pop\.tp-pop\{z-index:600\}/);
  assert.match(read('./server/TagPicker.svelte'), /t\('ssm\.tags\.noMore'\)/);
});

test('tags are chosen with a click, without checkboxes', () => {
  for (const f of ['./settings/QSFileModal.svelte', './settings/AccessWizard.svelte', './settings/AccessDevicesStep.svelte']) {
    const s = read(f);
    assert.match(s, /<TagToggle /, f);
    assert.doesNotMatch(s, /type="checkbox"[^>]*toggle\(tag\.id\)/, f);
  }
  assert.match(read('./TagToggle.svelte'), /aria-pressed=\{on\}/);
});

test('the user and the snippets of a terminal are icons at the right of its bar, and another user is marked', () => {
  const s = read('./Terminal.svelte');
  assert.match(s, /<CustomSelect iconOnly dd valueText=\{user\}[\s\S]*<Menu iconOnly dd /); // another user than the usual one is a word on the button
});

test('the marks of a package are icons in columns, security the first', () => {
  const s = read('./server/UpdatesTab.svelte');
  assert.match(s, /pk-marks">\s*\{#if p\.security\}[^\n]*name="shield"[^\n]*pk-gap/);
  assert.doesNotMatch(s, />security</);
});

test('the new texts are in both languages', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`./locales/${l}.json`));
    for (const k of ['ssm.tags.noMore', 'st.conn.ports', 'st.conn.lim.title', 'term.user.title', 'sp.upd.mark.security', 'sp.upd.mark.reboot']) assert.ok(j[k], `${l} ${k}`);
  }
});

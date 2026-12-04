// Run with: node --test src/lib/keys/start-window.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the closed window of the keys: opening on the surface, the new vault and the explanation folded', () => {
  const w = read('./KeysModal.svelte');
  assert.match(w, /<KeyOpenForm bind:this=\{opener\} bind:known \/>/);
  assert.match(w, /hidden=\{fold !== 'create'\}/); // folded, and what was typed stays
  assert.match(w, /\{#if fold === 'about'\}/);
  assert.match(w, /keys\.create\.warnShort/); // that the passphrase cannot be recovered is said where it is made
  assert.doesNotMatch(w, /class="cols2"/);
  // the other file and forgetting are in the menu beside the cross
  assert.match(w, /extra=\{\$vault \? vaultHead : known \? fileMenu : undefined\}/);
  assert.match(w, /opener\?\.forget\(\) : opener\?\.choose\(\)/);
});

test('Escape closes an open menu and not the dialog under it', () => {
  assert.match(read('../Menu.svelte'), /onkeydowncapture=\{\(e\) => \{ if \(open && e\.key === 'Escape'\) \{ e\.preventDefault\(\); open = false; \} \}\}/);
});

test('the words of the window are in both languages', () => {
  for (const l of ['ru', 'en']) {
    const d = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['keys.about', 'keys.open.hint', 'keys.open.pickHint', 'keys.create.warnShort']) assert.ok(d[k], `${l} ${k}`);
  }
});

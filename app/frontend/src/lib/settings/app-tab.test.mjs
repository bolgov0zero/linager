// Run with: node --test src/lib/settings/app-tab.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');

test('the tab "Application" is rows of the list of the settings: a name with a small line under it, the notes and the token are folded', () => {
  const s = src('./AppSection.svelte');
  for (const gone of ['set.upd.hint', 'set.upd.channelHint', 'set.upd.token.hint', 'set.tray.hint']) assert.doesNotMatch(s, new RegExp(gone.replace(/\./g, '\\.')), gone);
  assert.match(s, /class="pf-list"/);
  assert.match(s, /class="pfr gr"/);
  assert.match(s, /<small>\{t\('set\.upd\.channelSub'\)\}<\/small>/);
  assert.match(s, /<small>\{t\('set\.tray\.tip'\)\}<\/small>/);
  assert.match(s, /aria-expanded=\{notesOpen\}/);
  assert.match(s, /aria-expanded=\{tokenOpen\}/);
  assert.match(s, /role="radiogroup"/);
});

test('the locales have the short texts of the tab', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(src(`../locales/${l}.json`));
    for (const k of ['set.upd.availShort', 'set.upd.latestShort', 'set.upd.whatsNew', 'set.upd.tipChannel', 'set.upd.tipToken', 'set.tray.tip', 'set.upd.token.addLink', 'set.upd.token.setLink']) assert.ok(j[k], `${l} ${k}`);
  }
});

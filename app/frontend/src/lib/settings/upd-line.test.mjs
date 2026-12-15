// Run with: node --test src/lib/settings/upd-line.test.mjs
// The update of the server and of the application has no dialog and no steps: the progress is a line inside the block, and both blocks look the same.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');
const ru = JSON.parse(src('../locales/ru.json'));
const en = JSON.parse(src('../locales/en.json'));

test('the update of the server has no dialog of the progress and no steps', () => {
  const s = src('./UpdServerPanel.svelte');
  assert.doesNotMatch(s, /SERVER_STEPS|class="stps"|class="ustep"|statusOpen|st\.upd\.status\./);
  assert.equal((s.match(/<Modal /g) ?? []).length, 2, 'only the notes and the confirmation are dialogs');
  assert.match(s, /<UpdRunLine /);
  assert.doesNotMatch(src('./upd-format.ts'), /SERVER_STEPS/);
  for (const k of Object.keys(ru)) assert.doesNotMatch(k, /^st\.upd\.(srvstep|status|restart)\b/, k);
});

test('the end of the update is told in the block and by a toast; a failure can be repeated', () => {
  const s = src('./UpdServerPanel.svelte');
  assert.match(s, /showToast\(t\('st\.upd\.run\.done'/);
  assert.match(s, /st\.upd\.srv\.doneSub/);
  assert.match(s, /st\.upd\.srv\.retry/);
  assert.match(s, /class="kvg" class:lock=\{going\}/);
});

test('the application has the same block as the server: head, buttons, three cells, the line; only the auto-check and the token are its own', () => {
  const a = src('./AppSection.svelte');
  assert.match(a, /class="pfr gr srv-head"/);
  assert.match(a, /st\.upd\.srv\.check/);
  assert.match(a, /st\.upd\.srv\.updateShort/);
  assert.match(a, /<UpdRunLine label=\{lineLabel\} pct=\{phase === 'downloading' \? upd\.status\.pct : null\}/);
  assert.match(a, /<div class="kvg" class:lock=\{busy\}>/);
  for (const k of ['set.upd.channel', 'set.upd.size', 'set.upd.after']) assert.match(a, new RegExp(`<small>\\{t\\('${k.replace(/\./g, '\\.')}'\\)\\}</small>`), k);
  assert.doesNotMatch(a, /upd-bar|set\.upd\.install'/);
});

test('the line: filled with a percent, running without, amber when the other side is away', () => {
  const l = src('./UpdRunLine.svelte');
  assert.match(l, /class:busy=\{pct === null\}/);
  assert.match(l, /class:warn/);
  assert.match(l, /role="progressbar"/);
  const css = src('../../app.css');
  assert.match(css, /\.run-line\.warn \.bar\{--fill:var\(--warn\)\}/);
  assert.match(css, /\.run-line \.bar\.busy i\{/);
  assert.doesNotMatch(css, /\.stps/);
});

test('every new text of the blocks exists in both languages', () => {
  for (const k of ['st.upd.srv.updating', 'st.upd.srv.restartingBtn', 'st.upd.srv.retry', 'st.upd.line.updating', 'st.upd.line.waiting', 'st.upd.srv.runningSub', 'st.upd.srv.restartingSub', 'st.upd.srv.doneSub', 'st.upd.srv.failSub', 'st.upd.srv.rolledSub',
    'set.upd.size', 'set.upd.after', 'set.upd.afterRestart', 'set.upd.line.downloading', 'set.upd.line.installing', 'set.upd.line.restarting', 'set.upd.sub.downloading', 'set.upd.sub.installing', 'set.upd.sub.restarting']) {
    assert.ok(ru[k] && en[k], k);
  }
});

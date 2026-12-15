// Run with: node --test src/lib/settings/updates-layout.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');

test('the tab "Updates" is the summary card, the tabs and one section at a time', () => {
  const s = src('./UpdatesSection.svelte');
  assert.match(s, /role="tablist"/);
  assert.match(s, /role="tabpanel"/);
  for (const id of ['server', 'agents', 'cache', 'history', 'cli']) assert.match(s, new RegExp(`id: '${id}'`));
  assert.doesNotMatch(s, /Fold/); // no folds any more: the tabs replace them
  assert.match(s, /<UpdServerPanel /);
  assert.match(s, /\{#if tab === 'server'\}/);
  assert.match(s, /\{:else if tab === 'agents'\}/);
  // the check is the button of the row of the server
  assert.match(s, /oncheck=\{check\}/);
});

test('the server block is rows: the version with what is available in the first, then the channel, the migrations and the source', () => {
  const s = src('./UpdServerPanel.svelte');
  assert.match(s, /class="mono gr-ver"/);
  assert.match(s, /st\.upd\.srv\.updateShort/);
  assert.match(s, /onclick=\{check\}/);
  assert.doesNotMatch(s, /detailsOpen/);
  const css = src('../../app.css');
  assert.match(css, /container-type:inline-size;container-name:upd/);
  assert.match(css, /@container upd \(max-width: 640px\)/);
});

test('no line of the update blocks wraps: the rows do not wrap, long texts have short twins, the rest is cut with dots', () => {
  const css = src('../../app.css');
  assert.match(css, /\.h-row,\.h-facts,\.a-ctl,\.u-row,\.u-ctl\{display:flex;[^}]*flex-wrap:nowrap\}/);
  assert.match(css, /\.h-row>\*,\.h-facts>\*,\.a-ctl>\*,\.u-row>\*,\.u-ctl>\*\{flex:none;white-space:nowrap\}/);
  const agents = src('./UpdAgentsPanel.svelte');
  assert.match(agents, /class="t-long"/);
  assert.match(agents, /class="t-short"/);
  assert.match(src('./UpdAgentsPanel.svelte'), /class="gr-l"/); // the head of the card: what is to be updated, and the line under it
  assert.match(css, /@container app \(max-width: 640px\)/);
  const ru = JSON.parse(src('../locales/ru.json')), en = JSON.parse(src('../locales/en.json'));
  for (const k of ['set.upd.autoShort', 'st.upd.srv.updateShort', 'st.upd.agents.stopOnErrorShort', 'st.upd.agents.runSelectedShort', 'st.upd.agents.runAllShort']) assert.ok(ru[k] && en[k], k);
});

test('the table of the agents: columns of a fixed width, four states (going on, up to date, an error, an update to take) with a mark, a column of progress for the agent that is updating', () => {
  const a = src('./UpdAgentsPanel.svelte');
  assert.match(a, /<colgroup>/);
  assert.match(a, /colProgress/);
  assert.doesNotMatch(a, /class="prow"|UpdAgentSteps|upb/);
  assert.match(a, /type St = 'run' \| 'ok' \| 'err' \| 'upd' \| ''/);
  for (const [status, st] of [['updating', 'run'], ['queued', 'run'], ['current', 'ok'], ['available', 'upd'], ['failed', 'err'], ['rollback', 'err'], ['unsupported', 'err']]) {
    assert.match(a, new RegExp(`case '${status}':[\\s\\S]*?return '${st}'`), status);
  }
  assert.match(src('../../app.css'), /\.uag\{table-layout:fixed;width:100%\}/);
  const ru = JSON.parse(src('../locales/ru.json')), en = JSON.parse(src('../locales/en.json'));
  for (const k of ['st.upd.ag3.run', 'st.upd.ag3.ok', 'st.upd.ag3.err', 'st.upd.ag3.upd']) assert.ok(ru[k] && en[k], k);
});

test('the agents, the cache and the history are plain panels (no folds)', () => {
  for (const f of ['./UpdAgentsPanel.svelte', './UpdHistory.svelte']) assert.doesNotMatch(src(f), /Fold/, f);
  assert.match(src('./upd-format.ts'), /export const APPLICABLE/);
});

test('the locales have the texts of the tabs', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(src(`../locales/${l}.json`));
    for (const k of ['st.upd.srv.availableShort', 'st.upd.details', 'st.upd.tab.cache', 'st.upd.tab.history', 'st.upd.tab.cli']) assert.ok(j[k], `${l} ${k}`);
  }
});

test('the channel is named in the language of the interface, not by the raw value', () => {
  assert.match(src('./UpdServerPanel.svelte'), /t: t\('set\.upd\.ch\.stable'\)/);
  assert.doesNotMatch(src('./UpdServerPanel.svelte'), /t: 'stable'/);
  assert.match(src('./AppSection.svelte'), /t: t\('set\.upd\.ch\.stable'\)/);
  assert.doesNotMatch(src('./AppSection.svelte'), /t: 'stable'/);
});

test('the buttons of the rollout stand at the right of one line, and the summary says only that a backup is made before an update', () => {
  const a = src('./UpdAgentsPanel.svelte');
  assert.match(a, /<span class="grow"><\/span>\s*<button class="btn sm"[^>]*>[\s\S]*?<button class="btn sm primary"/);
  assert.doesNotMatch(src('./UpdServerPanel.svelte'), /last_backup/); // the date of the last backup was always empty: only the fact that one is made before an update stays
});

test('the controls of the agents are kept apart from the table by a gap', () => {
  assert.match(src('../../app.css'), /\.upd-agents\{display:flex;flex-direction:column;gap:12px/);
});

test('the sidebars of the Servers and of the Web are the sidebar of the Console', () => {
  const css = src('../../app.css');
  for (const f of ['../DashFolders.svelte', '../web/WebSection.svelte']) {
    const c = src(f);
    assert.match(c, /<aside class="con-side/, f);
    assert.match(c, /class="con-head"/, f);
    assert.match(c, /class="con-list"/, f);
    assert.match(c, /class="con-fo"/, f); // the folders are the headers of the groups of the Console
    assert.match(c, /class="con-srv"/, f);
  }
  assert.match(css, /\.view:has\(>\.web\),\.view:has\(>\.dash\.with-side\)\{padding:0/);
  assert.doesNotMatch(css, /\.web-side|\.dash-side|\.ds-it|\.web-it/);
});

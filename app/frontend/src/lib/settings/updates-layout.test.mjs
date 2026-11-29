// Run with: node --test src/lib/settings/updates-layout.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = (f) => readFileSync(new URL(f, import.meta.url), 'utf8');

test('the tab "Updates" is the summary card, the tabs and one section at a time', () => {
  const s = src('./UpdatesSection.svelte');
  assert.match(s, /role="tablist"/);
  assert.match(s, /role="tabpanel"/);
  for (const id of ['agents', 'cache', 'history', 'cli']) assert.match(s, new RegExp(`id: '${id}'`));
  assert.doesNotMatch(s, /Fold/); // no folds any more: the tabs replace them
  assert.match(s, /<UpdServerPanel /);
  assert.match(s, /\{#if tab === 'agents'\}/);
  // the check stays in the header of the tab, next to the title
  assert.match(s, /onclick=\{check\}/);
});

test('the summary card shows the version, what is available and the facts, all in one line', () => {
  const s = src('./UpdServerPanel.svelte');
  assert.match(s, /class="panel hero"/);
  assert.match(s, /st\.upd\.srv\.availableShort/);
  assert.match(s, /class="ufact p1"/); // the facts go away by their weight, no fold and no second line
  assert.doesNotMatch(s, /detailsOpen/);
  assert.doesNotMatch(s, /oncheck/);
  const css = src('../../app.css');
  assert.match(css, /container-type:inline-size;container-name:upd/);
  assert.match(css, /@container upd \(max-width: 640px\)/);
});

test('no line of the update blocks wraps: the rows do not wrap, long texts have short twins, the rest is cut with dots', () => {
  const css = src('../../app.css');
  assert.match(css, /\.h-row,\.h-facts,\.a-ctl,\.u-row,\.u-ctl\{display:flex;[^}]*flex-wrap:nowrap\}/);
  assert.match(css, /\.h-row>\*,\.h-facts>\*,\.a-ctl>\*,\.u-row>\*,\.u-ctl>\*\{flex:none;white-space:nowrap\}/);
  for (const f of ['./AppSection.svelte', './UpdServerPanel.svelte', './UpdAgentsPanel.svelte']) {
    const s = src(f);
    assert.match(s, /class="t-long"/, f);
    assert.match(s, /class="t-short"/, f);
  }
  assert.match(src('./UpdAgentsPanel.svelte'), /class="dim one"/); // the intro is one line
  assert.match(css, /@container app \(max-width: 640px\)/);
  const ru = JSON.parse(src('../locales/ru.json')), en = JSON.parse(src('../locales/en.json'));
  for (const k of ['set.upd.autoShort', 'st.upd.srv.updateShort', 'st.upd.agents.stopOnErrorShort', 'st.upd.agents.runSelectedShort', 'st.upd.agents.runAllShort']) assert.ok(ru[k] && en[k], k);
});

test('the table of the agents: columns of a fixed width, four states (going on, up to date, an error, an update to take) with a mark, no column of progress', () => {
  const a = src('./UpdAgentsPanel.svelte');
  assert.match(a, /<colgroup>/);
  assert.doesNotMatch(a, /colProgress|class="prow"|UpdAgentSteps|upb/);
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
  assert.match(src('./UpdatesSection.svelte'), /set\.upd\.ch\.\$\{info\.channel\}/);
});

test('the buttons of the rollout stand at the right of one line, and the summary has no backup fact', () => {
  const a = src('./UpdAgentsPanel.svelte');
  assert.match(a, /<span class="grow"><\/span>\s*<button class="btn sm"[^>]*>[\s\S]*?<button class="btn sm primary"/);
  assert.doesNotMatch(src('./UpdServerPanel.svelte'), /st\.upd\.srv\.backup/); // the server does not make that backup: the fact was always empty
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

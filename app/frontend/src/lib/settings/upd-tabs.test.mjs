// Run with: node --test src/lib/settings/upd-tabs.test.mjs
// The updates of the Settings: the server and the agents are two tabs, the tables scroll inside, the agents can be stopped.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const css = read('../../app.css');

test('the server and the agents are two tabs', () => {
  const s = read('./UpdatesSection.svelte');
  assert.match(s, /type Tab = 'server' \| 'agents' \| 'cache' \| 'history' \| 'cli'/);
  assert.match(s, /\{#if tab === 'server'\}[\s\S]*<UpdServerPanel[\s\S]*\{:else if tab === 'agents'\}[\s\S]*<UpdAgentsPanel/);
  for (const f of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${f}.json`));
    assert.ok(j['st.upd.tab.server'] && j['st.upd.tab.agents'] && j['st.upd.agents.stop'] && j['st.upd.agents.stopped']);
    assert.equal(j['st.upd.tab.main'], undefined);
  }
});

test('the version arrow gets its room from the margins, not from spaces that Svelte trims', () => {
  for (const f of ['./UpdServerPanel.svelte', './AppSection.svelte']) {
    const s = read(f);
    assert.match(s, /<span class="dim gr-arr">→<\/span>/);
    assert.doesNotMatch(s, /<span class="dim"> → <\/span>/);
  }
  assert.match(css, /\.gr-arr\{margin:0 \.6em\}/);
});

test('the head of a table in the Settings is opaque and the tables with rows scroll inside the pane', () => {
  assert.match(css, /\.set \.fill \.tbl thead th\{background:var\(--surface\) linear-gradient/);
  assert.match(css, /\.upd-pane\.fit\{|\.set-sec\.updtab>\.upd-pane\.fit\{/);
  assert.match(read('./UpdAgentsPanel.svelte'), /<div class="upd-scroll fill"><table class="tbl compact uag">/);
});

test('a running rollout can be stopped with an icon button', () => {
  const p = read('./UpdAgentsPanel.svelte');
  assert.match(p, /\{#if rolloutRunning\}<button class="btn flat sm icon danger"[^>]*aria-label=\{t\('st\.upd\.agents\.stop'\)\}[\s\S]*?<Icon name="square"/);
  assert.match(read('../api.ts'), /updatesAgentsStop: \(\) => request<UpdatesInfo>\('POST', 'api\/updates\/agents\/stop'/);
});

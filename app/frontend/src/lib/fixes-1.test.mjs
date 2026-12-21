// Run with: node --test src/lib/fixes-1.test.mjs
// Four fixes: the network chart is named by keys that exist, the folder of the Servers page is kept, the last line of the terminal
// is not cut, and the settings of a server have the autorun command of the terminal.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const ru = JSON.parse(read('./locales/ru.json'));
const en = JSON.parse(read('./locales/en.json'));

test('every key the network chart uses has a text in both languages (a missing key was drawn as the key itself)', () => {
  const src = read('./server/MetricsTab.svelte');
  const keys = [...src.matchAll(/t\('(srv\.[a-z0-9.]+)'\)/g)].map((m) => m[1]);
  assert.ok(keys.includes('srv.chart.rx') && keys.includes('srv.chart.tx') && keys.includes('srv.chart.net'));
  for (const k of new Set(keys)) assert.ok(ru[k] && en[k], k);
  assert.doesNotMatch(src, /<span class="dim">(avg|max)<\/span>/); // the words of the header are translated too
});

test('the receive row of the network chart is named like the transmit row', () => {
  const src = read('./server/MetricsTab.svelte');
  assert.match(src, /\{#if c\.key === 'rx'\}<span class="dim">↓ \{t\('srv\.chart\.rx'\)\}<\/span>\{\/if\}/);
});

test('the folder chosen on the Servers page is kept and forgotten when the folder is gone', () => {
  const d = read('./Dashboard.svelte');
  // the folder belongs to its Linager server: the choice is kept under the id of the server
  // ... of the server the window is on, not of the one a device page has made active for a moment (section-memory.ts, prefServer)
  assert.match(d, /let group = \$state\(getServerPref\(prefServer\(\), GKEY\) \|\| 'all'\)/);
  assert.match(d, /setServerPref\(prefServer\(\), GKEY, v\)/);
  assert.match(d, /const prefServer = \(\): string => pickPrefServer\(servers\.current, getActiveServer\(\)\)/);
  assert.match(d, /const g = groups\.find\(\(x\) => String\(x\.id\) === group\);\s*if \(!g \|\|[^\n]*setGroup\('all'\)/);
  assert.match(d, /onselect=\{setGroup\}/);
});

test('the terminal reaches the edges and what is left over has its colour, also after a program changes it', () => {
  const css = read('../app.css');
  // no padding on the host: FitAddon does not take it off and the last line would be cut
  assert.match(css, /\.term-host\{flex:1;min-height:0;background:#141619\}/);
  assert.match(css, /\.term-host \.xterm\{height:100%\}/);
  assert.match(css, /\.term-host \.xterm \.xterm-viewport\{background:transparent\}/);
  const t = read('./TerminalPane.svelte');
  assert.match(t, /querySelector<HTMLElement>\('\.xterm-scrollable-element'\)/);
  assert.match(t, /frame\.style\.backgroundColor = surface\?\.style\.backgroundColor/);
  assert.match(t, /colors\.disconnect\(\)/);
});

test('the settings of a server have the autorun command, for administrators, saved with the other settings', () => {
  const m = read('./server/ServerSettingsModal.svelte');
  assert.match(m, /<textarea[^>]*bind:value=\{autorun\}/);
  assert.match(m, /serverApi\.setTerminalAutorun\(server\.id, autorun, autorunOn/);
  assert.match(m, /\{#if canTags\}\s*<div class="ssm-card">/);
  // the command is edited only with the switch on, and is kept (not cleared) when it is turned off
  assert.match(m, /<input type="checkbox" bind:checked=\{autorunOn\} \/>/);
  assert.match(m, /\{#if autorunOn\}\s*<textarea/);
  assert.match(read('./api.ts'), /api\/servers\/\$\{enc\(id\)\}\/terminal-autorun/);
  for (const k of ['ssm.autorun', 'ssm.autorun.hint', 'ssm.autorun.ph', 'ssm.autorun.admin', 'ssm.autorun.switch', 'ssm.autorun.switch.on', 'ssm.autorun.switch.off', 'ssm.autorun.kept']) assert.ok(ru[k] && en[k], k);
});

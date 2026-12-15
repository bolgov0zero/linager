// Run with: node --test src/lib/main-window.test.mjs
// The panels of the main window in the look of the standard of docs/design/pane-bar: flat icons, a word only where it is a value or the
// one main button of a page, one icon for one meaning.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const css = read('../app.css');

test('the top bar: sign out is a red icon with no frame, the language stays a word at any width, and the groups have lines between them', () => {
  const s = read('./Shell.svelte');
  assert.match(s, /<button class="btn icon ghost logout"[^\n]*aria-label=\{t\('nav\.logout'\)\}[^\n]*><Icon name="log-out" size=\{16\} \/><\/button>/);
  assert.doesNotMatch(s, /<span>\{t\('nav\.logout'\)\}<\/span>/);
  // the word of the language button is not in a span, which the narrow-window rule of the top bar hides
  assert.match(s, /title="Language">\{i18n\.locale === 'ru' \? 'RU' : 'EN'\}<\/button>/);
  assert.equal((s.match(/<i class="mb-sepi"><\/i>/g) ?? []).length, 3);
  assert.match(css, /\.btn\.logout\{color:var\(--crit-t\);border-color:transparent\}\.btn\.logout:hover\{background:var\(--crit-s\);border-color:transparent/);
});

test('the rail of the modes: grey icons, and the one that is on has the colour of its mode on a light fill, with no frame', () => {
  assert.match(css, /\.con-rail button\{[^}]*border:1px solid transparent;[^}]*color:var\(--text2\)\}/);
  assert.match(css, /\.con-rail button\[aria-pressed=true\],\.con-rail button\[aria-pressed=true\]:hover\{background:color-mix\(in srgb,var\(--mc\) 14%,transparent\);color:var\(--mc\)\}/);
  assert.doesNotMatch(css, /\.con-rail button\[aria-pressed=true\]\{border-color/);
});

test('Devices: the filters are drawn as the sections of the top bar, the add button is the one main button, the buttons of a row are flat', () => {
  const d = read('./Dashboard.svelte');
  assert.match(d, /<nav class="seg nav-tabs flt-tabs"/);
  assert.match(d, /class:on=\{filter === k\} aria-pressed=\{filter === k\}/);
  assert.match(d, /<button class="btn sm primary" type="button" title=\{t\('asv\.openDash'\)\}[^\n]*\{t\('dash\.add'\)\}/);
  assert.match(css, /\.flt-tabs\{margin-left:0\}/);
  assert.match(css, /\.dlist \.dl-btns \.btn\.icon\.sm\{border-color:transparent;background:transparent;color:var\(--text2\)\}/);
  // the places of the three buttons stay (a computer without the desktop leaves its place empty)
  assert.match(read('./Rows.svelte'), /\{:else\}<span><\/span>\{\/if\}/);
});

test('Resources: the check is a flat icon by the title, away from the search; the field fills its box; Open is a flat icon, not the arrow out of the program', () => {
  const w = read('./web/WebSection.svelte');
  const head = w.slice(w.indexOf('<div class="web-head">'), w.indexOf('<div class="web-body">'));
  assert.ok(head.indexOf("t('web.check.title')") < head.indexOf('class="web-find"'), 'the check stands before the search');
  assert.match(head, /<button class="btn sm icon"[^\n]*title=\{t\('web\.check\.title'\)\}/);
  assert.match(head, /<button class="btn sm primary"[^\n]*title=\{t\('web\.add\.title'\)\}[^\n]*\{t\('web\.add'\)\}/);
  assert.match(w, /<Icon name=\{r\.kind === 'tcp' \? 'plug' : 'waypoints'\} size=\{14\} \/>/);
  assert.doesNotMatch(w, /external-link/);
  assert.match(css, /\.web-find\{flex:none;width:210px\}\.web-find \.field\{width:100%;min-width:0\}/);
});

test('the new words are in both languages', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`./locales/${l}.json`));
    for (const k of ['dash.add', 'web.add.title']) assert.ok(j[k], `${l} ${k}`);
  }
});

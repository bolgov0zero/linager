// Run with: node --test src/lib/main-window.test.mjs
// The panels of the main window in the look of the standard of docs/design/pane-bar: flat icons, a word only where it is a value or the
// one main button of a page, one icon for one meaning.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');
const css = read('../app.css');

test('the top bar: the servers are one button with a menu (sign out is there), the language stays a word at any width, and the groups have lines between them', () => {
  const s = read('./Shell.svelte');
  assert.match(s, /<ServersMenu \{\.\.\.menu\} \/>/);
  assert.doesNotMatch(s, /logout/, 'the red sign-out button of the bar moved into the menu of the servers');
  const menu = read('./ServersMenu.svelte');
  assert.match(menu, /<button class="btn icon ghost sm" type="button" title=\{t\('srv\.signout'\)\}[^\n]*><Icon name="log-out" size=\{14\} \/><\/button>/, 'a flat icon, no frame');
  // the word of the language button is not in a span, which the narrow-window rule of the top bar hides
  assert.match(s, /title="Language">\{i18n\.locale === 'ru' \? 'RU' : 'EN'\}<\/button>/);
  assert.equal((s.match(/<i class="mb-sepi"><\/i>/g) ?? []).length, 2);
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

test('Files: the bar gives up its words step by step to fit the width, and the frame of the active panel does not move the layout', () => {
  const b = read('./server/FilesBar.svelte');
  assert.match(b, /for \(let l = 0; l <= 3; l\+\+\) \{\s*level = l;\s*await tick\(\);\s*if \(node\.scrollWidth <= node\.clientWidth \+ 1\) break;/);
  assert.match(b, /new ResizeObserver\(\(\) => void fit\(\)\)/);
  assert.match(b, /const folded = \$derived\(level >= 3\)/);
  // at the last step sort, view and the transfers are in the menu "more"
  assert.match(b, /key: 'sort', icon: 'arrow-left-right', label: t\('files\.bar\.sort'\), children: sortItems\(\)/);
  assert.match(b, /\{#if two && !folded\}/);
  assert.match(css, /\.fcb \.fcb-srch\{flex:0 1 130px;width:auto;min-width:64px\}/);
  // the class of the active panel is not the bare .act (the badge of a firewall action: padding and bold type)
  const d = read('./server/FilesDual.svelte');
  assert.match(d, /class:fm-act=\{active === 'peer'\}/);
  assert.doesNotMatch(d, /class:act=/);
  assert.match(css, /\.fm-dual\.two \.fm-side\.fm-act::after,\.fm-dual\.two \.fm-main\.fm-act::after\{/);
});

test('Resources: the check button by the title is a flat icon like the rest', () => {
  assert.match(css, /\.web-head>\.btn\.icon\{margin-left:-2px;border-color:transparent;background:transparent;color:var\(--text2\)\}/);
});

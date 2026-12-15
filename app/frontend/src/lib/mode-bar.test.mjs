// Run with: node --test src/lib/mode-bar.test.mjs
// The one bar of every mode of a connection and of the manager and the editor windows (docs/design/pane-bar).
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

const PANES = ['./Terminal.svelte', './desktop/DesktopPane.svelte', './assistant/AssistantPane.svelte', './web/WebPane.svelte', './web/TcpPane.svelte', './win/ManagerWindow.svelte', './win/EditorWindow.svelte'];

test('every mode and the windows of the manager and the editor stand on the one bar', () => {
  for (const f of PANES) {
    const s = read(f);
    assert.match(s, /import ModeBar from '(\.\.?)\/ModeBar\.svelte'/, f);
    assert.match(s, /<ModeBar /, f);
    // no bar of its own is left
    assert.doesNotMatch(s, /class="(term-tools|asst-bar|tcpp-bar|ed-bar|tbar|route)"/, f);
  }
  const css = read('../app.css');
  for (const old of ['term-tools', 'asst-bar', 'tcpp-bar', 'ed-bar', 'tbar']) assert.doesNotMatch(css, new RegExp(`\\.${old}\\b`), old);
});

test('the bar has the places in one order: state and context, then session, server, window; a group that is not given draws no line', () => {
  const s = read('./ModeBar.svelte');
  assert.ok(s.indexOf('class="mb-l"') < s.indexOf('class="mb-r"'));
  assert.ok(s.indexOf('{@render session()}') < s.indexOf('{@render server()}') && s.indexOf('{@render server()}') < s.indexOf('{@render win()}'));
  assert.match(s, /\{#if server\}\{#if session\}<i class="mb-sep"><\/i>\{\/if\}/);
  assert.match(s, /\{#if win\}\{#if session \|\| server\}<i class="mb-sep"><\/i>\{\/if\}/);
  // the name of the computer is only in the island of the full screen
  assert.match(s, /\{#if island && name\}<b>\{name\}<\/b>\{\/if\}/);
  // a container query would make the bar the containing block of the menus that open under it
  assert.doesNotMatch(read('../app.css'), /container:mbar/);
});

test('the bar is 38 px, its buttons are flat 26 px icons, a button with a value keeps its frame', () => {
  const css = read('../app.css');
  assert.match(css, /\.mbar\{[^}]*height:38px/);
  assert.match(css, /\.mbar \.btn\.sm\.icon\{border-color:transparent;background:transparent/);
  assert.match(css, /\.mbar \.btn\.sm\.val\{background:var\(--surface\);border-color:var\(--border-h\)/);
});

test('one icon, one meaning: the window is app-window, external-link only opens the browser, the view is scaling, more is the ellipsis', () => {
  for (const f of ['./Terminal.svelte', './desktop/DesktopPane.svelte', './assistant/AssistantPane.svelte']) {
    const s = read(f);
    assert.match(s, /t\('pult\.inWindow'\)[^\n]*<Icon name="app-window"/, f);
    assert.doesNotMatch(s, /name="external-link"/, f);
  }
  assert.match(read('./web/WebPane.svelte'), /t\('web\.browser'\)[^\n]*<Icon name="external-link"/);
  for (const f of ['./desktop/DesktopPane.svelte', './assistant/AssistantPane.svelte']) {
    const s = read(f);
    assert.match(s, /<Icon name="scaling"/, f);
    assert.match(s, /<Icon name="keyboard"/, f);
    assert.match(s, /<Icon name="ellipsis"/, f);
    assert.doesNotMatch(s, /<Icon name="monitor"/, f);
  }
  // the icon of the word wrap of the editor is in the one file of icons
  assert.match(read('./icons.ts'), /"wrap-text":/);
  assert.match(read('./win/EditorWindow.svelte'), /<Icon name="wrap-text"/);
});

test('the full screen is a button of its own, and the island of the full screen has the same bar with the name', () => {
  for (const f of ['./desktop/DesktopPane.svelte', './assistant/AssistantPane.svelte']) {
    const s = read(f);
    assert.match(s, /<FloatingBar>\{@render bar\(true\)\}<\/FloatingBar>/, f);
    assert.match(s, /<ModeBar \{island\} \{name\}/, f);
  }
});

test('Ctrl+Alt+Del is the first item of the menu of keys, and the Assistant of Quick Support has no such item', () => {
  assert.match(read('./desktop/DesktopPane.svelte'), /key: 'cad', label: 'Ctrl\+Alt\+Del'/);
  assert.match(read('./assistant/AssistantPane.svelte'), /linux \|\| quickSupport \? \[\] : \[\{ key: 'cad'/);
});

test('the disconnect and the tunnel closing are in the menu more, last and red; a bar with no room hands the server tools to that menu', () => {
  assert.match(read('./desktop/DesktopPane.svelte'), /key: 'off', icon: 'unplug', label: t\('desk\.disconnect'\), danger: true, separated: true/);
  assert.match(read('./web/TcpPane.svelte'), /key: 'close', icon: 'unplug', label: t\('tcp\.close'\), danger: true/);
  const m = read('./mode-bar.ts');
  assert.match(m, /export function narrowServerItems/);
  assert.match(m, /export function withServerItems/);
  const mb = read('./ModeBar.svelte');
  assert.match(mb, /narrow = node\.clientWidth < 560/);
  assert.match(mb, /compact = node\.clientWidth < 780/);
});

test('the manager draws the tools of a tab into its bar and the count into the status line; on a page of a server they stay in place', () => {
  const w = read('./win/ManagerWindow.svelte');
  assert.match(w, /<span class="mb-slot" bind:this=\{bar\}>/);
  assert.match(w, /<div class="mb-status" bind:this=\{status\}>/);
  for (const f of ['./server/ProcessesTab.svelte', './server/ServicesTab.svelte', './server/SessionsTab.svelte', './server/win/WinSessionsTab.svelte']) {
    const s = read(f);
    assert.match(s, /bar = null, status = null/, f);
    assert.match(s, /class="sp-tools" use:into=\{bar\}/, f);
    assert.match(s, /use:into=\{status\}/, f);
  }
  const into = read('./into.ts');
  assert.match(into, /if \(t && node\.parentElement !== t\) t\.appendChild\(node\)/);
});

test('the editor has the path and the mark "changed" at the left, the word wrap as an icon switch and Save as the one word', () => {
  const s = read('./win/EditorWindow.svelte');
  assert.match(s, /class="mb-path"[\s\S]*\{#if dirty\}<span class="badge b-warn">/);
  assert.match(s, /aria-pressed=\{wrap\}[^\n]*onclick=\{toggleWrap\}><Icon name="wrap-text"/);
  assert.match(s, /class="btn sm primary"[^\n]*disabled=\{!dirty \|\| busy\} onclick=\{save\}>\{t\('win\.editor\.save'\)\}/);
});

test('the files window is not touched: it keeps its bar of commands like the Explorer', () => {
  const f = read('./server/FilesBar.svelte');
  assert.match(f, /class="fcb"/);
  assert.doesNotMatch(read('./server/FilesDual.svelte'), /ModeBar/);
});

test('the new words are in both languages', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`./locales/${l}.json`));
    for (const k of ['mode.view', 'mode.keys', 'mode.more', 'mode.fullscreen']) assert.ok(j[k], `${l} ${k}`);
  }
});

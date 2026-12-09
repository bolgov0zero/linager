// Run with: node --test src/lib/side-width.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { clampSide, MAIN_MIN, SIDE_DEFAULT, SIDE_MAX, SIDE_MIN } from './side-clamp.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the width of a sidebar stays between the least and the most, and leaves room for the page', () => {
  assert.equal(clampSide(100), SIDE_MIN);
  assert.equal(clampSide(10000), SIDE_MAX);
  assert.equal(clampSide(300.4), 300);
  assert.equal(clampSide(SIDE_DEFAULT), SIDE_DEFAULT);
  assert.equal(clampSide(500, 700), 700 - MAIN_MIN); // a narrow window: the page keeps its room
  assert.equal(clampSide(500, 400), SIDE_MIN); // too narrow for both: the sidebar is not made smaller than the least
});

test('the three sidebars (Console, Servers, Web) share one width and one grip', () => {
  for (const f of ['./console/Console.svelte', './web/WebSection.svelte', './DashFolders.svelte']) {
    const s = read(f);
    assert.match(s, /<aside class="con-side[^"]*" style:width="\{side\.w\}px"/, f);
    assert.match(s, /<SideGrip \/>/, f);
  }
  const grip = read('./SideGrip.svelte');
  assert.match(grip, /setPointerCapture/); // the drag goes on over a page in a frame
  assert.match(grip, /role="separator"/);
  assert.match(grip, /ArrowLeft/);
  assert.match(read('./side-width.svelte.ts'), /setPref\(KEY/); // kept between starts
});

test('the mark of the system is the one component OsIcon, with the full name in its title, everywhere', () => {
  for (const f of ['./Mini.svelte', './Rows.svelte', './server/ServerPage.svelte', './console/Console.svelte', './settings/FoldersSection.svelte']) {
    const s = read(f);
    assert.doesNotMatch(s, /'WIN'|'LIN'/, f);
    assert.match(s, /<OsIcon os=\{[a-zA-Z.]+\}/, f);
  }
  assert.match(read('./OsIcon.svelte'), /title=\{mark\.name\}/);
  const status = read('./status.ts');
  for (const mark of [/kind: 'windows', name: 'Windows'/, /kind: 'mac', name: 'macOS'/, /kind: 'linux', name: 'Linux'/, /kind: 'android', name: 'Android'/]) assert.match(status, mark);
});

test('a web resource in the sidebar of the Console does not name its server (it is in the tooltip)', () => {
  const s = read('./console/Console.svelte');
  assert.doesNotMatch(s, /class="sv"/);
  assert.match(s, /title="\{r\.address\} · \{r\.server_name\}"/);
});

test('the terminal copies its own selection (xterm keeps it, the web view cannot copy it) and has a menu of its own', () => {
  const t = read('./TerminalPane.svelte');
  assert.match(t, /term\.getSelection\(\)/);
  assert.match(t, /attachCustomKeyEventHandler/);
  assert.match(t, /host\.addEventListener\('contextmenu', onMenu, true\)/); // before xterm, which would select the word under the pointer
  assert.match(t, /e\.stopPropagation\(\)/);
  const css = readFileSync(new URL('../app.css', import.meta.url), 'utf8');
  assert.match(css, /\.term-host,\.term-host \*\{-webkit-user-select:none;user-select:none\}/); // the rows are not text of the page
  assert.match(css, /\.term-host textarea\{-webkit-user-select:text/);
});

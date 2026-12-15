// Run with: node --test src/lib/desktop/desktop-pane.test.mjs
// The RDP bar has the button "display" (the monitor icon, like the Assistant): the scale, the resolution that follows the window and the
// full screen are in its menu, and the menu "More" keeps the keys and the clipboard.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const src = readFileSync(new URL('./DesktopPane.svelte', import.meta.url), 'utf8');
const block = (name) => {
  const i = src.indexOf(`const ${name} = $derived`);
  assert.ok(i >= 0, `${name} exists`);
  const next = src.indexOf('\n  const ', i + 10);
  const fn = src.indexOf('\n  function ', i + 10);
  return src.slice(i, Math.min(...[next, fn].filter((x) => x > 0)));
};
const keys = (b) => [...b.matchAll(/key: '([a-z]+)'/g)].map((m) => m[1]);

test('the view menu has the scale and the resolution; the full screen is a button of its own', () => {
  assert.deepEqual(keys(block('viewItems')), ['fit', 'real', 'auto']);
  assert.match(src, /name=\{full\.on \? 'minimize-2' : 'maximize'\}/);
});

test('the keys menu holds Ctrl+Alt+Del and the combinations; the menu more holds the clipboard and the disconnect', () => {
  assert.deepEqual(keys(block('keysItems')), ['cad', 'tm', 'win', 'lock', 'run', 'alttab']);
  const more = keys(block('moreItems'));
  for (const k of ['fit', 'real', 'auto', 'full', 'tm']) assert.ok(!more.includes(k), `${k} is not in More`);
  assert.deepEqual(more, ['send', 'save', 'files', 'off']);
});

test('the bar has the icon buttons of the keys, the view and more (the monitor icon is the mode itself, not the view)', () => {
  assert.match(src, /<Icon name="scaling" size=\{14\} \/>/);
  assert.doesNotMatch(src, /<Icon name="monitor"/);
  assert.match(src, /open\(keysItems, e\)/);
  assert.match(src, /open\(viewItems, e\)/);
  assert.match(src, /open\(moreItems, e\)/);
});

// Run with: node --test src/lib/console/rail.test.mjs
// The rail of the Console (the favourites, the modes, the web resources) and the favourite records.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the rail has the favourites, the three modes and the web resources', () => {
  const c = read('./Console.svelte');
  const rail = c.match(/const RAIL[^=]*= \[([\s\S]*?)\n  \];/)[1];
  assert.deepEqual([...rail.matchAll(/id: '(\w+)', icon: '([\w-]+)', ready: (\w+)/g)].map((m) => m.slice(1)), [
    ['fav', 'star', 'true'], ['term', 'terminal', 'true'], ['rdp', 'monitor', 'true'], ['asst', 'life-buoy', 'true'], ['web', 'waypoints', 'true'],
  ]);
  assert.match(c, /aria-disabled=\{!m\.ready\}/);
  assert.match(c, /\{m\.ready && setMode\(m\.id\)\}|onclick=\{\(\) => m\.ready && setMode\(m\.id\)\}/);
});

test('the rail has no numbers: they are in the tip with the name', () => {
  const c = read('./Console.svelte');
  assert.match(c, /class="con-tip"[^>]*>\{modeLabel\(tip\.mode\)\}<em>\{counts\[tip\.mode\]\}<\/em>/);
  assert.doesNotMatch(c, /<em>\{counts\[m\.id\]\}<\/em>/);
});

test('the menu of a record starts with the favourite, a chosen one is highlighted, and the click marks or unmarks it', () => {
  const c = read('./Console.svelte');
  assert.match(c, /items: \[\s*\{ key: 'fav', label: t\('pult\.favorite'\), icon: 'star', selected: favs\.has\(favKey\(c\.id, mode\)\), onselect: \(\) => void toggleFav\(c\.id, mode\) \}/);
  assert.match(c, /api\.setFavorite\(serverId, mode, on\)/);
});

test('a record is a server in a mode: a row opens in its own mode, and the favourites list shows the mode of each', () => {
  const c = read('./Console.svelte');
  assert.match(c, /onclick=\{\(\) => open\(c, e\.mode\)\}/);
  assert.match(c, /\{#if con\.mode === 'fav'\}<span class="mk">/);
  assert.match(c, /key: favKey\(r\.card\.id, r\.mode\)/); // one server can be two rows
});

test('a saved web mode is taken back, and a saved web tab needs the id of its resource', () => {
  const s = read('./store.svelte.ts');
  assert.match(s, /const isRail = \(v: unknown\): v is RailMode => v === 'fav' \|\| v === 'web' \|\| isMode\(v\)/);
  assert.match(s, /x\.mode === 'web' && typeof x\.resId === 'number'/);
  assert.match(s, /mode: isRail\(v\.mode\) \? v\.mode : 'term'/);
});

test('the texts exist in both languages, and the first section is Devices with the computer icon', () => {
  const ru = JSON.parse(read('../locales/ru.json')), en = JSON.parse(read('../locales/en.json'));
  for (const k of ['pult.mode.fav', 'pult.mode.web', 'pult.favorite', 'pult.favEmpty', 'nav.web']) {
    assert.ok(ru[k] && en[k], k);
  }
  assert.equal(ru['nav.dashboard'], 'Устройства');
  assert.equal(en['nav.dashboard'], 'Devices');
  assert.match(read('../Shell.svelte'), /<Icon name="computer" size=\{15\} \/>\{t\('nav\.dashboard'\)\}/);
});

test('the empty console says what each mode opens, with the icon of the mode, and the favourites say it for any of them', () => {
  const c = read('./Console.svelte');
  assert.match(c, /<div class="empty big" data-mode=\{con\.mode\}><Icon name=\{RAIL\.find\(\(m\) => m\.id === con\.mode\)!\.icon\} size=\{28\} \/><h3>\{t\(`pult\.placeholder\.\$\{con\.mode\}`\)\}/);
  const ru = JSON.parse(read('../locales/ru.json')), en = JSON.parse(read('../locales/en.json'));
  const texts = new Set();
  for (const m of ['fav', 'term', 'rdp', 'asst', 'web']) {
    for (const k of [`pult.placeholder.${m}`, `pult.placeholder.${m}.sub`]) {
      assert.ok(ru[k] && en[k], k);
      texts.add(ru[k]);
    }
  }
  assert.equal(texts.size, 10); // every text is its own
  assert.doesNotMatch(ru['pult.placeholder.fav'] + ru['pult.placeholder.fav.sub'], /сервер|терминал|RDP/i); // the favourites hold records of every mode
});

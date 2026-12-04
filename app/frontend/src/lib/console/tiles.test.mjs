// Run with: node --test src/lib/console/tiles.test.mjs
// Terminal tabs of the Console: duplicated, joined by dragging into up to four tiles, and typed into all at once.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { place, tiles, MAX_SHELLS } from '../terminal-layout.ts';
import { forShell, typed } from '../terminal-input.ts';
import { mergeIndex } from '../sortable.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('two tiles are side by side, three are two above a wide one, four are a grid', () => {
  assert.equal(MAX_SHELLS, 4);
  assert.deepEqual(tiles(2), [{ col: 0, row: 'all' }, { col: 1, row: 'all' }]);
  assert.deepEqual(tiles(3)[2], { col: 'all', row: 1 });
  assert.deepEqual(tiles(4).map((t) => `${t.col}${t.row}`), ['00', '10', '01', '11']);
  assert.deepEqual(place(0, 0.5), { start: '0', size: 'calc(50% - 2.5px)' });
  assert.deepEqual(place(1, 0.3), { start: 'calc(30% + 2.5px)', size: 'calc(70% - 2.5px)' });
});

test('broadcast passes on what is typed and pasted, not what the terminal answers by itself', () => {
  for (const d of ['a', 'ls -la\r', '\x03', '\t', '\x1b', '\x1b[A', '\x1bOB', '\x1b[3~', '\x1bb', '\x1b]']) assert.deepEqual(typed(d), { text: d, pasted: false }, JSON.stringify(d));
  for (const d of ['\x1b[12;40R', '\x1b[?1;2c', '\x1b[>0;276;0c', '\x1b[0n', '\x1b[I', '\x1b[O', '\x1b[<0;10;5M', '\x1b[M !!', '\x1b[?2004;1$y', '\x1b[8;40;120t', '\x1bP>|xterm\x1b\\', '\x1b]11;rgb:0000/0000/0000\x07']) assert.equal(typed(d), null, JSON.stringify(d));
  const paste = typed('\x1b[200~echo 1\recho 2\x1b[201~');
  assert.deepEqual(paste, { text: 'echo 1\recho 2', pasted: true });
  assert.equal(forShell(paste, false), 'echo 1\recho 2');
  assert.equal(forShell(paste, true), '\x1b[200~echo 1\recho 2\x1b[201~');
});

test('a tab dropped on the middle of another joins it, near an edge it only moves', () => {
  const boxes = [{ start: 0, size: 100 }, { start: 100, size: 100 }];
  assert.equal(mergeIndex(boxes, 50), 0);
  assert.equal(mergeIndex(boxes, 150), 1);
  assert.equal(mergeIndex(boxes, 10), -1);
  assert.equal(mergeIndex(boxes, 190), -1);
});

test('the shells live apart from the tabs, in one order, and broadcast is not kept', () => {
  const t = read('../Terminal.svelte');
  assert.match(t, /\{#each ordered as shell \(shell\.sid\)\}/);
  assert.match(t, /aria-pressed=\{broadcast\}/);
  const s = read('./store.svelte.ts');
  assert.match(s, /from\.shells\.length \+ into\.shells\.length > MAX_SHELLS/);
  assert.match(s, /function rearranged[\s\S]*?delete broadcasting\[tab\.id\];/);
  assert.doesNotMatch(s, /setPref\(KEY[^\n]*broadcasting/);
  const c = read('./Console.svelte');
  assert.match(c, /canMerge: canJoin, onmerge: join/);
  assert.doesNotMatch(c, /dupHere/);
});

test('the new texts are in both languages', () => {
  for (const l of ['ru', 'en']) {
    const j = JSON.parse(read(`../locales/${l}.json`));
    for (const k of ['pult.dup', 'pult.apart', 'term.broadcast', 'term.broadcastOn', 'term.tooManyTiles', 'term.tileDrag', 'st.conn.lim.terminal.note', 'st.audit.action.connection.limits']) assert.ok(j[k], `${l} ${k}`);
    assert.equal(j['pult.dupHere'], undefined);
  }
});

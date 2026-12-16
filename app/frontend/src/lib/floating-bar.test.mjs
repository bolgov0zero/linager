// Run with: node --test src/lib/floating-bar.test.mjs
// The panel of the full screen: folded it is a square, and it folds and unfolds around its own middle.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { keepInside } from './floating-pos.ts';

const read = (p) => readFileSync(new URL(p, import.meta.url), 'utf8');

test('the panel stays wholly inside, and its middle does not move while there is room', () => {
  assert.deepEqual(keepInside({ x: 500, y: 12 }, 400, 40, 1000, 600), { x: 500, y: 12 });
  assert.deepEqual(keepInside({ x: 500, y: 12 }, 34, 34, 1000, 600), { x: 500, y: 12 }); // folded: the same middle
  assert.deepEqual(keepInside({ x: 17, y: -5 }, 400, 40, 1000, 600), { x: 200, y: 0 }); // unfolded at the left edge
  assert.deepEqual(keepInside({ x: 990, y: 900 }, 400, 40, 1000, 600), { x: 800, y: 560 });
  assert.equal(keepInside({ x: 10, y: 0 }, 1200, 40, 1000, 600).x, 500); // wider than the window: the middle
});

test('the panel is placed by its middle, and the folded one is a square', () => {
  const css = read('../app.css');
  assert.match(css, /\.fb\{position:absolute;left:50%;transform:translateX\(-50%\);width:max-content;/);
  assert.match(css, /\.fb\.sq\{padding:0;width:34px;height:34px;/);
  // nothing after the rule of the square may give it the width of its contents again
  assert.doesNotMatch(css.slice(css.indexOf('.fb.sq{') + 10), /\.fb(\.\w+)?\{[^}]*width:max-content/);
});

test('a press alone does not move the panel, and the end of a drag does not unfold it', () => {
  const s = read('./FloatingBar.svelte');
  assert.doesNotMatch(s.slice(s.indexOf('function down('), s.indexOf('function move(')), /\bpos =/);
  assert.match(s, /if \(!dragged\) collapsed = false;/);
});
